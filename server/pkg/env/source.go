package env

import (
	"os"
	"strings"
)

// SOURCE_URL is where the source of this version is published, linked as given
// from the About page. A modified Filestash must offer its users its own source
// (AGPL-3.0 section 13), so a fork sets FS_SOURCE_URL; unset, the About page
// links upstream's repository at BUILD_REF.
var SOURCE_URL = strings.TrimRight(os.Getenv("FS_SOURCE_URL"), "/")
