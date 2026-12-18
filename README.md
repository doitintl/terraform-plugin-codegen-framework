# Terraform Plugin Framework Code Generator

> _[Terraform Provider Code Generation](https://developer.hashicorp.com/terraform/plugin/code-generation) is currently in tech preview. If you have general questions or feedback about provider code generation, please create a new topic in the [Plugin Development Community Forum](https://discuss.hashicorp.com/c/terraform-providers/tf-plugin-sdk)._

## Overview

Terraform Plugin Framework Code Generator is a CLI tool which converts a [Provider Code Specification](https://developer.hashicorp.com//terraform/plugin/code-generation/specification) into Go code for use in a Terraform [Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework) Provider. Additionally, scaffolding commands with customizable templates are available which generate boilerplate provider code for new data sources and resources to reduce development time.

The generator currently supports outputting:

 * **[Schema](https://developer.hashicorp.com/terraform/plugin/framework/handling-data/schemas)**: With all framework functionality, such as validators and plan modifiers, and no limits on nesting.
 * **[Data Model Types](https://developer.hashicorp.com/terraform/plugin/framework/handling-data/accessing-values#get-the-entire-configuration-plan-or-state)**: With conversion to external Go types, if provided in the specification, such as API SDK types.
 
Over time, it is anticipated that the Provider Code Specification and this generator will be further enhanced to support CRUD logic.

## Documentation

Full usage info and examples live on the HashiCorp developer site: https://developer.hashicorp.com/terraform/plugin/code-generation/framework-generator

## Usage

### Installation

Install the DoiT fork from this checkout with the Go toolchain.

```shell
go install ./cmd/tfplugingen-framework
```

### Generate Command

The generate command reads a [DoiT Provider Code Specification](https://github.com/doitintl/terraform-plugin-codegen-spec) and generates Go code for a Terraform provider. Both IR 0.1 and 0.2 are supported. Keep the spec version in [go.mod](go.mod) in sync with the [DoiT OpenAPI generator](https://github.com/doitintl/terraform-plugin-codegen-openapi).

For example:

```shell
tfplugingen-framework generate all \
    --input specification.json \
    --output internal/provider
```

Refer to the [documentation](https://developer.hashicorp.com/terraform/plugin/code-generation/framework-generator#generate-command) for further details.

### Write-only resource arguments

IR 0.2 supports `write_only: true` on resource attributes. The generator emits
`WriteOnly: true` for each marked attribute, including nested children.
`sensitive` controls redaction independently. The spec parser rejects invalid
combinations and nesting before generation.

[Write-only arguments](https://developer.hashicorp.com/terraform/plugin/framework/resources/write-only-arguments)
require Terraform 1.11 or newer and Terraform Plugin Framework v1.14 or newer.
Read them from `req.Config` in Create and Update. Their values are null in
the plan and state, so changing a secret alone produces no diff.

In the [connection example](internal/cmd/testdata/writeonly/ir.json), the
OpenAPI generator supplies a required `credentials_version` integer alongside
the write-only `credentials` object. Start at 1 and increment the version when
rotating credentials. The framework generator renders the version as an
ordinary attribute. Provider code sends credentials on creation and when
the version changes, keeping the version itself out of API requests.

### Scaffold Command

The scaffold command generates starter code for a data source, provider, or resource to reduce initial development effort. The templates can be customized to match provider code conventions and automatically include API client configuration.

For example:

```shell
tfplugingen-framework scaffold data-source \
    --name example \
    --force \
    --output-dir internal/provider
```

Refer to the [documentation](https://developer.hashicorp.com/terraform/plugin/code-generation/framework-generator#scaffold-command) for further details.

## License

Refer to [Mozilla Public License v2.0](./LICENSE).

## Experimental Status

By using the software in this repository (the "Software"), you acknowledge that: (1) the Software is still in development, may change, and has not been released as a commercial product by HashiCorp and is not currently supported in any way by HashiCorp; (2) the Software is provided on an "as-is" basis, and may include bugs, errors, or other issues; (3) the Software is NOT INTENDED FOR PRODUCTION USE, use of the Software may result in unexpected results, loss of data, or other unexpected results, and HashiCorp disclaims any and all liability resulting from use of the Software; and (4) HashiCorp reserves all rights to make all decisions about the features, functionality and commercial release (or non-release) of the Software, at any time and without any obligation or liability whatsoever.
