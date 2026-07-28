package domain

import "time"

type ToolStatus string

const (
	StatusIdle        ToolStatus = "idle"
	StatusRunning     ToolStatus = "running"
	StatusPaused      ToolStatus = "paused"
	StatusMaintenance ToolStatus = "maintenance"
	StatusFault       ToolStatus = "fault"
)

type TelemetryPoint struct {
	Timestamp      time.Time `json:"timestamp"`
	TemperatureC   float64   `json:"temperatureC"`
	PressureMTorr  float64   `json:"pressureMTorr"`
	PowerKW        float64   `json:"powerKW"`
	UtilizationPct float64   `json:"utilizationPct"`
	ThroughputWPH  float64   `json:"throughputWPH"`
}

type Tool struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Type            string           `json:"type"`
	Bay             string           `json:"bay"`
	Status          ToolStatus       `json:"status"`
	HealthScore     int              `json:"healthScore"`
	CurrentLot      string           `json:"currentLot,omitempty"`
	Recipe          string           `json:"recipe,omitempty"`
	Operator        string           `json:"operator,omitempty"`
	LastMaintenance time.Time        `json:"lastMaintenance"`
	UpdatedAt       time.Time        `json:"updatedAt"`
	Telemetry       []TelemetryPoint `json:"telemetry"`
}

type Alert struct {
	ID        string    `json:"id"`
	ToolID    string    `json:"toolId"`
	Severity  string    `json:"severity"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
	Active    bool      `json:"active"`
}

type Experiment struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Recipe      string    `json:"recipe"`
	Owner       string    `json:"owner"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	ToolIDs     []string  `json:"toolIds"`
	ProgressPct int       `json:"progressPct"`
	CreatedAt   time.Time `json:"createdAt"`
	StartedAt   time.Time `json:"startedAt,omitempty"`
}

type Overview struct {
	GeneratedAt       time.Time `json:"generatedAt"`
	ToolsOnline       int       `json:"toolsOnline"`
	ToolsTotal        int       `json:"toolsTotal"`
	ActiveTools       int       `json:"activeTools"`
	ActiveExperiments int       `json:"activeExperiments"`
	AverageHealth     int       `json:"averageHealth"`
	AverageYieldPct   float64   `json:"averageYieldPct"`
	ThroughputWPH     float64   `json:"throughputWPH"`
	OpenAlerts        int       `json:"openAlerts"`
}

type StreamSnapshot struct {
	Overview    Overview     `json:"overview"`
	Tools       []Tool       `json:"tools"`
	Experiments []Experiment `json:"experiments"`
	Alerts      []Alert      `json:"alerts"`
}

type Event struct {
	Type    string         `json:"type"`
	At      time.Time      `json:"at"`
	Payload StreamSnapshot `json:"payload"`
}

type CommandRequest struct {
	Command string `json:"command"`
	Reason  string `json:"reason"`
	Actor   string `json:"actor"`
}

type CommandResult struct {
	CommandID string     `json:"commandId"`
	ToolID    string     `json:"toolId"`
	Previous  ToolStatus `json:"previousStatus"`
	Current   ToolStatus `json:"currentStatus"`
	Accepted  bool       `json:"accepted"`
	Message   string     `json:"message"`
	CreatedAt time.Time  `json:"createdAt"`
}

type CreateExperimentRequest struct {
	Name     string   `json:"name"`
	Recipe   string   `json:"recipe"`
	Owner    string   `json:"owner"`
	Priority string   `json:"priority"`
	ToolIDs  []string `json:"toolIds"`
}

type AuditEntry struct {
	ID             string     `json:"id"`
	At             time.Time  `json:"at"`
	Actor          string     `json:"actor"`
	Action         string     `json:"action"`
	Resource       string     `json:"resource"`
	PreviousStatus ToolStatus `json:"previousStatus,omitempty"`
	CurrentStatus  ToolStatus `json:"currentStatus,omitempty"`
	Reason         string     `json:"reason"`
	IdempotencyKey string     `json:"idempotencyKey,omitempty"`
}
