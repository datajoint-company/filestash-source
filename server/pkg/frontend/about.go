package frontend

import (
	_ "embed"

	"fmt"
	"html"
	"net/http"
	"os"
	"strings"
	"text/template"

	. "github.com/mickael-kerjean/filestash/server/pkg/core"
	. "github.com/mickael-kerjean/filestash/server/pkg/env"
	"github.com/mickael-kerjean/filestash/server/pkg/extension"
	. "github.com/mickael-kerjean/filestash/server/pkg/kernel"
	. "github.com/mickael-kerjean/filestash/server/pkg/utils"
)

//go:embed static/about.html
var htmlAbout string

// Where a path of this version's source is: under FS_SOURCE_URL when the build
// is a fork that publishes its own, else in upstream's repository at the
// build's commit.
func sourceOf(path string) string {
	if SOURCE_URL != "" {
		return SOURCE_URL + path
	}
	return "https://github.com/mickael-kerjean/filestash/tree/" + BUILD_REF + path
}

func AboutHandler(ctx *App, res http.ResponseWriter, req *http.Request) {
	t, _ := template.
		New("about").
		Funcs(map[string]interface{}{
			"renderPlugin": func(lstr string, commit string) string {
				if len(lstr) == 0 {
					return "N/A"
				} else if commit == "" {
					return html.EscapeString(lstr)
				}
				list := strings.Split(lstr, " ")
				for i, _ := range list {
					list[i] = `<a href="` + html.EscapeString(sourceOf("/server/plugin/"+list[i])) +
						`" target="_blank">` + html.EscapeString(list[i]) + `</a>`
				}
				return strings.Join(list, " ")
			},
		}).
		Parse(Page(htmlAbout))

	t.Execute(res, struct {
		Version    string
		CommitHash string
		SourceURL  string
		Checksum   [2]string
		License    string
		Plugins    [4]string
	}{
		Version:    fmt.Sprintf("Filestash %s.%s", APP_VERSION, BUILD_DATE),
		CommitHash: BUILD_REF,
		SourceURL:  sourceOf(""),
		Checksum: [2]string{
			hashFileContent(func() string {
				exe, _ := os.Executable()
				return exe
			}(), 0),
			hashFileContent(GetAbsolutePath(CONFIG_PATH, "config.json"), 0),
		},
		License: strings.ToUpper(LICENSE),
		Plugins: [4]string{
			strings.Join(extension.ListOfPlugins.OSS, " "),
			strings.Join(extension.ListOfPlugins.Enterprise, " "),
			strings.Join(extension.ListOfPlugins.Custom, " "),
			strings.Join(extension.ListOfPlugins.Apps, " "),
		},
	})
}

func hashFileContent(path string, n int) string {
	f, err := os.OpenFile(path, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return ""
	}
	defer f.Close()
	return HashStream(f, n)
}
