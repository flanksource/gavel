package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Gavel's and Captain's tables can live in any schema, which the connection's
// search_path finds. SQL that names public works only in a default install.
// internal/database checks the migration files the same way.
var hardCodedSchema = regexp.MustCompile(`(?i)\bpublic"?\."?[a-z_]` +
	`|\b(table_schema|schemaname|nspname|constraint_schema|routine_schema)(::\w+)?\s*(=|IN\s*\()\s*'public'` +
	`|\bsearch_path\b[^;]*\bpublic\b`)

var _ = Describe("SQL in Go code", func() {
	It("names no schema, so Gavel works in whichever one it is installed in", func() {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		Expect(err).NotTo(HaveOccurred())
		var offenders []string
		files := 0
		Expect(filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if path != root && skippedDir(entry.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files++
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
					value, err := strconv.Unquote(literal.Value)
					Expect(err).NotTo(HaveOccurred(), position(root, fset, literal.Pos()))
					if match := hardCodedSchema.FindString(value); match != "" {
						offenders = append(offenders, position(root, fset, literal.Pos())+": "+match)
					}
				}
				return true
			})
			return nil
		})).To(Succeed())
		Expect(files).To(BeNumerically(">", 100))
		Expect(offenders).To(BeEmpty())
	})
})

var _ = DescribeTable("recognising a hard-coded schema",
	func(value string, want bool) { Expect(hardCodedSchema.MatchString(value)).To(Equal(want)) },
	Entry("a qualified table", "SELECT 1 FROM public.todo_issues", true),
	Entry("a quoted qualifier", `UPDATE "public"."todo_issues" SET title = ''`, true),
	Entry("a regclass string", "SELECT to_regclass('public.users')", true),
	Entry("a catalog lookup", "WHERE table_schema = 'public' AND table_name = ?", true),
	Entry("a search path", "SET search_path = pg_catalog, public", true),
	Entry("an unqualified table", "SELECT 1 FROM todo_issues", false),
	Entry("an issue's visibility", "WHERE issue.visibility = 'public' OR issue.created_by_user_id = ?", false),
)
