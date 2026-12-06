package playclient

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tamtom/play-console-cli/internal/cli/shared"
)

// ReadOnlyEdit returns the edit for a read-only command. When editID is
// empty, it opens a temporary edit. The caller must call done after the read;
// done deletes the temporary edit. A temporary edit is never committed, so it
// does not change the app.
func ReadOnlyEdit(ctx context.Context, service *Service, packageName, editID string) (string, func(), error) {
	if id := strings.TrimSpace(editID); id != "" {
		return id, func() {}, nil
	}
	if shared.IsDryRun(ctx) {
		return "", nil, shared.UsageError("--edit is required with --dry-run, because a temporary edit is a write")
	}
	createCtx, cancel := shared.ContextWithTimeout(ctx, service.Cfg)
	defer cancel()
	edit, err := service.API.Edits.Insert(packageName, nil).Context(createCtx).Do()
	if err != nil {
		return "", nil, shared.WrapGoogleAPIError("open a temporary edit (pass --edit to use an open edit)", err)
	}
	if edit == nil || strings.TrimSpace(edit.Id) == "" {
		return "", nil, fmt.Errorf("open a temporary edit: the API returned no edit ID")
	}
	done := func() {
		// Use a new context: the read can end with a canceled context.
		deleteCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		_ = service.API.Edits.Delete(packageName, edit.Id).Context(deleteCtx).Do()
	}
	return edit.Id, done, nil
}
