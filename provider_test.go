package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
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
	if _, e := projectModel(root, "../outside"); e == nil {
		t.Fatal("accepted parent")
	}
	write("CMakeLists.txt", "cmake_minimum_required(VERSION 3.20)\nproject(demo NONE)\nadd_custom_target(sample)\n")
	write("build/.cmake/api/v1/reply/index-1.json", `{"objects":[{"kind":"codemodel","version":{"major":2},"jsonFile":"model.json"}]}`)
	write("build/.cmake/api/v1/reply/model.json", `{"configurations":[{"projects":[{"name":"demo"}],"targets":[{"name":"test"},{"name":"build"}]}]}`)
	m, err := projectModel(root, "app")
	if err != nil || len(m.Projects) != 1 || m.Projects[0].Name != "demo" || len(m.Tasks) != 2 || m.Tasks[0].Name != "build" || m.Tasks[1].Name != "test" {
		t.Fatal(m, err)
	}
	write("build/.cmake/api/v1/reply/model.json", "{")
	if _, e := projectModel(root, "app"); e == nil {
		t.Fatal("accepted malformed input")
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
	m, err := projectModel(dir, ".")
	if err != nil || len(m.Tasks) != 1 || m.Tasks[0].Name != "sample" {
		t.Fatal(m, err)
	}
	run("--build", "build", "--target", m.Tasks[0].Name)
}
