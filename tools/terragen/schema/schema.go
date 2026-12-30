package schema

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/descope/terraform-provider-descope/tools/terragen/utils"
)

type Schema struct {
	Files    []*File
	Warnings []string
	Imports  []Import
	Missing  int
}

// An import of a model package in the generated models.go file, aliased when its base name collides with another import.
type Import struct {
	Alias string
	Path  string
}

func ParseSources(root string) *Schema {
	utils.Debug(0, "Scheme")
	utils.Debug(0, "======")
	s := &Schema{}
	s.parseDir(root, nil)
	utils.Debug(0, "")
	return s
}

func (s *Schema) parseDir(root string, dirs []string) {
	path := filepath.Join(root, filepath.Join(dirs...))
	info, err := os.ReadDir(path)
	if err != nil {
		log.Fatalf("failed to read files from path %s: %s", path, err.Error())
	}

	slices.SortFunc(info, compareDirEntry)
	for _, entry := range info {
		name := entry.Name()
		fullpath := filepath.Join(path, name)
		if entry.IsDir() && !shouldIgnoreDir(fullpath) {
			utils.Debug(len(dirs), "+ %s:", name)
			s.parseDir(root, append(dirs, name))
		} else if !shouldIgnoreFile(fullpath) {
			s.addFile(root, dirs, name)
		}
	}
}

func (s *Schema) addFile(root string, dirs []string, filename string) {
	path := filepath.Join(root, filepath.Join(dirs...), filename)
	source, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to read source file at path %s: %s", path, err.Error())
	}

	if shouldIgnoreSource(source) {
		return
	}

	fileset := token.NewFileSet()

	f, err := parser.ParseFile(fileset, "", source, parser.AllErrors)
	if err != nil {
		log.Fatalf("failed to parse source file at path %s: %s", path, err.Error())
	}

	// the package used to access the model struct
	pkg := "models"
	if len(dirs) > 0 {
		pkg = dirs[len(dirs)-1]
	}

	// the file will be created lazily on demand if we find any suitable models
	var file *File

	for _, decl := range f.Decls {
		// expect a generic var declaration at the root of the source file
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}

		// we only expect one spec, i.e., no composite `var ( ... )` declarations
		if len(decl.Specs) != 1 {
			continue
		}

		// filter expect a value spec type
		varSpec, ok := decl.Specs[0].(*ast.ValueSpec)
		if !ok {
			log.Fatalf("unexpected spec declaration in %s: wanted *ast.ValueSpec, found %T", path, decl.Specs[0])
		}

		// we expect exactly one name, i.e., no `var a, b = x, y` declarations
		if len(varSpec.Names) != 1 {
			continue
		}

		// we expect the name to have an "...Attributes" suffix
		varName := varSpec.Names[0].Name
		if !strings.HasSuffix(varName, "Attributes") {
			continue
		}

		// we expect exactly one value, i.e., no `var FooAttributes mytype` declarations
		if len(varSpec.Values) != 1 {
			continue
		}

		// we expect the value expression to be a composite literal
		value, ok := varSpec.Values[0].(*ast.CompositeLit)
		if !ok {
			log.Fatalf("unexpected declaration value for %s in %s: wanted *ast.CompositeLit, found %T", varName, path, varSpec.Values[0])
		}

		// the name of the model is simply the prefix of the schema variable
		modelName := strings.TrimSuffix(varName, "Attributes")

		// the model will be created lazily on demand if we find any suitable fields
		var model *Model

		// we only include models that have at least one non-identifier field
		for _, v := range value.Elts {
			pair, ok := v.(*ast.KeyValueExpr)
			if !ok {
				log.Fatalf("unexpected element in %s in %s: wanted *ast.KeyValueExpr, found %T", varName, path, v)
			}

			key, ok := pair.Key.(*ast.BasicLit)
			if !ok {
				log.Fatalf("unexpected key in %s in %s: wanted *ast.BasicLit, found %T", varName, path, pair.Key)
			}

			if key.Kind != token.STRING {
				log.Fatalf("unexpected non-string key in %s in %s", varName, path)
			}

			fieldName := strings.Trim(key.Value, `"`)

			var field *Field
			var variant string
			if lit, ok := pair.Value.(*ast.CompositeLit); ok {
				field = literalField(fieldName, lit, source, fileset)
				if field == nil {
					log.Fatalf("unexpected literal value for field %s in %s in %s: only plain string, bool and number attributes are supported", fieldName, varName, path)
				}
			} else {
				value, ok := pair.Value.(*ast.CallExpr)
				if !ok {
					log.Fatalf("unexpected value for field %s in %s in %s: wanted *ast.CallExpr, found %T", fieldName, varName, path, pair.Value)
				}

				lead := value.Fun
				if i, ok := lead.(*ast.IndexExpr); ok {
					lead = i.X
				}

				f, ok := lead.(*ast.SelectorExpr)
				if !ok {
					log.Fatalf("unexpected function in value for field %s in %s in %s: wanted *ast.SelectorExpr, found %T", fieldName, varName, path, value.Fun)
				}

				field = &Field{
					Name:        fieldName,
					Declaration: string(source[fileset.Position(value.Pos()).Offset:fileset.Position(value.End()).Offset]),
				}

				field.Type, field.Element, ok = fieldTypeFromSelector(f)
				if !ok {
					log.Fatalf("unexpected package type in value for field %s in %s in %s: %v", fieldName, varName, path, f.X)
				}

				if s := f.Sel; s == nil {
					log.Fatalf("unexpected nil selector in value for field %s in %s in %s: %v", fieldName, varName, path, f.X)
				} else {
					variant = s.Name
				}

				if trimmed := strings.TrimPrefix(variant, "Secret"); field.Type == FieldTypeString && trimmed != variant {
					field.Type = FieldTypeSecret
					variant = trimmed
				}

				if trimmed := strings.TrimSuffix(variant, "Required"); trimmed != variant {
					field.Required = true
					variant = trimmed
				}

				if field.Type == FieldTypeObject || field.Type == FieldTypeMap || field.Type == FieldTypeList || field.Type == FieldTypeSet {
					if field.Element == "" {
						if len(value.Args) < 1 {
							log.Fatalf("unexpected empty arguments in %s field %s in %s in %s", field.Type, fieldName, varName, path)
						}
						for _, arg := range value.Args {
							switch a := arg.(type) {
							case *ast.Ident:
								field.Element = fmt.Sprintf("%s.%s", pkg, a.Name)
							case *ast.SelectorExpr:
								ident, _ := a.X.(*ast.Ident)
								field.Element = fmt.Sprintf("%s.%s", ident.Name, a.Sel.Name)
							default:
								log.Fatalf("unexpected element type in %s field %s in %s in %s: %T", field.Type, fieldName, varName, path, a)
							}
							if strings.HasSuffix(field.Element, "Attributes") {
								field.Element = strings.TrimSuffix(field.Element, "Attributes")
								if len(dirs) > 0 && !strings.Contains(field.Element, ".") {
									field.Element = dirs[len(dirs)-1] + "." + field.Element
								}
								break
							}
						}
					}
					if field.Element == "" {
						log.Fatalf("failed to find element type in %s field %s in %s in %s", field.Type, fieldName, varName, path)
					}
				}

				if variant == "Default" && (field.Type == FieldTypeBool || field.Type == FieldTypeFloat || field.Type == FieldTypeInt || field.Type == FieldTypeString) {
					if len(value.Args) < 1 {
						log.Fatalf("unexpected missing default in %s field %s in %s in %s", field.Type, fieldName, varName, path)
					}
					switch a := value.Args[0].(type) {
					case *ast.BasicLit:
						if a.Value != `""` && a.Value != "0" {
							field.Default = a.Value
						}
					case *ast.Ident:
						if a.Name != "false" {
							field.Default = a.Name
						}
					case *ast.SelectorExpr:
						// constant defaults from another package (e.g. `helpers.DescopeConnector`) aren't evaluated, so no default is documented
					default:
						log.Fatalf("unexpected default type in %s field %s in %s in %s: %T", field.Type, fieldName, varName, path, a)
					}
					variant = ""
				}
			}

			// ignore identifier fields as they're not entered by the user
			if strings.HasPrefix(variant, "Identifier") {
				continue
			}

			// create the file and it to the schema if needed, now that we know for sure we found at least one model
			if file == nil {
				utils.Debug(len(dirs), "- %s", filename)
				file = &File{
					Name: strings.TrimSuffix(filename, ".go"),
					Dirs: dirs,
				}
				s.Files = append(s.Files, file)
			}

			// create the model if needed, now that we know for sure we found at least one field
			if model == nil {
				utils.Debug(len(dirs)+1, "- %s", modelName)
				model = &Model{
					Name:    modelName,
					Package: pkg,
				}
				file.Models = append(file.Models, model)
			}

			// keep the models and fields in the same order as they are in the original source file
			model.Fields = append(model.Fields, field)

			utils.Debug(len(dirs)+2, "- %s", fieldName)
			if field.Required {
				utils.Debug(len(dirs)+3, "- Type:   \t%s (required)", field.Type)
			} else {
				utils.Debug(len(dirs)+3, "- Type:   \t%s (optional)", field.Type)
			}
			if field.Element != "" {
				utils.Debug(len(dirs)+3, "- Element:\t%s", field.Element)
			}
			if field.Default != "" {
				utils.Debug(len(dirs)+3, "- Default:\t%s", field.Default)
			}
			utils.Debug(len(dirs)+3, "- Declare:\t%s", field.Declaration)
		}
	}
}

// determines the docs variable name for each model: unique names use the plain `docs<Model>` form, while a name appearing in more than
// one package is qualified with its directory path to avoid collisions in docs.go (settings + project/settings -> docsSettingsSettings)
func (s *Schema) ComputeDocsVars() {
	counts := map[string]int{}
	for _, f := range s.Files {
		for _, m := range f.Models {
			counts[m.Name] += 1
		}
	}
	for _, f := range s.Files {
		for _, m := range f.Models {
			if counts[m.Name] == 1 {
				m.DocsVar = "docs" + m.Name
				continue
			}
			qualifier := ""
			for _, d := range f.Dirs {
				qualifier += utils.CapitalCase(d)
			}
			m.DocsVar = "docs" + qualifier + m.Name
		}
	}
}

// resolves the package identifier each model is accessed with in the generated models.go file: imports whose base name collides with
// another (e.g. settings and project/settings) get an alias derived from their full path
func (s *Schema) ResolveModelImports() {
	paths := s.ModelPackages()

	counts := map[string]int{}
	for _, p := range paths {
		counts[path.Base(p)] += 1
	}

	idents := map[string]string{}
	s.Imports = []Import{}
	for _, p := range paths {
		ident := path.Base(p)
		alias := ""
		if joined := strings.ReplaceAll(p, "/", ""); counts[ident] > 1 && joined != ident {
			ident = joined
			alias = joined
		}
		idents[p] = ident
		s.Imports = append(s.Imports, Import{Alias: alias, Path: p})
	}

	for _, f := range s.Files {
		if len(f.Dirs) == 0 || len(f.Models) == 0 {
			continue
		}
		if ident := idents[strings.Join(f.Dirs, "/")]; ident != "" {
			for _, m := range f.Models {
				m.Package = ident
			}
		}
	}
}

// returns the sorted list of packages with at least one model, used for the import statements of the generated models.go file
func (s *Schema) ModelPackages() []string {
	seen := map[string]bool{}
	packages := []string{}
	for _, f := range s.Files {
		if len(f.Dirs) == 0 || len(f.Models) == 0 {
			continue
		}
		pkg := strings.Join(f.Dirs, "/")
		if !seen[pkg] {
			seen[pkg] = true
			packages = append(packages, pkg)
		}
	}
	slices.Sort(packages)
	return packages
}

func (s *Schema) ValidateIfNeeded() {
	utils.Debug(0, "Validation")
	utils.Debug(0, "==========")

	s.Missing = 0
	for _, f := range s.Files {
		for _, m := range f.Models {
			for _, field := range m.Fields {
				if field.Description == "" {
					if !utils.Flags.SkipValidate {
						fmt.Printf("[warning] missing documentation in %s.md: %s.%s\n", f.Name, m.Name, field.Name)
					}
					s.Missing += 1
				}
			}
		}
	}

	label := "warning"
	if !utils.Flags.SkipValidate {
		label = "error"
	}

	if len(s.Warnings) > 0 {
		for _, w := range s.Warnings {
			fmt.Printf("[%s] %s\n", label, w)
		}
	}

	if len(s.Warnings) > 0 || s.Missing > 0 {
		fmt.Printf("[%s] schema missing documentation for %d fields\n", label, s.Missing)
	}
}

func (s *Schema) AbortIfNeeded() {
	if len(s.Warnings) > 0 || s.Missing > 0 {
		if !utils.Flags.SkipValidate {
			os.Exit(1)
		}
	}
}

func shouldIgnoreDir(path string) bool {
	return strings.HasSuffix(path, "/tests") || filepath.Base(path) == "testdata"
}

func shouldIgnoreFile(path string) bool {
	return !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasPrefix(filepath.Base(path), ".")
}

// skips sources excluded from compilation by an ignore build constraint, e.g. the retired builtin connector block models
func shouldIgnoreSource(source []byte) bool {
	return bytes.HasPrefix(source, []byte("//go:build ignore\n"))
}

// converts package path in selector to a field type
func fieldTypeFromSelector(selector *ast.SelectorExpr) (FieldType, string, bool) {
	if pkg, ok := selector.X.(*ast.Ident); ok {
		typ := FieldType(strings.TrimSuffix(pkg.Name, "attr"))
		if typ == FieldTypeBool || typ == FieldTypeDuration || typ == FieldTypeFloat || typ == FieldTypeInt || typ == FieldTypeList || typ == FieldTypeSet || typ == FieldTypeMap || typ == FieldTypeString {
			return typ, "", true
		}
		if typ == "json" {
			return FieldTypeString, "", true // a JSON document is held in a string attribute
		}
		if typ == "strlist" {
			return FieldTypeList, "string", true
		}
		if typ == "strset" {
			return FieldTypeSet, "string", true
		}
		if typ == "strmap" {
			return FieldTypeMap, "string", true
		}
		if typ == "obj" {
			return FieldTypeObject, "", true
		}
	}
	return "", "", false
}

var literalFieldTypes = map[string]FieldType{
	"BoolAttribute":    FieldTypeBool,
	"Float64Attribute": FieldTypeFloat,
	"Int64Attribute":   FieldTypeInt,
	"StringAttribute":  FieldTypeString,
}

func literalField(name string, lit *ast.CompositeLit, source []byte, fileset *token.FileSet) *Field {
	sel, ok := lit.Type.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	fieldType, ok := literalFieldTypes[sel.Sel.Name]
	if !ok {
		return nil
	}
	field := &Field{
		Name:        name,
		Type:        fieldType,
		Declaration: string(source[fileset.Position(lit.Pos()).Offset:fileset.Position(lit.End()).Offset]),
	}
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Required" {
				if v, ok := kv.Value.(*ast.Ident); ok && v.Name == "true" {
					field.Required = true
				}
			}
		}
	}
	return field
}

// sorts directory entries by files first, directories later, then in lexical order
func compareDirEntry(a, b fs.DirEntry) int {
	if a.IsDir() == b.IsDir() {
		return strings.Compare(a.Name(), b.Name())
	}
	if a.IsDir() {
		return 1
	}
	return -1
}
