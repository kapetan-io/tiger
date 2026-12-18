// Package membership decides whether a package belongs to the module under
// analysis. Holds answers from the import path: a package belongs when its
// path is the module's path or sits below it, which also takes in a nested
// module. Declared answers only from what the package said of itself when it
// was analyzed, so a nested module, whose path sits below this one, does not
// belong. When the driver gives no module path, as analysistest's corpus
// layout does, only the package under analysis belongs.
package membership

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type Member struct {
	Module string
}

func (*Member) AFact() {}

func (m *Member) String() string {
	return "member of " + m.Module
}

type Module struct {
	pass *analysis.Pass
	path string
}

func Of(pass *analysis.Pass) Module {
	path := ""
	if pass.Module != nil {
		path = pass.Module.Path
	}
	return Module{pass: pass, path: path}
}

func (m Module) Holds(pkg *types.Package) bool {
	if pkg == nil {
		return false
	}
	if pkg == m.pass.Pkg {
		return true
	}
	if m.path == "" {
		return false
	}
	return pkg.Path() == m.path || strings.HasPrefix(pkg.Path(), m.path+"/")
}

func (m Module) Declare() {
	if m.path != "" {
		m.pass.ExportPackageFact(&Member{Module: m.path})
	}
}

func (m Module) Declared(pkg *types.Package) bool {
	if pkg == nil {
		return false
	}
	if pkg == m.pass.Pkg {
		return true
	}
	if m.path == "" {
		return false
	}
	member := Member{}
	return m.pass.ImportPackageFact(pkg, &member) && member.Module == m.path
}
