package cmake

import (
	"context"
	"os"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
)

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
	return process.Run(ctx, dir, env, "cmake", "-S", ".", "-B", "build", "-DCMAKE_EXPORT_COMPILE_COMMANDS=ON")
}
