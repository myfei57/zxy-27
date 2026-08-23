package verifycase

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"elevator/internal/audit"
	"elevator/internal/console"
	"elevator/internal/elevator"
	"elevator/internal/ns"
	"elevator/internal/part"
	"elevator/internal/quota"
	"elevator/internal/rescue"
	"elevator/internal/ride"
	"elevator/internal/store"
	"elevator/internal/upkeep"
)

type elevatorMemoryStore struct {
	elevators map[string]elevator.Elevator
	alarms    map[string][]elevator.Alarm
}

func newElevatorMemoryStore() *elevatorMemoryStore {
	return &elevatorMemoryStore{
		elevators: map[string]elevator.Elevator{},
		alarms:    map[string][]elevator.Alarm{},
	}
}

func (m *elevatorMemoryStore) SaveElevator(_ context.Context, el elevator.Elevator) error {
	m.elevators[el.ID] = el
	return nil
}

func (m *elevatorMemoryStore) Elevator(_ context.Context, id string) (elevator.Elevator, error) {
	el, ok := m.elevators[id]
	if !ok {
		return elevator.Elevator{}, errors.New("elevator not found")
	}
	return el, nil
}

func (m *elevatorMemoryStore) Elevators(_ context.Context) ([]elevator.Elevator, error) {
	out := make([]elevator.Elevator, 0, len(m.elevators))
	for _, el := range m.elevators {
		out = append(out, el)
	}
	return out, nil
}

func (m *elevatorMemoryStore) AppendAlarm(_ context.Context, alarm elevator.Alarm) error {
	m.alarms[alarm.ElevatorID] = append(m.alarms[alarm.ElevatorID], alarm)
	return nil
}

func (m *elevatorMemoryStore) Alarms(_ context.Context, elevatorID string) ([]elevator.Alarm, error) {
	return m.alarms[elevatorID], nil
}

type quotaAlwaysOK struct{}

func (quotaAlwaysOK) Check(context.Context, string) (bool, error) { return true, nil }
func (quotaAlwaysOK) Allocate(context.Context, string) error      { return nil }

type quotaFull struct {
	allocated int
}

func (q *quotaFull) Check(context.Context, string) (bool, error) { return false, nil }
func (q *quotaFull) Allocate(_ context.Context, _ string) error  { q.allocated++; return nil }

type failingRideRecorder struct {
	err error
}

func (f failingRideRecorder) Append(_ context.Context, _ ride.Record) error { return f.err }

type rideMemoryStore struct {
	records   []ride.Record
	cursor    int
	gwCursor  int
	appendErr error
	ackErr    error
}

func (m *rideMemoryStore) AppendRide(_ context.Context, rec ride.Record) error {
	if m.appendErr != nil {
		return m.appendErr
	}
	m.records = append(m.records, rec)
	return nil
}

func (m *rideMemoryStore) Rides(_ context.Context, _ string) ([]ride.Record, error) {
	return m.records, nil
}

func (m *rideMemoryStore) LoadCursor(_ context.Context) (int, error) { return m.cursor, nil }
func (m *rideMemoryStore) SaveCursor(_ context.Context, v int) error { m.cursor = v; return nil }

func (m *rideMemoryStore) AppendAck(_ context.Context, _ ride.Ack) error {
	if m.ackErr != nil {
		return m.ackErr
	}
	return nil
}

func (m *rideMemoryStore) LoadGatewayCursor(_ context.Context) (int, error) { return m.gwCursor, nil }
func (m *rideMemoryStore) SaveGatewayCursor(_ context.Context, v int) error { m.gwCursor = v; return nil }

type auditNoop struct{}

func (auditNoop) RecordRideSuccess(context.Context, ride.Record) error { return nil }

type auditCounting struct {
	count int
}

func (a *auditCounting) RecordRideSuccess(_ context.Context, _ ride.Record) error {
	a.count++
	return nil
}

type rideNoopLister struct{}

func (rideNoopLister) ListRides(context.Context, string) ([]ride.Record, error) { return nil, nil }

type upkeepMemoryStore struct {
	reports    map[string]upkeep.Report
	files      map[string]string
	windows    map[string]upkeep.Window
	summaries  map[string]upkeep.Summary
	plans      map[string]upkeep.Plan
	fileErr    error
	summaryErr error
}

func newUpkeepMemoryStore() *upkeepMemoryStore {
	return &upkeepMemoryStore{
		reports:   map[string]upkeep.Report{},
		files:     map[string]string{},
		windows:   map[string]upkeep.Window{},
		summaries: map[string]upkeep.Summary{},
		plans:     map[string]upkeep.Plan{},
	}
}

func (m *upkeepMemoryStore) SaveReportMeta(_ context.Context, r upkeep.Report) error {
	m.reports[r.ID] = r
	return nil
}

func (m *upkeepMemoryStore) ReportMeta(_ context.Context, id string) (upkeep.Report, error) {
	r, ok := m.reports[id]
	if !ok {
		return upkeep.Report{}, errors.New("report not found")
	}
	return r, nil
}

func (m *upkeepMemoryStore) Reports(_ context.Context) ([]upkeep.Report, error) {
	out := make([]upkeep.Report, 0, len(m.reports))
	for _, r := range m.reports {
		out = append(out, r)
	}
	return out, nil
}

func (m *upkeepMemoryStore) SaveReportFile(_ context.Context, id, content string) error {
	if m.fileErr != nil {
		return m.fileErr
	}
	m.files[id] = content
	return nil
}

func (m *upkeepMemoryStore) ReportFile(_ context.Context, id string) (string, error) {
	content, ok := m.files[id]
	if !ok {
		return "", errors.New("file not found")
	}
	return content, nil
}

func (m *upkeepMemoryStore) SaveWindow(_ context.Context, w upkeep.Window) error {
	m.windows[w.ID] = w
	return nil
}

func (m *upkeepMemoryStore) Window(_ context.Context, id string) (upkeep.Window, error) {
	w, ok := m.windows[id]
	if !ok {
		return upkeep.Window{}, errors.New("window not found")
	}
	return w, nil
}

func (m *upkeepMemoryStore) Windows(_ context.Context) ([]upkeep.Window, error) {
	out := make([]upkeep.Window, 0, len(m.windows))
	for _, w := range m.windows {
		out = append(out, w)
	}
	return out, nil
}

func (m *upkeepMemoryStore) SaveSummary(_ context.Context, s upkeep.Summary) error {
	if m.summaryErr != nil {
		return m.summaryErr
	}
	m.summaries[s.ID] = s
	return nil
}

func (m *upkeepMemoryStore) Summaries(_ context.Context) ([]upkeep.Summary, error) {
	out := make([]upkeep.Summary, 0, len(m.summaries))
	for _, s := range m.summaries {
		out = append(out, s)
	}
	return out, nil
}

func (m *upkeepMemoryStore) SavePlan(_ context.Context, p upkeep.Plan) error {
	m.plans[p.ID] = p
	return nil
}

func (m *upkeepMemoryStore) Plans(_ context.Context) ([]upkeep.Plan, error) {
	out := make([]upkeep.Plan, 0, len(m.plans))
	for _, p := range m.plans {
		out = append(out, p)
	}
	return out, nil
}

type partMemoryStore struct {
	parts map[string]part.Part
}

func newPartMemoryStore() *partMemoryStore {
	return &partMemoryStore{parts: map[string]part.Part{}}
}

func (m *partMemoryStore) SavePart(_ context.Context, p part.Part) error {
	m.parts[p.ID] = p
	return nil
}

func (m *partMemoryStore) Part(_ context.Context, id string) (part.Part, error) {
	p, ok := m.parts[id]
	if !ok {
		return part.Part{}, errors.New("part not found")
	}
	return p, nil
}

func (m *partMemoryStore) Parts(_ context.Context) ([]part.Part, error) {
	out := make([]part.Part, 0, len(m.parts))
	for _, p := range m.parts {
		out = append(out, p)
	}
	return out, nil
}

type usageFixed struct {
	value int
}

func (u usageFixed) Current(context.Context, string) (int, error) { return u.value, nil }

type rescueMemoryStore struct {
	rescues       map[string]rescue.Rescue
	notices       map[string][]rescue.Notice
	confirmations map[string][]rescue.Confirmation
}

func newRescueMemoryStore() *rescueMemoryStore {
	return &rescueMemoryStore{
		rescues:       map[string]rescue.Rescue{},
		notices:       map[string][]rescue.Notice{},
		confirmations: map[string][]rescue.Confirmation{},
	}
}

func (m *rescueMemoryStore) SaveRescue(_ context.Context, r rescue.Rescue) error {
	m.rescues[r.ID] = r
	return nil
}

func (m *rescueMemoryStore) Rescue(_ context.Context, id string) (rescue.Rescue, error) {
	r, ok := m.rescues[id]
	if !ok {
		return rescue.Rescue{}, errors.New("rescue not found")
	}
	return r, nil
}

func (m *rescueMemoryStore) Rescues(_ context.Context) ([]rescue.Rescue, error) {
	out := make([]rescue.Rescue, 0, len(m.rescues))
	for _, r := range m.rescues {
		out = append(out, r)
	}
	return out, nil
}

func (m *rescueMemoryStore) AppendNotice(_ context.Context, n rescue.Notice) error {
	m.notices[n.RescueID] = append(m.notices[n.RescueID], n)
	return nil
}

func (m *rescueMemoryStore) Notices(_ context.Context, id string) ([]rescue.Notice, error) {
	return m.notices[id], nil
}

func (m *rescueMemoryStore) AppendConfirmation(_ context.Context, c rescue.Confirmation) error {
	m.confirmations[c.RescueID] = append(m.confirmations[c.RescueID], c)
	return nil
}

func (m *rescueMemoryStore) Confirmations(_ context.Context, id string) ([]rescue.Confirmation, error) {
	return m.confirmations[id], nil
}

type notifierNoop struct{}

func (notifierNoop) Notify(context.Context, rescue.Notice) error { return nil }

type notifierCounting struct {
	count int
}

func (n *notifierCounting) Notify(_ context.Context, _ rescue.Notice) error {
	n.count++
	return nil
}

type consoleStack struct {
	handler   http.Handler
	elevators *elevator.Service
}

func getJSON(handler http.Handler, path string) (int, string) {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func newConsoleStack(t *testing.T) *consoleStack {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	repos := store.NewRepos(db)
	audits := audit.NewService(repos.Audits)
	rides := ride.NewService(repos.Rides, audits)
	quotas := quota.NewService(repos.Quotas)
	namespaces := ns.NewService(repos.Namespaces)
	elevators := elevator.NewService(repos.Elevators, rides, quotas)
	upkeepSvc := upkeep.NewService(repos.Upkeep, rides)
	parts := part.NewService(repos.Parts, rides)
	rescues := rescue.NewService(repos.Rescues, notifierNoop{})
	server := console.NewServer(console.Dependencies{
		NS:        namespaces,
		Elevators: elevators,
		Rides:     rides,
		Upkeep:    upkeepSvc,
		Parts:     parts,
		Rescues:   rescues,
		Quotas:    quotas,
		Audits:    audits,
	})
	return &consoleStack{handler: server.Routes(), elevators: elevators}
}
