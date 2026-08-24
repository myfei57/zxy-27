package console

import (
	"context"
	"errors"
	"io"
	"net/http"

	"elevator/internal/audit"
	"elevator/internal/elevator"
	"elevator/internal/part"
	"elevator/internal/ride"

	"github.com/go-chi/chi/v5"
)

// --- namespaces ---

func (s *Server) handleListCommunities(w http.ResponseWriter, r *http.Request) {
	communities, err := s.deps.NS.ListCommunities(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, communities)
}

type createCommunityInput struct {
	Name string `json:"name"`
}

func (s *Server) handleCreateCommunity(w http.ResponseWriter, r *http.Request) {
	var in createCommunityInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	created, err := s.deps.NS.RegisterCommunity(r.Context(), in.Name)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, created)
}

func (s *Server) handleListBuildings(w http.ResponseWriter, r *http.Request) {
	buildings, err := s.deps.NS.ListBuildings(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, buildings)
}

func (s *Server) handleGetCommunity(w http.ResponseWriter, r *http.Request) {
	community, err := s.deps.NS.GetCommunity(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusNotFound, "community not found")
		return
	}
	renderJSON(w, http.StatusOK, community)
}

type createBuildingInput struct {
	CommunityID string `json:"community_id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
}

func (s *Server) handleCreateBuilding(w http.ResponseWriter, r *http.Request) {
	var in createBuildingInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	created, err := s.deps.NS.RegisterBuilding(r.Context(), in.CommunityID, in.Name, in.Address)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, created)
}

// --- elevators ---

type createElevatorInput struct {
	BuildingID string `json:"building_id"`
	Name       string `json:"name"`
	QuotaLimit int    `json:"quota_limit"`
}

func (s *Server) handleCreateElevator(w http.ResponseWriter, r *http.Request) {
	var in createElevatorInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	el, err := s.deps.Elevators.Register(r.Context(), elevator.RegisterInput{
		BuildingID: in.BuildingID,
		Name:       in.Name,
		QuotaLimit: in.QuotaLimit,
	})
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.deps.Quotas.Init(r.Context(), el.ID, el.QuotaLimit); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, toElevatorView(el))
}

func (s *Server) handleGetElevator(w http.ResponseWriter, r *http.Request) {
	el, err := s.deps.Elevators.Current(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusNotFound, "elevator not found")
		return
	}
	renderJSON(w, http.StatusOK, toElevatorView(el))
}

func (s *Server) handleListAlarms(w http.ResponseWriter, r *http.Request) {
	alarms, err := s.deps.Elevators.Alarms(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, alarms)
}

type createAlarmInput struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *Server) handleCreateAlarm(w http.ResponseWriter, r *http.Request) {
	var in createAlarmInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	if err := s.deps.Elevators.AppendAlarm(r.Context(), chi.URLParam(r, "id"), in.Code, in.Message); err != nil {
		if errors.Is(err, elevator.ErrQuotaExhausted) {
			renderError(w, http.StatusConflict, err.Error())
			return
		}
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, map[string]string{"status": "stored"})
}

func (s *Server) handleGetQuota(w http.ResponseWriter, r *http.Request) {
	used, err := s.deps.Quotas.Usage(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]int{"used": used})
}

func (s *Server) handleElevatorUsage(w http.ResponseWriter, r *http.Request) {
	usage, err := s.deps.Rides.Current(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]int{"usage": usage})
}

type setStateInput struct {
	State elevator.State `json:"state"`
}

func (s *Server) handleSetState(w http.ResponseWriter, r *http.Request) {
	var in setStateInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	if err := s.deps.Elevators.SetState(r.Context(), chi.URLParam(r, "id"), in.State); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// --- rides ---

func (s *Server) handleListRides(w http.ResponseWriter, r *http.Request) {
	elevatorID := r.URL.Query().Get("elevator_id")
	if elevatorID == "" {
		elevatorID = firstElevatorID(r.Context(), s.deps.Elevators)
	}
	records, err := s.deps.Rides.ListRides(r.Context(), elevatorID)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, records)
}

type appendRideInput struct {
	ElevatorID string `json:"elevator_id"`
	Kind       string `json:"kind"`
	Direction  string `json:"direction"`
	Distance   int    `json:"distance"`
}

func (s *Server) handleAppendRide(w http.ResponseWriter, r *http.Request) {
	var in appendRideInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	if err := s.deps.Rides.Append(r.Context(), ride.Record{
		ElevatorID: in.ElevatorID,
		Kind:       in.Kind,
		Direction:  in.Direction,
		Distance:   in.Distance,
	}); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, map[string]string{"status": "stored"})
}

type reportSegmentInput struct {
	ElevatorID string `json:"elevator_id"`
	From       int    `json:"from"`
	To         int    `json:"to"`
}

func (s *Server) handleReportSegment(w http.ResponseWriter, r *http.Request) {
	var in reportSegmentInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	if err := s.deps.Rides.ReportSegment(r.Context(), in.ElevatorID, in.From, in.To); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]string{"status": "acked"})
}

func (s *Server) handleRideCursor(w http.ResponseWriter, r *http.Request) {
	cursor, err := s.deps.Rides.Cursor(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]int{"cursor": cursor})
}

func (s *Server) handleGatewayCursor(w http.ResponseWriter, r *http.Request) {
	cursor, err := s.deps.Rides.GatewayCursor(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]int{"cursor": cursor})
}

// --- upkeep ---

func (s *Server) handleListReports(w http.ResponseWriter, r *http.Request) {
	reports, err := s.deps.Upkeep.Reports(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, reports)
}

type startReportInput struct {
	ElevatorID string `json:"elevator_id"`
	Title      string `json:"title"`
	Period     string `json:"period"`
}

func (s *Server) handleStartReport(w http.ResponseWriter, r *http.Request) {
	var in startReportInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	report, err := s.deps.Upkeep.StartReport(r.Context(), in.ElevatorID, in.Title, in.Period)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, report)
}

func (s *Server) handleBuildReport(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Upkeep.Build(r.Context(), chi.URLParam(r, "id")); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]string{"status": "built"})
}

func (s *Server) handleGetReport(w http.ResponseWriter, r *http.Request) {
	report, err := s.deps.Upkeep.GetReport(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusNotFound, "report not found")
		return
	}
	renderJSON(w, http.StatusOK, report)
}

func (s *Server) handleDownloadReport(w http.ResponseWriter, r *http.Request) {
	content, err := s.deps.Upkeep.Download(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusNotFound, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, content)
}

func (s *Server) handleListPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := s.deps.Upkeep.ListPlans(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, plans)
}

type createPlanInput struct {
	ElevatorID   string `json:"elevator_id"`
	IntervalDays int    `json:"interval_days"`
}

func (s *Server) handleCreatePlan(w http.ResponseWriter, r *http.Request) {
	var in createPlanInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	plan, err := s.deps.Upkeep.CreatePlan(r.Context(), in.ElevatorID, in.IntervalDays)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, plan)
}

func (s *Server) handleListWindows(w http.ResponseWriter, r *http.Request) {
	windows, err := s.deps.Upkeep.Windows(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, windows)
}

type openWindowInput struct {
	ElevatorID string `json:"elevator_id"`
	Week       string `json:"week"`
}

func (s *Server) handleOpenWindow(w http.ResponseWriter, r *http.Request) {
	var in openWindowInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	window, err := s.deps.Upkeep.OpenWindow(r.Context(), in.ElevatorID, in.Week)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, window)
}

func (s *Server) handleCloseWindow(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Upkeep.CloseWindow(r.Context(), chi.URLParam(r, "id")); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (s *Server) handleListSummaries(w http.ResponseWriter, r *http.Request) {
	summaries, err := s.deps.Upkeep.Summaries(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, summaries)
}

// --- parts ---

func (s *Server) handleListParts(w http.ResponseWriter, r *http.Request) {
	parts, err := s.deps.Parts.List(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, parts)
}

type createPartInput struct {
	ElevatorID string `json:"elevator_id"`
	Name       string `json:"name"`
	MaxLife    int    `json:"max_life"`
}

func (s *Server) handleCreatePart(w http.ResponseWriter, r *http.Request) {
	var in createPartInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	p, err := s.deps.Parts.Register(r.Context(), part.RegisterInput{
		ElevatorID: in.ElevatorID,
		Name:       in.Name,
		MaxLife:    in.MaxLife,
	})
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, p)
}

func (s *Server) handlePartLife(w http.ResponseWriter, r *http.Request) {
	life, err := s.deps.Parts.Life(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusNotFound, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]int{"life": life})
}

// --- rescue ---

func (s *Server) handleListRescues(w http.ResponseWriter, r *http.Request) {
	rescues, err := s.deps.Rescues.List(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, rescues)
}

type triggerRescueInput struct {
	ElevatorID string `json:"elevator_id"`
	Reason     string `json:"reason"`
}

func (s *Server) handleTriggerRescue(w http.ResponseWriter, r *http.Request) {
	var in triggerRescueInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	rescued, err := s.deps.Rescues.Trigger(r.Context(), in.ElevatorID, in.Reason)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, rescued)
}

func (s *Server) handleGetRescue(w http.ResponseWriter, r *http.Request) {
	rescued, err := s.deps.Rescues.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusNotFound, "rescue not found")
		return
	}
	renderJSON(w, http.StatusOK, rescued)
}

type confirmRescueInput struct {
	By string `json:"by"`
}

func (s *Server) handleConfirmRescue(w http.ResponseWriter, r *http.Request) {
	var in confirmRescueInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	if err := s.deps.Rescues.Confirm(r.Context(), chi.URLParam(r, "id"), in.By); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]string{"status": "confirmed"})
}

func (s *Server) handleRetryRescue(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Rescues.Retry(r.Context(), chi.URLParam(r, "id")); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, map[string]string{"status": "retried"})
}

func (s *Server) handleRescueNotices(w http.ResponseWriter, r *http.Request) {
	notices, err := s.deps.Rescues.Notices(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, notices)
}

// --- audits ---

func (s *Server) handleListAudits(w http.ResponseWriter, r *http.Request) {
	events, err := s.deps.Audits.List(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusOK, events)
}

type createAuditInput struct {
	Kind       string `json:"kind"`
	ElevatorID string `json:"elevator_id"`
	Detail     string `json:"detail"`
}

func (s *Server) handleCreateAudit(w http.ResponseWriter, r *http.Request) {
	var in createAuditInput
	if err := decodeJSON(r, &in); err != nil {
		renderError(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	if err := s.deps.Audits.Record(r.Context(), audit.Event{
		Kind:       in.Kind,
		ElevatorID: in.ElevatorID,
		Detail:     in.Detail,
	}); err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	renderJSON(w, http.StatusCreated, map[string]string{"status": "recorded"})
}

func firstElevatorID(ctx context.Context, elevators *elevator.Service) string {
	elevatorList, err := elevators.List(ctx)
	if err != nil || len(elevatorList) == 0 {
		return ""
	}
	return elevatorList[0].ID
}
