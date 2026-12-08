package token

import (
	_ "embed"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"

	. "github.com/mickael-kerjean/filestash/server/pkg/core"
	. "github.com/mickael-kerjean/filestash/server/pkg/kernel"
	. "github.com/mickael-kerjean/filestash/server/pkg/utils"
)

//go:embed handler.html
var HTML string

func Handler(ctx *App, res http.ResponseWriter, req *http.Request) {
	if !pageEnabled() {
		SendErrorResult(res, ErrNotFound)
		return
	}
	if mode := req.Header.Get("Sec-Fetch-Mode"); mode != "" && mode != "navigate" {
        SendErrorResult(res, ErrNotAllowed)
        return
	}
	res.Header().Set("Content-Type", "text/html")
	res.Header().Set("Cache-Control", "no-store")
	res.Header().Set("X-Frame-Options", "DENY")
	res.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	template.
		Must(template.New("app").Parse(Page(HTML))).
		Execute(
			res,
			struct {
				Token    string
			}{
				Token:    ctx.Authorization,
			},
		)
}

// pageEnabled gates this page, which shows the session token so that a sync
// client can use it outside the browser. Off unless FS_SESSION_TOKEN_ENABLE is true.
func pageEnabled() bool {
	on, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("FS_SESSION_TOKEN_ENABLE")))
	return err == nil && on
}
