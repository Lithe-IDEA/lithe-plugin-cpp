package main

import (
	"fmt"
	"os"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/provider"
)

// version is set from plugin.json by build.sh.
var version = "dev"

// The backend is the CMake build provider. clangd and codelldb are started by
// the host from the manifest's systemCommand launches.
func main() {
	backend := lithe.NewBackend("cpp-support").Version(version)
	msg.Register(backend)
	if err := provider.Register(backend); err != nil {
		fmt.Fprintf(os.Stderr, "register backend: %v\n", err)
		os.Exit(1)
	}
	os.Exit(backend.Listen())
}
