package files

import (
	"context"
	"net/http"
	"strings"

	. "github.com/mickael-kerjean/filestash/server/pkg/core"
	. "github.com/mickael-kerjean/filestash/server/pkg/kernel"
	. "github.com/mickael-kerjean/filestash/server/pkg/utils"

	"github.com/mickael-kerjean/filestash/server/pkg/permissions"
)

// COUNT_LIMIT bounds the work of one count: a folder holding more shows "10,000+",
// and its size covers only the files counted.
const COUNT_LIMIT = 10000

// LIST_LIMIT bounds the folder listings of one walk, which COUNT_LIMIT cannot:
// folders are not files, so a tree of empty folders would never reach it.
const LIST_LIMIT = 1000

type fileCounter interface {
	CountFiles(path string, limit int) (count int, size int64, capped bool, err error)
}

// FileCount reports how many files sit under a folder and their total bytes, subfolders included.
func FileCount(ctx *App, res http.ResponseWriter, req *http.Request) {
	if permissions.CanRead(ctx) == false {
		SendErrorResult(res, ErrPermissionDenied)
		return
	}
	path, err := PathBuilder(ctx, req.URL.Query().Get("path"))
	if err != nil {
		SendErrorResult(res, err)
		return
	}
	if !strings.HasSuffix(path, "/") {
		SendErrorResult(res, ErrNotValid)
		return
	}
	canList := func(p string) error {
		for _, auth := range Hooks.Get.AuthorisationMiddleware() {
			if err := auth.Ls(ctx, p); err != nil {
				return err
			}
		}
		return nil
	}
	if err = canList(path); err != nil {
		SendErrorResult(res, err)
		return
	}
	count, size, capped, err := countFiles(ctx.Context, ctx.Backend, path, COUNT_LIMIT, canList, foldersMayBeRefused())
	if err != nil {
		SendErrorResult(res, err)
		return
	}
	SendSuccessResult(res, map[string]any{"count": count, "size": size, "capped": capped})
}

// foldersMayBeRefused is true when an authorization hook could refuse a
// subfolder of a folder it allows. A hook that never does says so with
// AllowsEveryListing; the read-only hook is one.
func foldersMayBeRefused() bool {
	for _, auth := range Hooks.Get.AuthorisationMiddleware() {
		if a, ok := auth.(interface{ AllowsEveryListing() bool }); !ok || !a.AllowsEveryListing() {
			return true
		}
	}
	return false
}

// canList is checked on every subfolder the walk enters; refused ones are skipped.
// A backend's own count sees no subfolders, so it is used only when no folder
// may be refused.
func countFiles(goctx context.Context, backend IBackend, path string, limit int, canList func(string) error, mayRefuse bool) (int, int64, bool, error) {
	if c, ok := backend.(fileCounter); ok && !mayRefuse {
		count, size, capped, err := c.CountFiles(path, limit)
		if err != ErrNotImplemented {
			return count, size, capped, err
		}
	}
	return walkCount(goctx, backend, path, limit, canList)
}

// walkCount lists folder by folder, for backends with no recursive listing.
func walkCount(goctx context.Context, backend IBackend, root string, limit int, canList func(string) error) (count int, size int64, capped bool, err error) {
	queue := []string{root}
	for listings := 0; len(queue) > 0; listings++ {
		if err := goctx.Err(); err != nil {
			return count, size, capped, err
		}
		if listings >= LIST_LIMIT {
			return count, size, true, nil
		}
		dir := queue[0]
		queue = queue[1:]
		entries, err := backend.Ls(dir)
		if err != nil {
			Log.Warning("files::count ls '%s': %s", dir, err.Error())
			return count, size, capped, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				sub := dir + entry.Name() + "/"
				if canList(sub) == nil {
					queue = append(queue, sub)
				}
				continue
			}
			if count >= limit {
				return count, size, true, nil
			}
			count++
			size += entry.Size()
		}
	}
	return count, size, false, nil
}
