package domain_test

import (
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// domain/ に差分がなければ業務ルールは変わっていない、という前提でレビューを
// 振り分けるため、依存の向きを規約ではなくテストで固定する。
func TestDomainImportsOnlyStandardLibrary(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		checked++

		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}

			// モジュール名が "app" でドットを含まないため、パスの形では
			// 標準ライブラリと見分けられない。GOROOT にあるかで判定する。
			pkg, _ := build.Import(path, ".", build.FindOnly)
			if pkg == nil || !pkg.Goroot {
				t.Errorf("%s imports %q; domain/ may import only the standard library", name, path)
			}
		}
	}

	if checked == 0 {
		t.Fatal("no domain source files were checked")
	}
}
