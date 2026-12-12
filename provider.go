package main

import (
	"encoding/json"
	"errors"
	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxModelFile = 8 << 20

func readDocument(root *os.Root, name string, dst any) error {
	f, err := root.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxModelFile {
		return fs.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(f, maxModelFile+1))
	if err != nil {
		return err
	}
	if len(data) > maxModelFile {
		return fs.ErrInvalid
	}
	return json.Unmarshal(data, dst)
}
func registerBuild(b *lithe.Backend) {
	var workspace string
	var zh bool
	b.OnInitialize(func(i *lithe.Initialize) error {
		workspace, _ = i.RootPath()
		locale, _ := i.Locale()
		zh = strings.HasPrefix(locale, "zh")
		return nil
	})
	p := features(&workspace)
	p.Model = func(r lithe.BuildRequest, c *lithe.Context) (lithe.BuildModel, error) {
		if err := c.CheckCancelled(); err != nil {
			return lithe.BuildModel{}, err
		}
		m, err := projectModel(workspace, r.Root)
		if err != nil {
			message := "Check project files and refresh the build model."
			if zh {
				message = "请检查项目文件并刷新构建模型。"
			}
			return lithe.BuildModel{}, lithe.NewPluginError("model.invalidProject", message)
		}
		return m, c.CheckCancelled()
	}
	if err := b.Build(p); err != nil {
		os.Exit(1)
	}
}
func projectModel(workspace, instance string) (lithe.BuildModel, error) {
	return readModel(workspace, instance, nil)
}
func readModel(workspace, instance string, deps *lithe.BuildDependencies) (lithe.BuildModel, error) {
	var m lithe.BuildModel
	if !filepath.IsAbs(workspace) || !fs.ValidPath(instance) || strings.Contains(instance, "\\") {
		return m, fs.ErrInvalid
	}
	ws, err := os.OpenRoot(workspace)
	if err != nil {
		return m, err
	}
	defer ws.Close()
	root, err := ws.OpenRoot(filepath.FromSlash(instance))
	if err != nil {
		return m, err
	}
	defer root.Close()
	name := filepath.Base(filepath.Join(workspace, instance))
	var names []string
	m.Projects = []lithe.BuildProject{{Name: name, Path: "."}}
	reply, err := root.OpenRoot("build/.cmake/api/v1/reply")
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	defer reply.Close()
	d, err := reply.Open(".")
	if err != nil {
		return m, err
	}
	defer d.Close()
	latest := ""
	for {
		batch, e := d.ReadDir(128)
		for _, entry := range batch {
			base := entry.Name()
			if strings.HasPrefix(base, "index-") && strings.HasSuffix(base, ".json") && base > latest {
				latest = base
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return m, e
		}
	}
	if latest == "" {
		return m, nil
	}
	var index struct {
		Objects []struct {
			Kind, JSONFile string
			Version        struct{ Major int }
		}
	}
	if err = readDocument(reply, latest, &index); err != nil {
		return m, err
	}
	for _, obj := range index.Objects {
		if obj.Kind != "codemodel" || obj.Version.Major != 2 {
			continue
		}
		var model struct {
			Configurations []struct {
				Projects []struct{ Name string }
				Targets  []cmakeRef
				Name     string
			}
		}
		if err = readDocument(reply, obj.JSONFile, &model); err != nil {
			return m, err
		}
		if len(model.Configurations) == 0 {
			return m, fs.ErrInvalid
		}
		cfg := model.Configurations[0]
		if len(cfg.Projects) > 0 {
			name = cfg.Projects[0].Name
		}
		if len(cfg.Targets) > 8192 {
			return m, fs.ErrInvalid
		}
		ids := map[string]string{}
		if deps != nil {
			for _, t := range cfg.Targets {
				ids[t.ID] = t.Name
			}
		}
		for _, target := range cfg.Targets {
			if target.JSONFile != "" {
				var info cmakeInfo
				if e := readDocument(reply, target.JSONFile, &info); e != nil {
					return m, e
				}
				if info.Name != target.Name {
					return m, fs.ErrInvalid
				}
				if deps != nil {
					node := lithe.BuildDependency{Name: info.Name, Scope: info.Type}
					for _, dep := range info.Dependencies {
						if child := ids[dep.ID]; child != "" {
							node.Children = append(node.Children, lithe.BuildDependency{Name: child})
						}
					}
					deps.Dependencies = append(deps.Dependencies, node)
				}
				if info.Type == "EXECUTABLE" && len(info.Artifacts) > 0 && validArtifact(info.Artifacts[0].Path) {
					m.Targets = append(m.Targets, lithe.BuildTarget{Name: target.Name, Path: ".", Tags: []string{"application"}, Properties: map[string]any{"artifact": info.Artifacts[0].Path, "configuration": cfg.Name}})
				}
			}
			names = append(names, target.Name)
		}
		break
	}
	m.Projects = []lithe.BuildProject{{Name: name, Path: "."}}
	sort.Strings(names)
	for i, key := range names {
		if key == "" || strings.HasPrefix(key, "-") || strings.ContainsAny(key, "\r\n\x00") || i > 0 && names[i-1] == key {
			continue
		}
		m.Tasks = append(m.Tasks, lithe.BuildTask{Name: key, Template: "target", Path: "."})
	}
	return m, nil
}
