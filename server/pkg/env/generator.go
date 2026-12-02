//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	// The commit this build is made from: BUILD_REF when the build passes it (an
	// image built without .git), else git's HEAD.
	ref := strings.TrimSpace(os.Getenv("BUILD_REF"))
	if ref == "" {
		cmd, b := exec.Command("git", "rev-parse", "HEAD"), new(strings.Builder)
		cmd.Stdout = b
		cmd.Run()
		ref = strings.TrimSpace(b.String())
	}
	// The frontend slices BUILD_REF[0:7]; a shorter ref makes every page panic.
	if len(ref) < 7 {
		fmt.Fprintln(os.Stderr, "error: no commit ref: pass BUILD_REF or build from a git checkout")
		os.Exit(1)
	}

	f, err := os.OpenFile("constants_generated.go", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.ModePerm)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
		return
	}
	defer f.Close()
	f.Write([]byte(fmt.Sprintf(`package env

var (
    BUILD_REF = "%s"
    BUILD_DATE = "%s"
)`, ref, time.Now().Format("20060102"))))
}
