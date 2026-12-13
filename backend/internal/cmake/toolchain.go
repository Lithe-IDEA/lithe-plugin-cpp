package cmake

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Only probe the provider PATH when CMake will inherit the same search path.
func providerTools(env map[string]string) []string {
	windows := runtime.GOOS == "windows"
	for key := range env {
		if key == "PATH" || windows && strings.EqualFold(key, "PATH") {
			return nil
		}
	}
	configured := func(key string) bool {
		for k, v := range env {
			if k == key || windows && strings.EqualFold(k, key) {
				return v != ""
			}
		}
		return os.Getenv(key) != ""
	}
	return initialTools(windows, runtime.GOARCH, configured, func(command string) bool {
		_, err := exec.LookPath(command)
		return err == nil
	})
}

func initialTools(windows bool, arch string, configured, available func(string) bool) []string {
	if configured("CMAKE_TOOLCHAIN_FILE") || configured("CMAKE_GENERATOR") {
		return nil
	}
	compilerSet := configured("CC") || configured("CXX")
	if windows {
		// Generic clang may target MSVC. Select only the native MinGW pair.
		prefix := "x86_64-w64-mingw32-"
		if arch == "arm64" {
			prefix = "aarch64-w64-mingw32-"
		}
		if compilerSet || available("cl") || !available("ninja") || !available(prefix+"clang") || !available(prefix+"clang++") {
			return nil
		}
		return []string{"-G", "Ninja", "-DCMAKE_C_COMPILER=" + prefix + "clang", "-DCMAKE_CXX_COMPILER=" + prefix + "clang++"}
	}
	var args []string
	if !available("make") && !available("gmake") && available("ninja") {
		args = append(args, "-G", "Ninja")
	}
	if !compilerSet && available("zig") {
		useZig := func(language, driver string) {
			prefix := "-DCMAKE_" + language
			args = append(args, prefix+"_COMPILER=zig;"+driver)
			// CMAKE_AR accepts a path only. Use CMake's archive rules for
			// Zig's subcommands when no standalone archiver is present.
			if !available("ar") && !available("llvm-ar") {
				args = append(args,
					prefix+"_ARCHIVE_CREATE=zig ar qc <TARGET> <LINK_FLAGS> <OBJECTS>",
					prefix+"_ARCHIVE_APPEND=zig ar q <TARGET> <LINK_FLAGS> <OBJECTS>",
					prefix+"_ARCHIVE_FINISH=zig ranlib <TARGET>")
			}
		}
		if !available("cc") && !available("gcc") && !available("clang") {
			useZig("C", "cc")
		}
		if !available("c++") && !available("g++") && !available("clang++") {
			useZig("CXX", "c++")
		}
	}
	return args
}
