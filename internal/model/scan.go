package model

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"strconv"
	"strings"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
)

// Scan collects structs annotated with //bracket:model.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{PackageName: pkg.Name}
	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				annotated, err := hasModelDirective(gen, typeSpec)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", pkg.Fset.Position(typeSpec.Pos()), err)
				}
				if !annotated {
					continue
				}
				structType, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					return nil, fmt.Errorf("%s: bracket: model %s must be a struct", pkg.Fset.Position(typeSpec.Pos()), typeSpec.Name.Name)
				}
				typ, err := scanType(pkg.Fset, typeSpec, structType)
				if err != nil {
					return nil, err
				}
				model.Types = append(model.Types, typ)
			}
		}
	}
	return model, nil
}

func hasModelDirective(gen *ast.GenDecl, spec *ast.TypeSpec) (bool, error) {
	for _, group := range []*ast.CommentGroup{gen.Doc, spec.Doc, spec.Comment} {
		if group == nil {
			continue
		}
		for _, comment := range group.List {
			args, ok := annotation.Args(comment.Text, annotation.Model)
			if !ok {
				continue
			}
			if strings.TrimSpace(args) != "" {
				return false, fmt.Errorf("bracket: model directive takes no arguments, got %q", args)
			}
			return true, nil
		}
	}
	return false, nil
}

func scanType(fset *token.FileSet, spec *ast.TypeSpec, structType *ast.StructType) (Type, error) {
	typ := Type{Name: spec.Name.Name, Pos: fset.Position(spec.Pos())}
	seen := make(map[string]bool)
	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 {
			return Type{}, fmt.Errorf("%s: bracket: model %s must use named fields; embed fields explicitly or mark them with db:\"-\"", typ.Pos, typ.Name)
		}
		tag := ""
		if field.Tag != nil {
			unquoted, err := strconv.Unquote(field.Tag.Value)
			if err != nil {
				return Type{}, fmt.Errorf("%s: bracket: model %s has an invalid struct tag", typ.Pos, typ.Name)
			}
			tag = unquoted
		}
		column := columnName(tag)
		if column == "-" {
			continue
		}
		for _, name := range field.Names {
			if !ast.IsExported(name.Name) || name.Name == "_" {
				continue
			}
			fieldColumn := column
			if fieldColumn == "" {
				fieldColumn = name.Name
			}
			if seen[fieldColumn] {
				return Type{}, fmt.Errorf("%s: bracket: model %s has duplicate column %q", typ.Pos, typ.Name, fieldColumn)
			}
			seen[fieldColumn] = true
			typ.Fields = append(typ.Fields, Field{Name: name.Name, Column: fieldColumn})
		}
	}
	if len(typ.Fields) == 0 {
		return Type{}, fmt.Errorf("%s: bracket: model %s has no exported fields", typ.Pos, typ.Name)
	}
	return typ, nil
}

func columnName(tag string) string {
	if tag == "" {
		return ""
	}
	parsed := reflect.StructTag(tag)
	if name := tagName(parsed.Get("db")); name != "" {
		return name
	}
	return tagName(parsed.Get("json"))
}

func tagName(tag string) string {
	if tag == "" {
		return ""
	}
	name, _, _ := strings.Cut(tag, ",")
	return name
}
