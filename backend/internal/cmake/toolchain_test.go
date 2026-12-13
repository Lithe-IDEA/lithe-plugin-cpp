package cmake

import (
	"slices"
	"strings"
	"testing"
)

func TestInitialTools(t *testing.T) {
	const mingw = "ninja x86_64-w64-mingw32-clang x86_64-w64-mingw32-clang++ aarch64-w64-mingw32-clang aarch64-w64-mingw32-clang++"
	for _, tc := range []struct {
		name, windowsArch, env, tools string
		want                          []string
	}{
		{"missing", "", "", "", nil},
		{"system", "", "", "gmake ninja clang clang++ zig", nil},
		{"system archiver", "", "", "zig ninja ar", []string{"-G", "Ninja", "-DCMAKE_C_COMPILER=zig;cc", "-DCMAKE_CXX_COMPILER=zig;c++"}},
		{"missing C++", "", "", "cc make zig", []string{
			"-DCMAKE_CXX_COMPILER=zig;c++",
			"-DCMAKE_CXX_ARCHIVE_CREATE=zig ar qc <TARGET> <LINK_FLAGS> <OBJECTS>",
			"-DCMAKE_CXX_ARCHIVE_APPEND=zig ar q <TARGET> <LINK_FLAGS> <OBJECTS>",
			"-DCMAKE_CXX_ARCHIVE_FINISH=zig ranlib <TARGET>",
		}},
		{"toolchain", "", "CMAKE_TOOLCHAIN_FILE", "zig ninja", nil},
		{"explicit CC", "", "CC", "zig make", nil},
		{"explicit CXX", "amd64", "CXX", mingw, nil},
		{"explicit generator", "arm64", "CMAKE_GENERATOR", mingw, nil},
		{"MSVC", "amd64", "", mingw + " cl", nil},
		{"generic clang", "amd64", "", "ninja clang clang++", nil},
		{"incomplete", "arm64", "", "ninja aarch64-w64-mingw32-clang", nil},
		{"x64", "amd64", "", mingw, []string{"-G", "Ninja", "-DCMAKE_C_COMPILER=x86_64-w64-mingw32-clang", "-DCMAKE_CXX_COMPILER=x86_64-w64-mingw32-clang++"}},
		{"arm64", "arm64", "", mingw, []string{"-G", "Ninja", "-DCMAKE_C_COMPILER=aarch64-w64-mingw32-clang", "-DCMAKE_CXX_COMPILER=aarch64-w64-mingw32-clang++"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := initialTools(tc.windowsArch != "", tc.windowsArch,
				func(key string) bool { return key == tc.env },
				func(command string) bool { return slices.Contains(strings.Fields(tc.tools), command) })
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
