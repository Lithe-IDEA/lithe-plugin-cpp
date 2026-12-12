package main

import (
	"context"
	"encoding/json"
	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

type cmakeRef struct{ ID, Name, JSONFile string }
type cmakeInfo struct {
	Name, Type   string
	Artifacts    []struct{ Path string }
	Dependencies []struct{ ID string }
}

func validArtifact(name string) bool {
	return fs.ValidPath(name) && name != "." && !strings.ContainsAny(name, "\\:\x00")
}
func configure(ctx context.Context, dir string, env map[string]string) (lithe.BuildResult, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return lithe.BuildResult{}, err
	}
	defer root.Close()
	const query = "build/.cmake/api/v1/query/client-lithe"
	if err = root.MkdirAll(query, 0755); err != nil {
		return lithe.BuildResult{}, err
	}
	file, err := root.OpenFile(query+"/codemodel-v2", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err == nil {
		if err = file.Close(); err != nil {
			return lithe.BuildResult{}, err
		}
	} else if !os.IsExist(err) {
		return lithe.BuildResult{}, err
	}
	return tool(ctx, dir, env, "cmake", "-S", ".", "-B", "build", "-DCMAKE_EXPORT_COMPILE_COMMANDS=ON")
}
func selectArtifact(ws, root, name string) (string, string, error) {
	m, err := projectModel(ws, root)
	if err != nil {
		return "", "", err
	}
	for _, t := range m.Targets {
		if t.Name == name && name != "" && !strings.HasPrefix(name, "-") {
			return t.Properties["artifact"].(string), t.Properties["configuration"].(string), nil
		}
	}
	return "", "", fs.ErrInvalid
}
func prepare(ctx context.Context, ws string, r lithe.BuildRunRequest) (lithe.BuildDebugPlan, error) {
	var plan lithe.BuildDebugPlan
	if r.Target == nil {
		return plan, fs.ErrInvalid
	}
	dir, err := instanceDir(ws, r.Root)
	if err != nil {
		return plan, err
	}
	name := r.Target.Name
	_, config, err := selectArtifact(ws, r.Root, name)
	if err != nil {
		return plan, err
	}
	args := []string{"--build", "build", "--target", name}
	if config != "" {
		args = append(args, "--config", config)
	}
	res, err := tool(ctx, dir, r.Environment, "cmake", args...)
	if err != nil {
		return plan, err
	}
	if res.ExitCode != 0 {
		return plan, lithe.NewPluginError("cmake.buildFailed", "CMake build failed. Check the target in the Build window.")
	}
	artifact, _, err := selectArtifact(ws, r.Root, name)
	if err != nil {
		return plan, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return plan, err
	}
	defer root.Close()
	file := path.Join("build", artifact)
	if info, e := root.Stat(filepath.FromSlash(file)); e != nil || !info.Mode().IsRegular() {
		return plan, fs.ErrInvalid
	}
	return lithe.BuildDebugPlan{Program: path.Join(r.Root, file), Arguments: append([]string{}, r.UserArguments...), WorkingDirectory: r.Root, Environment: map[string]string{}}, nil
}
func discover(ctx context.Context, dir string, env map[string]string) (out lithe.BuildDiscovery, err error) {
	result, err := tool(ctx, dir, env, "ctest", "--test-dir", "build", "--show-only=json-v1")
	if err != nil {
		return out, err
	}
	var doc struct{ Tests []struct{ Name string } }
	if result.ExitCode != 0 || json.Unmarshal([]byte(result.Output), &doc) != nil {
		return out, lithe.NewPluginError("ctest.discoveryFailed", "Configure CMake before discovering tests.")
	}
	for _, t := range doc.Tests {
		out.Tests = append(out.Tests, lithe.BuildTest{Suite: "CTest", Case: t.Name})
	}
	return out, nil
}
func features(ws *string) lithe.BuildProvider {
	return lithe.BuildProvider{
		Execute: func(r lithe.BuildExecuteRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			if r.Task != "configure" {
				return lithe.BuildResult{}, fs.ErrInvalid
			}
			dir, e := instanceDir(*ws, r.Root)
			if e != nil {
				return lithe.BuildResult{}, e
			}
			return configure(c.Cancellation().Context(), dir, r.Environment)
		},
		Dependencies: func(r lithe.BuildRequest, c *lithe.Context) (out lithe.BuildDependencies, err error) {
			_, err = readModel(*ws, r.Root, &out)
			return
		},
		PrepareDebug: func(r lithe.BuildRunRequest, c *lithe.BuildContext) (lithe.BuildDebugPlan, error) {
			return prepare(c.Cancellation().Context(), *ws, r)
		},
		PrepareRun: func(r lithe.BuildRunRequest, c *lithe.BuildContext) (lithe.BuildRunPlan, error) {
			p, e := prepare(c.Cancellation().Context(), *ws, r)
			if e != nil {
				return lithe.BuildRunPlan{}, e
			}
			rel, e := filepath.Rel(filepath.FromSlash(r.Root), filepath.FromSlash(p.Program))
			if e != nil || !filepath.IsLocal(rel) {
				return lithe.BuildRunPlan{}, fs.ErrInvalid
			}
			return lithe.BuildRunPlan{Executable: lithe.BuildExecutable{Kind: "command", Value: "cmake"}, Arguments: append([]string{"-E", "env", "--", rel}, p.Arguments...), WorkingDirectory: p.WorkingDirectory, Environment: p.Environment}, nil
		},
		DiscoverTests: func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildDiscovery, error) {
			dir, e := instanceDir(*ws, r.Root)
			if e != nil {
				return lithe.BuildDiscovery{}, e
			}
			return discover(c.Cancellation().Context(), dir, r.Environment)
		},
		Test: func(r lithe.BuildTestRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			dir, e := instanceDir(*ws, r.Root)
			if e != nil {
				return lithe.BuildResult{}, e
			}
			if r.Suite != "" && r.Suite != "CTest" {
				return lithe.BuildResult{}, fs.ErrInvalid
			}
			args := []string{"--test-dir", "build", "--no-tests=error", "--output-on-failure"}
			if r.Case != "" {
				args = append(args, "-R", "^"+regexp.QuoteMeta(r.Case)+"$")
			}
			return tool(c.Cancellation().Context(), dir, r.Environment, "ctest", args...)
		},
	}
}
