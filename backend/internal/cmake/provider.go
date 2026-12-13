package cmake

import (
	"path/filepath"
	"regexp"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
)

func Provider(ws *string) lithe.BuildProvider {
	return lithe.BuildProvider{
		Execute: func(r lithe.BuildExecuteRequest, c *lithe.BuildContext) (lithe.BuildResult, error) {
			if r.Task != "configure" {
				return lithe.BuildResult{}, msg.Error("task.unknown", "This task is not supported by CMake support.", "CMake 支持不提供这个任务。")
			}
			dir, e := instanceDir(*ws, r.Root)
			if e != nil {
				return lithe.BuildResult{}, e
			}
			return configure(c.Cancellation().Context(), process.Reporter(c), dir, r.Environment)
		},
		Dependencies: func(r lithe.BuildRequest, c *lithe.Context) (out lithe.BuildDependencies, err error) {
			_, err = readModel(*ws, r.Root, &out)
			return out, modelError(err)
		},
		PrepareDebug: func(r lithe.BuildRunRequest, c *lithe.BuildContext) (lithe.BuildDebugPlan, error) {
			return prepare(c.Cancellation().Context(), process.Reporter(c), *ws, r)
		},
		PrepareRun: func(r lithe.BuildRunRequest, c *lithe.BuildContext) (lithe.BuildRunPlan, error) {
			p, e := prepare(c.Cancellation().Context(), process.Reporter(c), *ws, r)
			if e != nil {
				return lithe.BuildRunPlan{}, e
			}
			rel, e := filepath.Rel(filepath.FromSlash(r.Root), filepath.FromSlash(p.Program))
			if e != nil || !filepath.IsLocal(rel) {
				return lithe.BuildRunPlan{}, errMissingArtifact()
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
				return lithe.BuildResult{}, msg.Error("test.unknownSuite", "Only CTest tests can be run. Refresh the test list.", "只能运行 CTest 测试，请刷新测试列表。")
			}
			args := []string{"--test-dir", "build", "--no-tests=error", "--output-on-failure"}
			if r.Case != "" {
				args = append(args, "-R", "^"+regexp.QuoteMeta(r.Case)+"$")
			}
			return process.Stream(c.Cancellation().Context(), process.Reporter(c), dir, r.Environment, "ctest", args...)
		},
	}
}
