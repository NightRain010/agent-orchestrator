package opencodev2

import (
	"context"

	"github.com/aoagents/agent-orchestrator/backend/internal/adapters/agent/opencode"
)

// DataHome returns the user's native XDG data home without creating or forcing
// an isolated opencode-v2-home directory.
func DataHome(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return opencode.UserDataHome()
}

// SetDataHome is intentionally a no-op so opencode-v2 inherits the user's
// XDG_DATA_HOME instead of breaking mise and other XDG-based tool managers.
func SetDataHome(_ map[string]string, _ string) {}

// LaunchDataHome returns the user's native XDG data home without overriding
// XDG_DATA_HOME or migrating/syncing an isolated store.
func LaunchDataHome(ctx context.Context, _, _, _ string, _ map[string]string) (string, error) {
	return DataHome(ctx)
}
