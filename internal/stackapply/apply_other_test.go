//go:build !darwin && !linux && !windows

package stackapply

import (
	"context"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
)

// F017-FR-016: apply is refused before any step on other platforms.
func TestApplyUnsupportedPlatform(t *testing.T) {
	plan, refusal := stack.BuildPlan(stack.Request{Target: "/work/shop", Choice: choice("python", "3.15", "none", "", "uv")})
	if refusal != nil {
		t.Fatal(*refusal)
	}
	l := &recordingLauncher{}
	if result := Apply(context.Background(), plan, l, Options{}); result.Outcome != "platform_unsupported" {
		t.Fatalf("%+v", result)
	}
	if len(l.launched) != 0 {
		t.Errorf("launched %d", len(l.launched))
	}
}
