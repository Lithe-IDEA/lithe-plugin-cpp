package cmake

import (
	"errors"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
	workspacefs "github.com/Lithe-IDEA/lithe-plugin-cpp/internal/workspace"
)

// instanceDir resolves a project root, reporting an unusable one by code
// without its path.
func instanceDir(ws, root string) (string, error) {
	dir, err := workspacefs.InstanceDir(ws, root)
	if err != nil {
		return "", errInvalidRoot()
	}
	return dir, nil
}

func errInvalidRoot() error {
	return msg.Error("project.invalidRoot", "The project folder cannot be opened. Refresh the project list.", "无法打开项目目录，请刷新项目列表。")
}

// modelError keeps coded errors and reports any other model failure as an
// unreadable CMake reply, without the paths the underlying error holds.
func modelError(err error) error {
	var coded *lithe.PluginError
	if err == nil || errors.As(err, &coded) || errors.Is(err, lithe.ErrCancelled) {
		return err
	}
	return msg.Error("model.unreadable", "CMake's project information could not be read. Configure CMake again.", "无法读取 CMake 的项目信息，请重新配置 CMake。")
}

func errUnknownTarget() error {
	return msg.Error("run.unknownTarget", "The target is not in the build model. Configure CMake and refresh the project.", "构建模型中没有这个目标，请先配置 CMake 并刷新项目。")
}
