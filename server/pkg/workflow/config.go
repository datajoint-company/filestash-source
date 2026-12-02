package workflow

import (
	"os"
	"strconv"
	"strings"

	. "github.com/mickael-kerjean/filestash/server/pkg/config"
	. "github.com/mickael-kerjean/filestash/server/pkg/core"
	. "github.com/mickael-kerjean/filestash/server/pkg/kernel"
)

func init() {
	Hooks.Register.Onload(func() {
		PluginEnable()
		PluginNumberWorker()
		PluginMaxQueue()
	})
}

var PluginEnable = func() bool {
	return Config.Get("features.workflow.enable").Schema(func(f *FormElement) *FormElement {
		if f == nil {
			f = &FormElement{}
		}
		f.Name = "enable"
		f.Type = "enable"
		f.Target = []string{"workflow_workers", "workflow_max_queue"}
		f.Description = "Enable/Disable workflows. Off unless FS_WORKFLOW_ENABLE is set."
		f.Default = enabledByDefault()
		return f
	}).Bool()
}

var PluginNumberWorker = func() int {
	return Config.Get("features.workflow.workers").Schema(func(f *FormElement) *FormElement {
		if f == nil {
			f = &FormElement{}
		}
		f.Id = "workflow_workers"
		f.Name = "workers"
		f.Type = "number"
		f.Description = "Number of workers running in parallel. Default: 1"
		f.Default = 1
		return f
	}).Int()
}

var PluginMaxQueue = func() int {
	return Config.Get("features.workflow.max_queue").Schema(func(f *FormElement) *FormElement {
		if f == nil {
			f = &FormElement{}
		}
		f.Id = "workflow_max_queue"
		f.Name = "max_queue"
		f.Type = "number"
		f.Description = "Maximum number of queued jobs per workflow. Default: 5"
		f.Default = 5
		return f
	}).Int()
}

// enabledByDefault keeps workflows off unless FS_WORKFLOW_ENABLE is true. DataJoint
// change: upstream turns them on, and their actions can send email or call URLs.
func enabledByDefault() bool {
	on, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("FS_WORKFLOW_ENABLE")))
	return err == nil && on
}
