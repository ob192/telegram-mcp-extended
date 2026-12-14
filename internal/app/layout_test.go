package app

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/chaindead/telegram-mcp/"

// layer reports the layer of a package path relative to the repository root,
// such as "modules/chats", "kernel", "platform/store" or "cmd".
func layer(pkg string) string {
	pkg = strings.TrimPrefix(pkg, "internal/")
	switch {
	case strings.HasPrefix(pkg, "modules/"):
		return "modules/" + strings.SplitN(strings.TrimPrefix(pkg, "modules/"), "/", 2)[0]
	case pkg == "kernel" || strings.HasPrefix(pkg, "kernel/"):
		return "kernel"
	case strings.HasPrefix(pkg, "platform/"):
		return "platform"
	case strings.HasPrefix(pkg, "cmd/"):
		return "cmd"
	}
	return pkg
}

// allowed says which layers a layer may import. A module may never import
// another module: modules reach each other only through the interfaces in
// internal/contracts, wired by this package (internal/app).
var allowed = map[string]func(to string) bool{
	"contracts": func(string) bool { return false },
	"platform":  func(to string) bool { return to == "platform" },
	"kernel":    func(to string) bool { return to == "kernel" || to == "contracts" || to == "platform" },
	"module": func(to string) bool {
		return to == "kernel" || to == "contracts" || to == "platform"
	},
	"app":     func(to string) bool { return to != "command" && to != "cmd" },
	"command": func(to string) bool { return to == "app" || to == "kernel" || to == "contracts" || to == "platform" },
	"cmd":     func(to string) bool { return to == "command" || to == "kernel" || to == "platform" },
}

// The layers depend on each other only in the allowed directions.
func TestModuleBoundaries(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name != "." && name != ".." && (strings.HasPrefix(name, ".") || name == "data" || name == "docs" || name == "bin") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		from := layer(filepath.ToSlash(rel))
		rule := from
		if strings.HasPrefix(from, "modules/") {
			rule = "module"
		}
		check, ok := allowed[rule]
		if !ok {
			t.Errorf("%s: package in no known layer (%s)", path, from)
			return nil
		}
		af, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, is := range af.Imports {
			imp, _ := strconv.Unquote(is.Path.Value)
			if !strings.HasPrefix(imp, modulePath) {
				continue
			}
			to := layer(strings.TrimPrefix(imp, modulePath))
			if to == from {
				continue
			}
			if strings.HasPrefix(to, "modules/") {
				to = "modules"
				if from == "app" {
					continue
				}
			}
			if !check(to) {
				t.Errorf("%s (%s) must not import %s", path, from, imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
