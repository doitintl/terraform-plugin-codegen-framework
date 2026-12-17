// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package convert

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
)

const validatorModulePrefix = "github.com/hashicorp/terraform-plugin-framework-validators/"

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

		// Resolve local identifiers for validator packages, honoring any import aliases.
		identToPkg := resolveValidatorPackages(custom.Imports)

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

			// Check package identifier
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}

			pkgName, ok := identToPkg[id.Name]
			if !ok {
				return true
			}

			// Do not document map key constraints as "Possible values".
			if pkgName == "mapvalidator" && sel.Sel.Name == "KeysAre" {
				return false
			}

			if sel.Sel.Name != "OneOf" {
				return true
			}

			values := extractOneOfValues(pkgName, call.Args)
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

func resolveValidatorPackages(imports []code.Import) map[string]string {
	identToPkg := map[string]string{
		"mapvalidator":     "mapvalidator",
		"stringvalidator":  "stringvalidator",
		"int64validator":   "int64validator",
		"float64validator": "float64validator",
	}

	for _, imp := range imports {
		pkg, ok := strings.CutPrefix(imp.Path, validatorModulePrefix)
		if !ok {
			continue
		}
		if _, known := identToPkg[pkg]; !known {
			continue
		}
		if imp.Alias != nil && *imp.Alias != "" {
			delete(identToPkg, pkg)
			if *imp.Alias != "_" && *imp.Alias != "." {
				identToPkg[*imp.Alias] = pkg
			}
		}
	}

	return identToPkg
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

	raw := prefix + lit.Value

	switch lit.Kind {
	case token.INT:
		val, err := strconv.ParseInt(raw, 0, 64)
		if err == nil {
			return strconv.FormatInt(val, 10), true
		}
		if allowFloat && errors.Is(err, strconv.ErrRange) {
			if bi, ok := new(big.Int).SetString(raw, 0); ok {
				return bi.String(), true
			}
		}
	case token.FLOAT:
		if !allowFloat {
			return "", false
		}
		val, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
			return "", false
		}
		if val == 0 {
			val = 0
		}
		if math.Abs(val) >= 1e15 || (val != 0 && math.Abs(val) < 1e-6) {
			return strconv.FormatFloat(val, 'g', -1, 64), true
		}
		return strconv.FormatFloat(val, 'f', -1, 64), true
	}

	return "", false
}
