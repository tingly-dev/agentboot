package claude

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/tingly-dev/agentboot"
	"github.com/tingly-dev/agentboot/process"
)

type recordFactory struct{ specs []process.LaunchSpec }

func (f *recordFactory) Start(_ context.Context, spec process.LaunchSpec) (process.Handle, error) {
	f.specs = append(f.specs, spec)
	return nil, errors.New("stop here")
}

// A host factory gets the launch of the real CLI, not the test sentinel that
// NewAgentWithFactory installs.
func TestNewAgentWithProcessFactoryLaunchesTheRealBinary(t *testing.T) {
	real, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("no claude CLI on PATH")
	}
	t.Setenv("CLAUDE_CLI_PATH", real)
	f := &recordFactory{}
	a := NewAgentWithProcessFactory(DefaultConfig(), f)
	_, _ = a.Execute(context.Background(), "hi", agentboot.ExecutionOptions{LaunchExtra: []byte(`{"x":1}`)})
	if len(f.specs) == 0 {
		t.Fatal("the launch did not reach the factory")
	}
	if got := f.specs[0].Command[0]; got == "claude-fixture-binary" {
		t.Fatalf("binary = %q, the test sentinel", got)
	}
	if string(f.specs[0].LaunchExtra) != `{"x":1}` {
		t.Fatalf("LaunchExtra = %s", f.specs[0].LaunchExtra)
	}
}
