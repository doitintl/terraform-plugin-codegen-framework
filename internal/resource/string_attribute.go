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

type GeneratorStringAttribute struct {
	AssociatedExternalType   *generatorschema.AssocExtType
	ComputedOptionalRequired convert.ComputedOptionalRequired
	CustomType               convert.CustomTypePrimitive
	Default                  convert.DefaultString
	DeprecationMessage       convert.DeprecationMessage
	Description              convert.Description
	PlanModifiers            convert.PlanModifiers
	Sensitive                convert.Sensitive
	WriteOnly                convert.WriteOnly
	Validators               convert.Validators
}

func NewGeneratorStringAttribute(name string, a *resource.StringAttribute) (GeneratorStringAttribute, error) {
	if a == nil {
		return GeneratorStringAttribute{}, fmt.Errorf("*resource.StringAttribute is nil")
	}

	c := convert.NewComputedOptionalRequired(a.ComputedOptionalRequired)

	ctp := convert.NewCustomTypePrimitive(a.CustomType, a.AssociatedExternalType, name)

	ds := convert.NewDefaultString(a.Default)

	dm := convert.NewDeprecationMessage(a.DeprecationMessage)

	d := convert.NewDescription(a.Description)

	pm := convert.NewPlanModifiers(convert.PlanModifierTypeString, a.PlanModifiers.CustomPlanModifiers())

	s := convert.NewSensitive(a.Sensitive)

	v := convert.NewValidators(convert.ValidatorTypeString, a.Validators.CustomValidators())

	d.AppendValidators(v)

	return GeneratorStringAttribute{
		AssociatedExternalType:   generatorschema.NewAssocExtType(a.AssociatedExternalType),
		ComputedOptionalRequired: c,
		CustomType:               ctp,
		Default:                  ds,
		DeprecationMessage:       dm,
		Description:              d,
		PlanModifiers:            pm,
		Sensitive:                s,
		WriteOnly:                convert.NewWriteOnly(a.WriteOnly),
		Validators:               v,
	}, nil
}

func (g GeneratorStringAttribute) GeneratorSchemaType() generatorschema.Type {
	return generatorschema.GeneratorStringAttribute
}

func (g GeneratorStringAttribute) Imports() *generatorschema.Imports {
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

func (g GeneratorStringAttribute) Equal(ga generatorschema.GeneratorAttribute) bool {
	h, ok := ga.(GeneratorStringAttribute)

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

func (g GeneratorStringAttribute) Schema(name generatorschema.FrameworkIdentifier) (string, error) {
	var b bytes.Buffer

	b.WriteString(fmt.Sprintf("%q: schema.StringAttribute{\n", name))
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

func (g GeneratorStringAttribute) ModelField(name generatorschema.FrameworkIdentifier) (model.Field, error) {
	field := model.Field{
		Name:      name.ToPascalCase(),
		TfsdkName: name.ToString(),
		ValueType: model.StringValueType,
		WriteOnly: bool(g.WriteOnly),
	}

	customValueType := g.CustomType.ValueType()

	if customValueType != "" {
		field.ValueType = customValueType
	}

	return field, nil
}

func (g GeneratorStringAttribute) CustomTypeAndValue(name string, generated map[string][]byte) ([]byte, error) {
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

	stringType := generatorschema.NewCustomStringType(name)

	b, err := stringType.Render()

	if err != nil {
		return nil, err
	}

	buf.Write(b)

	stringValue := generatorschema.NewCustomStringValue(name)

	b, err = stringValue.Render()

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

func (g GeneratorStringAttribute) ToFromFunctions(name string) ([]byte, error) {
	if g.AssociatedExternalType == nil {
		return nil, nil
	}

	toFrom := generatorschema.NewToFromString(name, g.AssociatedExternalType)

	b, err := toFrom.Render()

	if err != nil {
		return nil, err
	}

	return b, nil
}

// AttrType returns a string representation of a basetypes.StringTypable type.
func (g GeneratorStringAttribute) AttrType(name generatorschema.FrameworkIdentifier) (string, error) {
	if ct := g.CustomType.TypeString(); ct != "" {
		return ct, nil
	}

	if g.AssociatedExternalType != nil {
		return fmt.Sprintf("%sType{}", name.ToPascalCase()), nil
	}

	return "basetypes.StringType{}", nil
}

// AttrValue returns a string representation of a basetypes.StringValuable type.
func (g GeneratorStringAttribute) AttrValue(name generatorschema.FrameworkIdentifier) string {
	if cv := g.CustomType.ValueType(); cv != "" {
		return cv
	}

	if g.AssociatedExternalType != nil {
		return fmt.Sprintf("%sValue", name.ToPascalCase())
	}

	return "basetypes.StringValue"
}

func (g GeneratorStringAttribute) To() (generatorschema.ToFromConversion, error) {
	if g.AssociatedExternalType != nil {
		return generatorschema.ToFromConversion{
			AssocExtType: g.AssociatedExternalType,
		}, nil
	}

	return generatorschema.ToFromConversion{
		Default: "ValueStringPointer",
	}, nil
}

func (g GeneratorStringAttribute) From() (generatorschema.ToFromConversion, error) {
	if g.AssociatedExternalType != nil {
		return generatorschema.ToFromConversion{
			AssocExtType: g.AssociatedExternalType,
		}, nil
	}

	return generatorschema.ToFromConversion{
		Default: "StringPointerValue",
	}, nil
}
