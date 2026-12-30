package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/style"
)

// make init once told the spinner of a step after it had stopped, and waited for ever.
func TestAStepAfterTheSpinnerStoppedDoesNotWait(t *testing.T) {
	var out bytes.Buffer
	step, done := spin(&out, style.Paint(false))
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		step("Formatting")
		done(true)
		step("Too late")
		done(true)
	}()

	select {
	case <-returned:
	case <-time.After(5 * time.Second):
		t.Fatal("the spinner is still waiting")
	}
	if !strings.Contains(out.String(), "✓ Formatting") {
		t.Errorf("the step is not ticked off: %q", out.String())
	}
	if strings.Contains(out.String(), "Too late") {
		t.Errorf("a step is shown after the spinner stopped: %q", out.String())
	}
}
