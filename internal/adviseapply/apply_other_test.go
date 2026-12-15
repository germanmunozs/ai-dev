//go:build !((darwin && !ios) || (linux && !android) || windows)

package adviseapply

import (
	"os"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

func TestApplyPlatformUnsupported(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if res := Apply(root, advise.Plan{}, func(advise.Target) bool { return true }); res.Outcome != "platform_unsupported" || len(res.Written) != 0 {
		t.Fatalf("%+v", res)
	}
}
