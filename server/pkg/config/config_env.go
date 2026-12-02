package config

import (
	"os"
	"strconv"
	"strings"

	. "github.com/mickael-kerjean/filestash/server/pkg/utils"
)

// DataJoint: the file browser's settings a deployment sets from the
// environment (FS_*), so they're versioned in deployment config rather than
// kept in the Admin Console, whose state a kubernetes deployment doesn't
// persist. Upstream's defaultValue reads the environment too; these validate
// what they read and say so in the log when they ignore it.

// Declared once so the advertised Opts and the value accepted from the
// environment cannot drift apart.
var (
	filePageViewOpts = []string{"list", "grid"}
	filePageSortOpts = []string{"type", "date", "name"}
)

// DefaultValueInt reads an int setting. A non-positive value falls back to dval
// where dval is itself positive: zip_timeout feeds a timeout, and 0 would make
// every zip time out the instant it starts. upload_chunk_size has dval 0 and
// keeps 0 as its "no chunking" value.
func DefaultValueInt(dval int, envName string) int {
	v := strings.TrimSpace(os.Getenv(envName))
	if v == "" {
		return dval
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		Log.Warning("config: %s=%q is not an integer, using %d", envName, v, dval)
		return dval
	}
	if n <= 0 && dval > 0 {
		Log.Warning("config: %s=%d is not positive, using %d", envName, n, dval)
		return dval
	}
	return n
}

// defaultValueBool reads a bool setting: 1/true/yes/on or 0/false/no/off. Any
// other value warns and keeps dval, rather than silently reading as false.
func defaultValueBool(dval bool, envName string) bool {
	v := strings.TrimSpace(os.Getenv(envName))
	switch strings.ToLower(v) {
	case "":
		return dval
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	Log.Warning("config: %s=%q is not a boolean, using %v", envName, v, dval)
	return dval
}

// defaultValueEnum reads a select setting, rejecting anything outside opts: an
// unknown view makes the file list throw.
func defaultValueEnum(dval string, envName string, opts []string) string {
	v := strings.TrimSpace(os.Getenv(envName))
	if v == "" {
		return dval
	}
	for _, opt := range opts {
		if v == opt {
			return v
		}
	}
	Log.Warning("config: %s=%q is not one of [%s], using %q", envName, v, strings.Join(opts, " "), dval)
	return dval
}
