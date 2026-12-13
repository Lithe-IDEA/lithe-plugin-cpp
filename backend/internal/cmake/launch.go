package cmake

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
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
	return "", "", errUnknownTarget()
}

func prepare(ctx context.Context, stream func(string), ws string, r lithe.BuildRunRequest) (lithe.BuildDebugPlan, error) {
	var plan lithe.BuildDebugPlan
	if r.Target == nil {
		return plan, msg.Error("run.targetRequired", "Choose an executable target to run.", "请选择要运行的可执行目标。")
	}
	dir, err := instanceDir(ws, r.Root)
	if err != nil {
		return plan, err
	}
	name := r.Target.Name
	artifact, config, err := selectArtifact(ws, r.Root, name)
	if err != nil {
		return plan, err
	}
	args := []string{"--build", "build", "--target", name}
	if config != "" {
		args = append(args, "--config", config)
	}
	res, err := process.Stream(ctx, stream, dir, r.Environment, "cmake", args...)
	if err != nil {
		return plan, err
	}
	if res.ExitCode != 0 {
		return plan, msg.Error("cmake.buildFailed", "CMake could not build the target. See the build output for the compiler errors.", "CMake 构建目标失败，编译错误见构建输出。")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return plan, errMissingArtifact()
	}
	defer root.Close()
	file := path.Join("build", artifact)
	if !regular(root, file) {
		// The first build of a target can change where CMake reports it.
		if artifact, _, err = selectArtifact(ws, r.Root, name); err != nil {
			return plan, err
		}
		if file = path.Join("build", artifact); !regular(root, file) {
			return plan, errMissingArtifact()
		}
	}
	return lithe.BuildDebugPlan{Program: path.Join(r.Root, file), Arguments: append([]string{}, r.UserArguments...), WorkingDirectory: r.Root, Environment: map[string]string{}}, nil
}

func regular(root *os.Root, file string) bool {
	info, err := root.Stat(filepath.FromSlash(file))
	return err == nil && info.Mode().IsRegular()
}

func errMissingArtifact() error {
	return msg.Error("run.artifactMissing", "The build finished but the program file is missing. Configure CMake again.", "构建已完成，但找不到程序文件，请重新配置 CMake。")
}
