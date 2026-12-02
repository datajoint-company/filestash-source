// Package plg_authorisation_readonly makes a Filestash instance read-only.
//
// With features.protection.read_only on (default from FS_READ_ONLY), every
// write -- mkdir, rm, mv, save (upload) and touch -- is refused on the server,
// whatever the backend and whatever the storage credentials would allow. The
// files page derives its permissions from these same checks, so the write
// controls disappear too. Listing and reading are untouched.
//
// It is a second layer, not the first: the storage credentials should be
// read-only as well.
package plg_authorisation_readonly

import (
	"os"
	"strconv"
	"strings"

	. "github.com/mickael-kerjean/filestash/server/common"
)

var readOnly = func() bool {
	return Config.Get("features.protection.read_only").Schema(func(f *FormElement) *FormElement {
		if f == nil {
			f = &FormElement{}
		}
		f.Default = defaultFromEnv("FS_READ_ONLY")
		f.Name = "read_only"
		f.Type = "boolean"
		f.Description = "Refuse every write (create, upload, rename, move, delete) on the server. Default from FS_READ_ONLY."
		return f
	}).Bool()
}

// defaultFromEnv reads a boolean from the environment. A value that does not
// parse turns read-only on: for this setting, failing closed is the safe side.
func defaultFromEnv(name string) bool {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return false
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		Log.Warning("config: %s=%q is not a boolean; read-only is on", name, v)
		return true
	}
	return b
}

func init() {
	Hooks.Register.Onload(func() { readOnly() })
	Hooks.Register.AuthorisationMiddleware(readOnlyAuth{})
}

type readOnlyAuth struct{}

func deny() error {
	if readOnly() {
		return ErrPermissionDenied
	}
	return nil
}

// AllowsEveryListing tells the file count that this hook never refuses a listing.
func (readOnlyAuth) AllowsEveryListing() bool { return true }

func (readOnlyAuth) Ls(ctx *App, path string) error            { return nil }
func (readOnlyAuth) Cat(ctx *App, path string) error           { return nil }
func (readOnlyAuth) Stat(ctx *App, path string) error          { return nil }
func (readOnlyAuth) Mkdir(ctx *App, path string) error         { return deny() }
func (readOnlyAuth) Rm(ctx *App, path string) error            { return deny() }
func (readOnlyAuth) Mv(ctx *App, from string, to string) error { return deny() }
func (readOnlyAuth) Save(ctx *App, path string) error          { return deny() }
func (readOnlyAuth) Touch(ctx *App, path string) error         { return deny() }
