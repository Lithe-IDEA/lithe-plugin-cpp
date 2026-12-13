package cmake

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

func TestProject(t *testing.T) {
	root := t.TempDir()
	write := func(path, text string) {
		p := filepath.Join(root, "app", path)
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(text), 0644); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := Model(root, "../outside"); e == nil {
		t.Fatal("accepted parent")
	}
	write("CMakeLists.txt", "cmake_minimum_required(VERSION 3.20)\nproject(demo NONE)\nadd_custom_target(sample)\n")
	write("build/.cmake/api/v1/reply/index-1.json", `{"objects":[{"kind":"codemodel","version":{"major":2},"jsonFile":"model.json"}]}`)
	write("build/.cmake/api/v1/reply/model.json", `{"configurations":[{"projects":[{"name":"demo"}],"targets":[{"name":"test"},{"name":"build"}]}]}`)
	m, err := Model(root, "app")
	if err != nil || len(m.Projects) != 1 || m.Projects[0].Name != "demo" || len(m.Tasks) != 2 || m.Tasks[0].Name != "build" || m.Tasks[1].Name != "test" {
		t.Fatal(m, err)
	}
	write("build/.cmake/api/v1/reply/model.json", `{"configurations":[{"name":"Release","targets":[{"name":"app","jsonFile":"release.json"}]},{"name":"Debug","targets":[{"name":"app","jsonFile":"debug.json"}]}]}`)
	write("build/.cmake/api/v1/reply/release.json", `{"name":"app","type":"EXECUTABLE","artifacts":[{"path":"Release/app"}]}`)
	write("build/.cmake/api/v1/reply/debug.json", `{"name":"app","type":"EXECUTABLE","artifacts":[{"path":"Debug/app"}]}`)
	m, err = Model(root, "app")
	if err != nil || len(m.Targets) != 1 || m.Targets[0].Properties["configuration"] != "Debug" || m.Targets[0].Properties["artifact"] != "Debug/app" {
		t.Fatal(m, err)
	}
	write("build/.cmake/api/v1/reply/model.json", "{")
	var coded *lithe.PluginError
	if _, e := Model(root, "app"); !errors.As(e, &coded) || coded.Code() != "model.unreadable" || strings.Contains(coded.Message(), root) {
		t.Fatal("malformed input", e)
	}
	if _, e := Model(root, "missing"); !errors.As(e, &coded) || coded.Code() != "project.invalidRoot" {
		t.Fatal("missing root", e)
	}
}

func TestToolIntegration(t *testing.T) {
	if os.Getenv("TEST_TOOL") == "" {
		t.Skip("set TEST_TOOL=1 for real tool")
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	run := func(args ...string) {
		cmd := exec.CommandContext(ctx, "cmake", args...)
		cmd.Dir = dir
		cmd.WaitDelay = time.Second
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	q := filepath.Join(dir, "build/.cmake/api/v1/query")
	if err := os.MkdirAll(q, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(q, "codemodel-v2"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "CMakeLists.txt"), []byte("cmake_minimum_required(VERSION 3.20)\nproject(demo NONE)\nadd_custom_target(sample)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run("-S", ".", "-B", "build", "-DCMAKE_EXPORT_COMPILE_COMMANDS=ON")
	m, err := Model(dir, ".")
	if err != nil || len(m.Tasks) != 1 || m.Tasks[0].Name != "sample" {
		t.Fatal(m, err)
	}
	run("--build", "build", "--target", m.Tasks[0].Name)
}
