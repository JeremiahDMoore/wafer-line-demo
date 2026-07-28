package fab

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JeremiahDMoore/fab2-go-project/internal/domain"
)

var (
	ErrToolNotFound       = errors.New("tool not found")
	ErrInvalidTransition  = errors.New("command is not valid for the current tool state")
	ErrIdempotencyMissing = errors.New("Idempotency-Key header is required")
	ErrInvalidExperiment  = errors.New("experiment name, recipe, and at least one valid tool are required")
)

type AuditStore interface {
	Append(domain.AuditEntry) error
	List(limit int) ([]domain.AuditEntry, error)
}

type telemetryProfile struct {
	temperature float64
	pressure    float64
	power       float64
	throughput  float64
}

type Service struct {
	mu          sync.RWMutex
	tools       map[string]*domain.Tool
	profiles    map[string]telemetryProfile
	experiments []domain.Experiment
	alerts      []domain.Alert
	idempotency map[string]domain.CommandResult
	broker      *Broker
	audit       AuditStore
	now         func() time.Time
	tickCount   uint64
}

func NewService(auditStore AuditStore) *Service {
	service := &Service{
		tools:       make(map[string]*domain.Tool),
		profiles:    make(map[string]telemetryProfile),
		idempotency: make(map[string]domain.CommandResult),
		broker:      NewBroker(),
		audit:       auditStore,
		now:         func() time.Time { return time.Now().UTC() },
	}
	service.seed()
	return service
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	s.publishSnapshot()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.advance()
		}
	}
}

func (s *Service) Broker() *Broker {
	return s.broker
}

func (s *Service) Overview() domain.Overview {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.overviewLocked()
}

func (s *Service) Tools() []domain.Tool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.toolsLocked()
}

func (s *Service) Tool(id string) (domain.Tool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tool, ok := s.tools[id]
	if !ok {
		return domain.Tool{}, false
	}
	return cloneTool(*tool), true
}

func (s *Service) Experiments() []domain.Experiment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneExperiments(s.experiments)
}

func (s *Service) Alerts() []domain.Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Alert(nil), s.alerts...)
}

func (s *Service) Snapshot() domain.StreamSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked()
}

func (s *Service) AuditEntries(limit int) ([]domain.AuditEntry, error) {
	if s.audit == nil {
		return []domain.AuditEntry{}, nil
	}
	return s.audit.List(limit)
}

func (s *Service) CommandTool(id, idempotencyKey string, request domain.CommandRequest) (domain.CommandResult, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return domain.CommandResult{}, ErrIdempotencyMissing
	}

	s.mu.Lock()
	if previous, ok := s.idempotency[idempotencyKey]; ok {
		s.mu.Unlock()
		return previous, nil
	}

	tool, ok := s.tools[id]
	if !ok {
		s.mu.Unlock()
		return domain.CommandResult{}, ErrToolNotFound
	}

	command := strings.ToLower(strings.TrimSpace(request.Command))
	previousStatus := tool.Status
	nextStatus, ok := transition(previousStatus, command)
	if !ok {
		s.mu.Unlock()
		return domain.CommandResult{}, ErrInvalidTransition
	}

	now := s.now()
	tool.Status = nextStatus
	tool.UpdatedAt = now
	if nextStatus == domain.StatusIdle {
		tool.CurrentLot = ""
		tool.Operator = ""
	}
	if nextStatus == domain.StatusMaintenance {
		tool.CurrentLot = ""
		tool.Operator = request.Actor
	}
	if nextStatus == domain.StatusRunning && tool.CurrentLot == "" {
		tool.CurrentLot = "LOT-READY"
		tool.Operator = request.Actor
	}
	if command == "clear_fault" {
		for index := range s.alerts {
			if s.alerts[index].ToolID == id && s.alerts[index].Active {
				s.alerts[index].Active = false
			}
		}
		tool.HealthScore = 91
	}

	result := domain.CommandResult{
		CommandID: fmt.Sprintf("cmd-%d", now.UnixNano()),
		ToolID:    id,
		Previous:  previousStatus,
		Current:   nextStatus,
		Accepted:  true,
		Message:   fmt.Sprintf("%s accepted for %s", command, id),
		CreatedAt: now,
	}
	s.idempotency[idempotencyKey] = result
	snapshot := s.snapshotLocked()
	s.mu.Unlock()

	entry := domain.AuditEntry{
		ID:             result.CommandID,
		At:             now,
		Actor:          defaultString(request.Actor, "demo.operator"),
		Action:         "tool." + command,
		Resource:       id,
		PreviousStatus: previousStatus,
		CurrentStatus:  nextStatus,
		Reason:         defaultString(request.Reason, "Operator command from fab console"),
		IdempotencyKey: idempotencyKey,
	}
	if s.audit != nil {
		if err := s.audit.Append(entry); err != nil {
			return result, fmt.Errorf("command accepted but audit write failed: %w", err)
		}
	}
	s.broker.Publish(domain.Event{Type: "snapshot", At: now, Payload: snapshot})
	return result, nil
}

func (s *Service) CreateExperiment(request domain.CreateExperimentRequest) (domain.Experiment, error) {
	s.mu.Lock()
	validTools := make([]string, 0, len(request.ToolIDs))
	for _, id := range request.ToolIDs {
		if _, ok := s.tools[id]; ok {
			validTools = append(validTools, id)
		}
	}
	if strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.Recipe) == "" || len(validTools) == 0 {
		s.mu.Unlock()
		return domain.Experiment{}, ErrInvalidExperiment
	}

	now := s.now()
	experiment := domain.Experiment{
		ID:          fmt.Sprintf("exp-%d", now.UnixNano()),
		Name:        strings.TrimSpace(request.Name),
		Recipe:      strings.TrimSpace(request.Recipe),
		Owner:       defaultString(request.Owner, "Process Engineering"),
		Priority:    defaultString(request.Priority, "normal"),
		Status:      "queued",
		ToolIDs:     validTools,
		ProgressPct: 0,
		CreatedAt:   now,
	}
	s.experiments = append([]domain.Experiment{experiment}, s.experiments...)
	snapshot := s.snapshotLocked()
	s.mu.Unlock()

	if s.audit != nil {
		_ = s.audit.Append(domain.AuditEntry{
			ID:       "audit-" + experiment.ID,
			At:       now,
			Actor:    experiment.Owner,
			Action:   "experiment.create",
			Resource: experiment.ID,
			Reason:   experiment.Name + " / " + experiment.Recipe,
		})
	}
	s.broker.Publish(domain.Event{Type: "snapshot", At: now, Payload: snapshot})
	return experiment, nil
}

func (s *Service) InjectFault(id string) (domain.Tool, error) {
	s.mu.Lock()
	tool, ok := s.tools[id]
	if !ok {
		s.mu.Unlock()
		return domain.Tool{}, ErrToolNotFound
	}

	now := s.now()
	previous := tool.Status
	tool.Status = domain.StatusFault
	tool.HealthScore = 62
	tool.UpdatedAt = now
	alert := domain.Alert{
		ID:        fmt.Sprintf("alert-%d", now.UnixNano()),
		ToolID:    id,
		Severity:  "critical",
		Title:     "Interlock opened",
		Message:   "Demo fault: chamber pressure exceeded the recipe envelope. Tool was moved to a safe state.",
		CreatedAt: now,
		Active:    true,
	}
	s.alerts = append([]domain.Alert{alert}, s.alerts...)
	result := cloneTool(*tool)
	snapshot := s.snapshotLocked()
	s.mu.Unlock()

	if s.audit != nil {
		_ = s.audit.Append(domain.AuditEntry{
			ID:             "audit-" + alert.ID,
			At:             now,
			Actor:          "simulation.engine",
			Action:         "tool.fault_injected",
			Resource:       id,
			PreviousStatus: previous,
			CurrentStatus:  domain.StatusFault,
			Reason:         "Portfolio demonstration of interlock and recovery behavior",
		})
	}
	s.broker.Publish(domain.Event{Type: "snapshot", At: now, Payload: snapshot})
	return result, nil
}

func (s *Service) advance() {
	s.mu.Lock()
	s.tickCount++
	now := s.now()
	index := 0
	for id, tool := range s.tools {
		profile := s.profiles[id]
		phase := float64(s.tickCount)/4 + float64(index)
		point := nextTelemetry(tool.Status, profile, phase, now)
		tool.Telemetry = append(tool.Telemetry, point)
		if len(tool.Telemetry) > 40 {
			tool.Telemetry = tool.Telemetry[len(tool.Telemetry)-40:]
		}
		tool.UpdatedAt = now
		index++
	}

	running := 0
	for index := range s.experiments {
		experiment := &s.experiments[index]
		switch experiment.Status {
		case "running":
			running++
			experiment.ProgressPct += 1
			if experiment.ProgressPct >= 100 {
				experiment.ProgressPct = 100
				experiment.Status = "complete"
			}
		}
	}
	if running < 2 {
		for index := range s.experiments {
			experiment := &s.experiments[index]
			if experiment.Status == "queued" {
				experiment.Status = "running"
				experiment.StartedAt = now
				break
			}
		}
	}
	snapshot := s.snapshotLocked()
	s.mu.Unlock()

	s.broker.Publish(domain.Event{Type: "snapshot", At: now, Payload: snapshot})
}

func (s *Service) publishSnapshot() {
	now := s.now()
	s.broker.Publish(domain.Event{Type: "snapshot", At: now, Payload: s.Snapshot()})
}

func (s *Service) snapshotLocked() domain.StreamSnapshot {
	return domain.StreamSnapshot{
		Overview:    s.overviewLocked(),
		Tools:       s.toolsLocked(),
		Experiments: cloneExperiments(s.experiments),
		Alerts:      append([]domain.Alert(nil), s.alerts...),
	}
}

func (s *Service) overviewLocked() domain.Overview {
	overview := domain.Overview{
		GeneratedAt: s.now(),
		ToolsTotal:  len(s.tools),
	}
	totalHealth := 0
	for _, tool := range s.tools {
		if tool.Status != domain.StatusFault {
			overview.ToolsOnline++
		}
		if tool.Status == domain.StatusRunning {
			overview.ActiveTools++
		}
		totalHealth += tool.HealthScore
		if len(tool.Telemetry) > 0 {
			overview.ThroughputWPH += tool.Telemetry[len(tool.Telemetry)-1].ThroughputWPH
		}
	}
	for _, experiment := range s.experiments {
		if experiment.Status == "running" || experiment.Status == "queued" {
			overview.ActiveExperiments++
		}
	}
	for _, alert := range s.alerts {
		if alert.Active {
			overview.OpenAlerts++
		}
	}
	if overview.ToolsTotal > 0 {
		overview.AverageHealth = totalHealth / overview.ToolsTotal
	}
	overview.AverageYieldPct = 98.7 - float64(overview.OpenAlerts)*0.35 + math.Sin(float64(s.tickCount)/9)*0.08
	return overview
}

func (s *Service) toolsLocked() []domain.Tool {
	tools := make([]domain.Tool, 0, len(s.tools))
	for _, tool := range s.tools {
		tools = append(tools, cloneTool(*tool))
	}
	sort.Slice(tools, func(i, j int) bool {
		return tools[i].ID < tools[j].ID
	})
	return tools
}

func (s *Service) seed() {
	now := s.now()
	seeds := []struct {
		tool    domain.Tool
		profile telemetryProfile
	}{
		{
			tool: domain.Tool{
				ID: "CVD-01", Name: "Nimbus CVD", Type: "Deposition", Bay: "Thin Films / B03",
				Status: domain.StatusRunning, HealthScore: 96, CurrentLot: "LOT-24A7",
				Recipe: "oxide_180nm_r3", Operator: "M. Chen", LastMaintenance: now.Add(-72 * time.Hour),
			},
			profile: telemetryProfile{temperature: 412, pressure: 780, power: 14.2, throughput: 38},
		},
		{
			tool: domain.Tool{
				ID: "ETCH-02", Name: "Helios Plasma Etch", Type: "Etch", Bay: "Pattern Transfer / C12",
				Status: domain.StatusRunning, HealthScore: 88, CurrentLot: "LOT-24B1",
				Recipe: "gate_etch_v12", Operator: "A. Singh", LastMaintenance: now.Add(-118 * time.Hour),
			},
			profile: telemetryProfile{temperature: 68, pressure: 46, power: 22.8, throughput: 44},
		},
		{
			tool: domain.Tool{
				ID: "LITHO-01", Name: "Orion Stepper", Type: "Lithography", Bay: "Lithography / A07",
				Status: domain.StatusRunning, HealthScore: 98, CurrentLot: "LOT-24A9",
				Recipe: "metal1_align_v8", Operator: "J. Rivera", LastMaintenance: now.Add(-36 * time.Hour),
			},
			profile: telemetryProfile{temperature: 22.1, pressure: 760, power: 18.4, throughput: 52},
		},
		{
			tool: domain.Tool{
				ID: "MET-03", Name: "Atlas Metrology", Type: "Metrology", Bay: "Characterization / D04",
				Status: domain.StatusIdle, HealthScore: 99, Recipe: "cd_sweep_5x5",
				LastMaintenance: now.Add(-24 * time.Hour),
			},
			profile: telemetryProfile{temperature: 21.8, pressure: 760, power: 6.1, throughput: 30},
		},
		{
			tool: domain.Tool{
				ID: "WET-01", Name: "Cascade Clean", Type: "Wet Process", Bay: "Clean / B08",
				Status: domain.StatusMaintenance, HealthScore: 92, Operator: "R. Patel",
				LastMaintenance: now.Add(-8 * time.Hour),
			},
			profile: telemetryProfile{temperature: 64, pressure: 760, power: 8.5, throughput: 48},
		},
	}

	for index := range seeds {
		seed := seeds[index]
		seed.tool.UpdatedAt = now
		for pointIndex := 32; pointIndex > 0; pointIndex-- {
			phase := float64(32-pointIndex)/4 + float64(index)
			seed.tool.Telemetry = append(seed.tool.Telemetry, nextTelemetry(
				seed.tool.Status,
				seed.profile,
				phase,
				now.Add(-time.Duration(pointIndex)*2*time.Second),
			))
		}
		tool := seed.tool
		s.tools[tool.ID] = &tool
		s.profiles[tool.ID] = seed.profile
	}

	s.experiments = []domain.Experiment{
		{
			ID: "EXP-1042", Name: "Gate oxide uniformity sweep", Recipe: "oxide_180nm_r3",
			Owner: "Thin Films", Priority: "high", Status: "running",
			ToolIDs: []string{"CVD-01", "MET-03"}, ProgressPct: 64,
			CreatedAt: now.Add(-46 * time.Minute), StartedAt: now.Add(-42 * time.Minute),
		},
		{
			ID: "EXP-1043", Name: "Metal-1 overlay verification", Recipe: "metal1_align_v8",
			Owner: "Lithography", Priority: "normal", Status: "running",
			ToolIDs: []string{"LITHO-01", "MET-03"}, ProgressPct: 31,
			CreatedAt: now.Add(-27 * time.Minute), StartedAt: now.Add(-23 * time.Minute),
		},
		{
			ID: "EXP-1044", Name: "Etch endpoint sensitivity", Recipe: "gate_etch_v13",
			Owner: "Pattern Transfer", Priority: "normal", Status: "queued",
			ToolIDs: []string{"ETCH-02"}, ProgressPct: 0, CreatedAt: now.Add(-9 * time.Minute),
		},
	}

	s.alerts = []domain.Alert{
		{
			ID: "ALERT-201", ToolID: "ETCH-02", Severity: "warning",
			Title:     "Pressure drift trending upward",
			Message:   "Pressure is inside the recipe envelope but has moved 6.2% over the last 20 samples.",
			CreatedAt: now.Add(-12 * time.Minute), Active: true,
		},
	}
}

func nextTelemetry(status domain.ToolStatus, profile telemetryProfile, phase float64, at time.Time) domain.TelemetryPoint {
	activity := 1.0
	utilization := 91.0
	switch status {
	case domain.StatusIdle:
		activity = 0.18
		utilization = 4
	case domain.StatusPaused:
		activity = 0.35
		utilization = 12
	case domain.StatusMaintenance:
		activity = 0.12
		utilization = 0
	case domain.StatusFault:
		activity = 0.05
		utilization = 0
	}

	return domain.TelemetryPoint{
		Timestamp:      at,
		TemperatureC:   round(profile.temperature*(0.72+0.28*activity)+math.Sin(phase)*profile.temperature*0.004, 2),
		PressureMTorr:  round(profile.pressure*(0.84+0.16*activity)+math.Cos(phase*0.8)*profile.pressure*0.006, 2),
		PowerKW:        round(profile.power*activity+math.Sin(phase*1.3)*0.18, 2),
		UtilizationPct: round(clamp(utilization+math.Sin(phase)*3.2, 0, 100), 1),
		ThroughputWPH:  round(profile.throughput*activity+math.Cos(phase*0.7)*0.8, 1),
	}
}

func transition(current domain.ToolStatus, command string) (domain.ToolStatus, bool) {
	switch command {
	case "start":
		if current == domain.StatusIdle || current == domain.StatusPaused {
			return domain.StatusRunning, true
		}
	case "pause":
		if current == domain.StatusRunning {
			return domain.StatusPaused, true
		}
	case "stop":
		if current == domain.StatusRunning || current == domain.StatusPaused || current == domain.StatusMaintenance {
			return domain.StatusIdle, true
		}
	case "maintenance":
		if current == domain.StatusIdle || current == domain.StatusPaused {
			return domain.StatusMaintenance, true
		}
	case "clear_fault":
		if current == domain.StatusFault {
			return domain.StatusIdle, true
		}
	}
	return current, false
}

func cloneTool(tool domain.Tool) domain.Tool {
	tool.Telemetry = append([]domain.TelemetryPoint(nil), tool.Telemetry...)
	return tool
}

func cloneExperiments(experiments []domain.Experiment) []domain.Experiment {
	cloned := make([]domain.Experiment, len(experiments))
	for index := range experiments {
		cloned[index] = experiments[index]
		cloned[index].ToolIDs = append([]string(nil), experiments[index].ToolIDs...)
	}
	return cloned
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func clamp(value, minimum, maximum float64) float64 {
	return math.Max(minimum, math.Min(maximum, value))
}

func round(value float64, precision int) float64 {
	power := math.Pow(10, float64(precision))
	return math.Round(value*power) / power
}
