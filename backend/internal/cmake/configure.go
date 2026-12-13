package cmake

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
)

func configure(ctx context.Context, stream func(string), dir string, env map[string]string) (lithe.BuildResult, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return lithe.BuildResult{}, errBuildDir()
	}
	defer root.Close()
	const query = "build/.cmake/api/v1/query/client-lithe"
	if err = root.MkdirAll(query, 0755); err != nil {
		return lithe.BuildResult{}, errBuildDir()
	}
	file, err := root.OpenFile(query+"/codemodel-v2", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err == nil {
		if err = file.Close(); err != nil {
			return lithe.BuildResult{}, errBuildDir()
		}
	} else if !os.IsExist(err) {
		return lithe.BuildResult{}, errBuildDir()
	}
	args := []string{"-S", ".", "-B", "build", "-DCMAKE_EXPORT_COMPILE_COMMANDS=ON"}
	// Debug symbols are needed to run and debug from Lithe; an existing cache
	// keeps the build type the user chose.
	if _, err = root.Stat(filepath.Join("build", "CMakeCache.txt")); errors.Is(err, fs.ErrNotExist) {
		args = append(args, "-DCMAKE_BUILD_TYPE=Debug")
		args = append(args, providerTools(env)...)
	}
	return process.Stream(ctx, stream, dir, env, "cmake", args...)
}

func errBuildDir() error {
	return msg.Error("cmake.buildDirUnavailable", "The build folder cannot be written. Check its permissions.", "无法写入 build 目录，请检查权限。")
}
