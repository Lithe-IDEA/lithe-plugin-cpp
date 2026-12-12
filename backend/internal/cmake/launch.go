package cmake

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
	workspacefs "github.com/Lithe-IDEA/lithe-plugin-cpp/internal/workspace"
)

func selectArtifact(ws, root, name string) (string, string, error) {
	m, err := Model(ws, root)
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
	dir, err := workspacefs.InstanceDir(ws, r.Root)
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
	res, err := process.Run(ctx, dir, r.Environment, "cmake", args...)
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
