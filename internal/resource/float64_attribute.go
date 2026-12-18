// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resource

import (
	"bytes"
	"fmt"

	"github.com/doitintl/terraform-plugin-codegen-spec/resource"

	"github.com/doitintl/terraform-plugin-codegen-framework/internal/convert"
	"github.com/doitintl/terraform-plugin-codegen-framework/internal/model"
	generatorschema "github.com/doitintl/terraform-plugin-codegen-framework/internal/schema"
)

type GeneratorFloat64Attribute struct {
	AssociatedExternalType   *generatorschema.AssocExtType
	ComputedOptionalRequired convert.ComputedOptionalRequired
	CustomType               convert.CustomTypePrimitive
	Default                  convert.DefaultFloat64
	DeprecationMessage       convert.DeprecationMessage
	Description              convert.Description
	PlanModifiers            convert.PlanModifiers
	Sensitive                convert.Sensitive
	WriteOnly                convert.WriteOnly
	Validators               convert.Validators
}

func NewGeneratorFloat64Attribute(name string, a *resource.Float64Attribute) (GeneratorFloat64Attribute, error) {
	if a == nil {
		return GeneratorFloat64Attribute{}, fmt.Errorf("*resource.Float64Attribute is nil")
	}

	c := convert.NewComputedOptionalRequired(a.ComputedOptionalRequired)

	ctp := convert.NewCustomTypePrimitive(a.CustomType, a.AssociatedExternalType, name)

	df := convert.NewDefaultFloat64(a.Default)

	dm := convert.NewDeprecationMessage(a.DeprecationMessage)

	d := convert.NewDescription(a.Description)

	pm := convert.NewPlanModifiers(convert.PlanModifierTypeFloat64, a.PlanModifiers.CustomPlanModifiers())

	s := convert.NewSensitive(a.Sensitive)

	v := convert.NewValidators(convert.ValidatorTypeFloat64, a.Validators.CustomValidators())

	d.AppendValidators(v)

	return GeneratorFloat64Attribute{
		AssociatedExternalType:   generatorschema.NewAssocExtType(a.AssociatedExternalType),
		ComputedOptionalRequired: c,
		CustomType:               ctp,
		Default:                  df,
		DeprecationMessage:       dm,
		Description:              d,
		PlanModifiers:            pm,
		Sensitive:                s,
		WriteOnly:                convert.NewWriteOnly(a.WriteOnly),
		Validators:               v,
	}, nil
}

func (g GeneratorFloat64Attribute) GeneratorSchemaType() generatorschema.Type {
	return generatorschema.GeneratorFloat64Attribute
}

func (g GeneratorFloat64Attribute) Imports() *generatorschema.Imports {
	imports := generatorschema.NewImports()

	imports.Append(g.CustomType.Imports())

	imports.Append(g.Default.Imports())

	imports.Append(g.PlanModifiers.Imports())

	imports.Append(g.Validators.Imports())

	if g.AssociatedExternalType != nil {
		imports.Append(generatorschema.AssociatedExternalTypeImports())
	}

	imports.Append(g.AssociatedExternalType.Imports())

	return imports
}

func (g GeneratorFloat64Attribute) Equal(ga generatorschema.GeneratorAttribute) bool {
	h, ok := ga.(GeneratorFloat64Attribute)

	if !ok {
		return false
	}

	if !g.AssociatedExternalType.Equal(h.AssociatedExternalType) {
		return false
	}

	if !g.ComputedOptionalRequired.Equal(h.ComputedOptionalRequired) {
		return false
	}

	if !g.CustomType.Equal(h.CustomType) {
		return false
	}

	if !g.Default.Equal(h.Default) {
		return false
	}

	if !g.DeprecationMessage.Equal(h.DeprecationMessage) {
		return false
	}

	if !g.Description.Equal(h.Description) {
		return false
	}

	if !g.PlanModifiers.Equal(h.PlanModifiers) {
		return false
	}

	if !g.Sensitive.Equal(h.Sensitive) {
		return false
	}

	if g.WriteOnly != h.WriteOnly {
		return false
	}

	return g.Validators.Equal(h.Validators)
}

func (g GeneratorFloat64Attribute) Schema(name generatorschema.FrameworkIdentifier) (string, error) {
	var b bytes.Buffer

	b.WriteString(fmt.Sprintf("%q: schema.Float64Attribute{\n", name))
	b.Write(g.CustomType.Schema())
	b.Write(g.ComputedOptionalRequired.Schema())
	b.Write(g.Sensitive.Schema())
	b.Write(g.WriteOnly.Schema())
	b.Write(g.Description.Schema())
	b.Write(g.DeprecationMessage.Schema())
	b.Write(g.PlanModifiers.Schema())
	b.Write(g.Validators.Schema())
	b.Write(g.Default.Schema())
	b.WriteString("},")

	return b.String(), nil
}

func (g GeneratorFloat64Attribute) ModelField(name generatorschema.FrameworkIdentifier) (model.Field, error) {
	field := model.Field{
		Name:      name.ToPascalCase(),
		TfsdkName: name.ToString(),
		ValueType: model.Float64ValueType,
		WriteOnly: bool(g.WriteOnly),
	}

	customValueType := g.CustomType.ValueType()

	if customValueType != "" {
		field.ValueType = customValueType
	}

	return field, nil
}

func (g GeneratorFloat64Attribute) CustomTypeAndValue(name string, generated map[string][]byte) ([]byte, error) {
	// Check if this name was already generated with identical content.
	// If so, skip to avoid duplicate declarations. If the name exists but
	// with nil content (sentinel for recursion guard), we proceed.
	if prev, ok := generated[name]; ok && prev != nil {
		return nil, nil
	}

	// Set a nil sentinel to prevent infinite recursion if a nested
	// attribute references the same name.
	generated[name] = nil

	if g.AssociatedExternalType == nil {
		return nil, nil
	}

	var buf bytes.Buffer

	float64Type := generatorschema.NewCustomFloat64Type(name)

	b, err := float64Type.Render()

	if err != nil {
		return nil, err
	}

	buf.Write(b)

	float64Value := generatorschema.NewCustomFloat64Value(name)

	b, err = float64Value.Render()

	if err != nil {
		return nil, err
	}

	buf.Write(b)

	// Store the generated bytes so future calls with the same name
	// and identical content will be skipped.
	result := buf.Bytes()
	generated[name] = result

	return result, nil
}

func (g GeneratorFloat64Attribute) ToFromFunctions(name string) ([]byte, error) {
	if g.AssociatedExternalType == nil {
		return nil, nil
	}

	toFrom := generatorschema.NewToFromFloat64(name, g.AssociatedExternalType)

	b, err := toFrom.Render()

	if err != nil {
		return nil, err
	}

	return b, nil
}

// AttrType returns a string representation of a basetypes.Float64Typable type.
func (g GeneratorFloat64Attribute) AttrType(name generatorschema.FrameworkIdentifier) (string, error) {
	if g.AssociatedExternalType != nil {
		return fmt.Sprintf("%sType{}", name.ToPascalCase()), nil
	}

	return "basetypes.Float64Type{}", nil
}

// AttrValue returns a string representation of a basetypes.Float64Valuable type.
func (g GeneratorFloat64Attribute) AttrValue(name generatorschema.FrameworkIdentifier) string {
	if g.AssociatedExternalType != nil {
		return fmt.Sprintf("%sValue", name.ToPascalCase())
	}

	return "basetypes.Float64Value"
}

func (g GeneratorFloat64Attribute) To() (generatorschema.ToFromConversion, error) {
	if g.AssociatedExternalType != nil {
		return generatorschema.ToFromConversion{
			AssocExtType: g.AssociatedExternalType,
		}, nil
	}

	return generatorschema.ToFromConversion{
		Default: "ValueFloat64Pointer",
	}, nil
}

func (g GeneratorFloat64Attribute) From() (generatorschema.ToFromConversion, error) {
	if g.AssociatedExternalType != nil {
		return generatorschema.ToFromConversion{
			AssocExtType: g.AssociatedExternalType,
		}, nil
	}

	return generatorschema.ToFromConversion{
		Default: "Float64PointerValue",
	}, nil
}
