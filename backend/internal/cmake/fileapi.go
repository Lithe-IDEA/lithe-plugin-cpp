package cmake

import (
	"io/fs"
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
