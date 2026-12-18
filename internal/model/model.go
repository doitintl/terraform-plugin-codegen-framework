// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package model

import (
	"fmt"
	"strings"
)

const (
	BoolValueType    = "types.Bool"
	Float64ValueType = "types.Float64"
	Int64ValueType   = "types.Int64"
	ListValueType    = "types.List"
	MapValueType     = "types.Map"
	NumberValueType  = "types.Number"
	ObjectValueType  = "types.Object"
	SetValueType     = "types.Set"
	StringValueType  = "types.String"
)

type Field struct {
	Name      string
	TfsdkName string
	ValueType string
	WriteOnly bool
}

func (f Field) String() string {
	field := fmt.Sprintf("%s %s `tfsdk:%q`", f.Name, f.ValueType, f.TfsdkName)
	if f.WriteOnly {
		return fmt.Sprintf("// %s is write-only. Read it from req.Config because it is null in plan and state.\n%s", f.Name, field)
	}

	return field
}

type Model struct {
	Name   string
	Fields []Field
}

func (m Model) String() string {
	var fieldsStr strings.Builder

	for _, field := range m.Fields {
		fieldsStr.WriteString(field.String() + "\n")
	}

	fieldsStrTrim := strings.TrimSuffix(fieldsStr.String(), "\n")

	return fmt.Sprintf("type %sModel struct {\n%s\n}", m.Name, fieldsStrTrim)
}
