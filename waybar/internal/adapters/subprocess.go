// subprocess.go — shared cached exec helper for facade adapters.
package adapters

import (
	"context"
	"os/exec"
	"time"
)

// RunCmd executes a command and returns its combined stdout bytes.
// Respects ctx for cancellation.
func RunCmd(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, args[0], args[1:]...).Output()
}

// InPath returns true if the binary name is findable via PATH.
func InPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
