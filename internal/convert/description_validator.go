// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package convert

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

// AppendValidators parses OneOf validators (stringvalidator.OneOf,
// int64validator.OneOf, float64validator.OneOf) from the provided Validators
// object — including those nested inside collection element validators such as
// ValueStringsAre, ValueInt64sAre, and ValueFloat64sAre — and appends the
// possible values to the Description.
//
// It uses go/parser to safely extract values from the schema definition, handling
// escaped quotes, commas, signed numeric literals, and other Go syntax correctly.
func (d *Description) AppendValidators(v Validators) {
	for _, custom := range v.custom {
		if custom == nil || custom.SchemaDefinition == "" {
			continue
		}

		// Parse the expression
		expr, err := parser.ParseExpr(custom.SchemaDefinition)
		if err != nil {
			// If we can't parse it, we can't extract values safely.
			// Just skip description augmentation.
			continue
		}

		// Inspect the AST to find OneOf calls
		ast.Inspect(expr, func(n ast.Node) bool {
			// We look for function calls
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			// Check if function is <validatorpkg>.OneOf
			// This could be a SelectorExpr (pkg.Func)
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}

			// Check package name
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}

			// Do not document map key constraints as "Possible values".
			if id.Name == "mapvalidator" && sel.Sel.Name == "KeysAre" {
				return false
			}

			if sel.Sel.Name != "OneOf" {
				return true
			}

			values := extractOneOfValues(id.Name, call.Args)
			if len(values) == 0 {
				return true
			}

			suffix := fmt.Sprintf("Possible values: %s", strings.Join(values, ", "))

			current := ""
			if d.description != nil {
				current = *d.description
			}

			// Avoid appending if already present
			if strings.Contains(current, suffix) {
				return true
			}

			if current != "" {
				current += "\n"
			}
			current += suffix
			d.description = &current

			return true
		})
	}
}

func extractOneOfValues(pkgName string, args []ast.Expr) []string {
	var values []string

	switch pkgName {
	case "stringvalidator":
		for _, arg := range args {
			lit, ok := arg.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}

			val, err := strconv.Unquote(lit.Value)
			if err != nil {
				continue
			}

			values = append(values, fmt.Sprintf("`%s`", val))
		}
	case "int64validator":
		for _, arg := range args {
			if val, ok := extractNumericLiteral(arg, false); ok {
				values = append(values, fmt.Sprintf("`%s`", val))
			}
		}
	case "float64validator":
		for _, arg := range args {
			if val, ok := extractNumericLiteral(arg, true); ok {
				values = append(values, fmt.Sprintf("`%s`", val))
			}
		}
	}

	return values
}

func extractNumericLiteral(arg ast.Expr, allowFloat bool) (string, bool) {
	prefix := ""
	if unary, ok := arg.(*ast.UnaryExpr); ok && (unary.Op == token.SUB || unary.Op == token.ADD) {
		if unary.Op == token.SUB {
			prefix = "-"
		}
		arg = unary.X
	}

	lit, ok := arg.(*ast.BasicLit)
	if !ok {
		return "", false
	}

	switch lit.Kind {
	case token.INT:
		return prefix + lit.Value, true
	case token.FLOAT:
		if allowFloat {
			return prefix + lit.Value, true
		}
	}

	return "", false
}
