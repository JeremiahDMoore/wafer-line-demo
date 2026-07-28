package fab

import (
	"path/filepath"
	"testing"

	"github.com/JeremiahDMoore/fab2-go-project/internal/audit"
	"github.com/JeremiahDMoore/fab2-go-project/internal/domain"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	log, err := audit.New(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatalf("audit.New() error = %v", err)
	}
	return NewService(log)
}

func TestCommandToolIsIdempotent(t *testing.T) {
	t.Parallel()
	service := newTestService(t)

	first, err := service.CommandTool("MET-03", "test-key", domain.CommandRequest{
		Command: "start",
		Actor:   "test.operator",
	})
	if err != nil {
		t.Fatalf("first CommandTool() error = %v", err)
	}

	second, err := service.CommandTool("MET-03", "test-key", domain.CommandRequest{
		Command: "start",
		Actor:   "test.operator",
	})
	if err != nil {
		t.Fatalf("second CommandTool() error = %v", err)
	}

	if first.CommandID != second.CommandID {
		t.Fatalf("idempotent command IDs differ: %q != %q", first.CommandID, second.CommandID)
	}
	tool, _ := service.Tool("MET-03")
	if tool.Status != domain.StatusRunning {
		t.Fatalf("tool status = %q, want %q", tool.Status, domain.StatusRunning)
	}
}

func TestInvalidTransitionIsRejected(t *testing.T) {
	t.Parallel()
	service := newTestService(t)

	_, err := service.CommandTool("LITHO-01", "invalid-transition", domain.CommandRequest{
		Command: "start",
	})
	if err != ErrInvalidTransition {
		t.Fatalf("CommandTool() error = %v, want %v", err, ErrInvalidTransition)
	}
}

func TestInjectFaultAndRecover(t *testing.T) {
	t.Parallel()
	service := newTestService(t)

	tool, err := service.InjectFault("CVD-01")
	if err != nil {
		t.Fatalf("InjectFault() error = %v", err)
	}
	if tool.Status != domain.StatusFault {
		t.Fatalf("faulted status = %q, want %q", tool.Status, domain.StatusFault)
	}

	result, err := service.CommandTool("CVD-01", "clear-fault", domain.CommandRequest{
		Command: "clear_fault",
		Reason:  "Validated chamber and reset interlock",
	})
	if err != nil {
		t.Fatalf("CommandTool(clear_fault) error = %v", err)
	}
	if result.Current != domain.StatusIdle {
		t.Fatalf("recovered status = %q, want %q", result.Current, domain.StatusIdle)
	}
}

func TestCreateExperimentValidatesTools(t *testing.T) {
	t.Parallel()
	service := newTestService(t)

	_, err := service.CreateExperiment(domain.CreateExperimentRequest{
		Name:    "Bad experiment",
		Recipe:  "recipe-v1",
		ToolIDs: []string{"UNKNOWN"},
	})
	if err != ErrInvalidExperiment {
		t.Fatalf("CreateExperiment() error = %v, want %v", err, ErrInvalidExperiment)
	}

	experiment, err := service.CreateExperiment(domain.CreateExperimentRequest{
		Name:    "CD verification",
		Recipe:  "cd-sweep-v2",
		Owner:   "Metrology",
		ToolIDs: []string{"MET-03"},
	})
	if err != nil {
		t.Fatalf("CreateExperiment() error = %v", err)
	}
	if experiment.Status != "queued" {
		t.Fatalf("experiment status = %q, want queued", experiment.Status)
	}
}
