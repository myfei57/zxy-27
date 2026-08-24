package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Routes builds the chi router with the embedded pages and JSON API.
func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/", s.pageElevators)
	r.Get("/elevators", s.pageElevators)
	r.Get("/rides", s.pageRides)
	r.Get("/rescue", s.pageRescue)
	r.Get("/audit", s.pageAudit)

	r.Route("/api", func(r chi.Router) {
		r.Get("/communities", s.handleListCommunities)
		r.Post("/communities", s.handleCreateCommunity)
		r.Get("/communities/{id}", s.handleGetCommunity)
		r.Get("/communities/{id}/buildings", s.handleListBuildings)
		r.Post("/buildings", s.handleCreateBuilding)

		r.Get("/elevators", s.handleListElevators)
		r.Post("/elevators", s.handleCreateElevator)
		r.Get("/elevators/{id}", s.handleGetElevator)
		r.Get("/elevators/{id}/alarms", s.handleListAlarms)
		r.Post("/elevators/{id}/alarms", s.handleCreateAlarm)
		r.Get("/elevators/{id}/quota", s.handleGetQuota)
		r.Get("/elevators/{id}/usage", s.handleElevatorUsage)
		r.Post("/elevators/{id}/state", s.handleSetState)

		r.Get("/rides", s.handleListRides)
		r.Post("/rides", s.handleAppendRide)
		r.Post("/rides/report", s.handleReportSegment)
		r.Get("/rides/cursor", s.handleRideCursor)
		r.Get("/rides/gateway-cursor", s.handleGatewayCursor)

		r.Get("/upkeep/reports", s.handleListReports)
		r.Post("/upkeep/reports", s.handleStartReport)
		r.Get("/upkeep/reports/{id}", s.handleGetReport)
		r.Post("/upkeep/reports/{id}/build", s.handleBuildReport)
		r.Get("/upkeep/reports/{id}/download", s.handleDownloadReport)
		r.Get("/upkeep/plans", s.handleListPlans)
		r.Post("/upkeep/plans", s.handleCreatePlan)
		r.Get("/upkeep/windows", s.handleListWindows)
		r.Post("/upkeep/windows", s.handleOpenWindow)
		r.Post("/upkeep/windows/{id}/close", s.handleCloseWindow)
		r.Get("/upkeep/summaries", s.handleListSummaries)

		r.Get("/parts", s.handleListParts)
		r.Post("/parts", s.handleCreatePart)
		r.Get("/parts/{id}/life", s.handlePartLife)

		r.Get("/rescue", s.handleListRescues)
		r.Post("/rescue/trigger", s.handleTriggerRescue)
		r.Get("/rescue/{id}", s.handleGetRescue)
		r.Post("/rescue/{id}/confirm", s.handleConfirmRescue)
		r.Post("/rescue/{id}/retry", s.handleRetryRescue)
		r.Get("/rescue/{id}/notices", s.handleRescueNotices)

		r.Get("/audits", s.handleListAudits)
		r.Post("/audits", s.handleCreateAudit)
	})

	return r
}

// handleListElevators serves the elevator list. Every request reads the live
// state from the store so the console never replays a stale snapshot — a state
// change (e.g. fault back to normal) is visible on the next page open.
func (s *Server) handleListElevators(w http.ResponseWriter, r *http.Request) {
	elevators, err := s.deps.Elevators.List(r.Context())
	if err != nil {
		renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	views := make([]elevatorView, 0, len(elevators))
	for _, el := range elevators {
		current, err := s.deps.Elevators.Current(r.Context(), el.ID)
		if err != nil {
			renderError(w, http.StatusInternalServerError, err.Error())
			return
		}
		views = append(views, toElevatorView(current))
	}
	renderJSON(w, http.StatusOK, views)
}
