package main

import (
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

const workflowDir = ".github/workflows"

func TestCIWorkflowTokenPermissions(t *testing.T) {
	var workflow struct {
		Permissions map[string]string
		Jobs        map[string]struct{ Permissions map[string]string }
	}
	readWorkflow(t, "ci.yml", &workflow)
	want := map[string]string{"contents": "read"}
	if !maps.Equal(workflow.Permissions, want) {
		t.Errorf("CI workflow permissions = %v, want %v", workflow.Permissions, want)
	}
	for name, job := range workflow.Jobs {
		for scope, grant := range job.Permissions {
			if grant != "none" && want[scope] != grant {
				t.Errorf("CI job %s grants %s: %s beyond the workflow token permissions", name, scope, grant)
			}
		}
	}
}

func TestWorkflowActionPins(t *testing.T) {
	entries, err := os.ReadDir(workflowDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		ext := filepath.Ext(entry.Name())
		if entry.IsDir() || (ext != ".yml" && ext != ".yaml") {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			var workflow struct {
				Jobs map[string]struct {
					Uses  string
					Steps []struct{ Uses string }
				}
			}
			readWorkflow(t, entry.Name(), &workflow)
			for name, job := range workflow.Jobs {
				checkActionPin(t, name, job.Uses)
				for _, step := range job.Steps {
					checkActionPin(t, name, step.Uses)
				}
			}
		})
	}
}

func readWorkflow(t *testing.T, file string, workflow any) {
	t.Helper()
	path := filepath.Join(workflowDir, file)
	config := viper.New()
	config.SetConfigFile(path)
	if err := config.ReadInConfig(); err != nil {
		t.Fatalf("read workflow %q: %v", path, err)
	}
	if err := config.Unmarshal(workflow); err != nil {
		t.Fatalf("decode workflow %q: %v", path, err)
	}
}

func checkActionPin(t *testing.T, job, action string) {
	t.Helper()
	if action == "" || strings.HasPrefix(action, "./") || strings.HasPrefix(action, "docker://") {
		return
	}
	_, ref, _ := strings.Cut(action, "@")
	if sha, err := hex.DecodeString(ref); err != nil || len(sha) != 20 {
		t.Errorf("job %s uses %q without a full commit SHA", job, action)
	}
}
