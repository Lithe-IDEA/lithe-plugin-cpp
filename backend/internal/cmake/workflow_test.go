package cmake

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
)

func TestArtifacts(t *testing.T) {
	for _, name := range []string{"../bad", ".", "/bin/tool", "C:/bin/tool", "a\\b"} {
		if validArtifact(name) {
			t.Fatal(name)
		}
	}
}

func TestStarters(t *testing.T) {
	if os.Getenv("TEST_TOOL") == "" {
		t.Skip("set TEST_TOOL=1")
	}
	for _, lang := range []string{"cpp", "c"} {
		t.Run(lang, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			ws := t.TempDir()
			dir := filepath.Join(ws, "new app")
			if e := os.CopyFS(dir, os.DirFS("../../../templates/"+lang)); e != nil {
				t.Fatal(e)
			}
			f, e := os.OpenFile(filepath.Join(dir, "CMakeLists.txt"), os.O_APPEND|os.O_WRONLY, 0644)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.WriteString("add_library(helper STATIC main." + lang + ")\nadd_dependencies(app helper)\n"); e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			res, e := configure(ctx, nil, dir, nil)
			if e != nil || res.ExitCode != 0 {
				t.Fatal(res, e)
			}
			if cache, e := os.ReadFile(filepath.Join(dir, "build", "CMakeCache.txt")); e != nil || !strings.Contains(string(cache), "CMAKE_BUILD_TYPE:STRING=Debug") {
				t.Fatal("first configure must default to Debug", e)
			}
			var deps lithe.BuildDependencies
			m, e := readModel(ws, "new app", &deps)
			if e != nil || len(m.Targets) != 1 || m.Targets[0].Name != "app" {
				t.Fatal(m, e)
			}
			linked := false
			for _, d := range deps.Dependencies {
				if d.Name == "app" && len(d.Children) > 0 && d.Children[0].Name == "helper" {
					linked = true
				}
			}
			if !linked {
				t.Fatal(deps)
			}
			r := lithe.BuildRunRequest{}
			r.Root = "new app"
			r.Target = &lithe.BuildSelection{Name: "app"}
			plan, e := prepare(ctx, nil, ws, r)
			if e != nil {
				t.Fatal(e)
			}
			program := filepath.Join(ws, plan.Program)
			result, e := process.Run(ctx, dir, nil, "cmake", "-E", "env", "--", program)
			if e != nil || result.ExitCode != 0 || !strings.Contains(result.Output, "Hello, Lithe!") {
				t.Fatal(result, e)
			}
			cases, e := discover(ctx, dir, nil)
			if e != nil || len(cases.Tests) != 1 || cases.Tests[0].Case != "smoke" {
				t.Fatal(cases, e)
			}
			res, e = process.Run(ctx, dir, nil, "ctest", "--test-dir", "build", "-R", "^smoke$", "--no-tests=error")
			if e != nil || res.ExitCode != 0 {
				t.Fatal(res, e)
			}
		})
	}
}
