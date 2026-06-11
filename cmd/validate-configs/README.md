# Imposter Config Validator (Go)

A tool to validate Imposter configuration files against the canonical JSON
schema in this repository. The schema is embedded into the binary, so it is
self-contained and needs no schema files on disk.

> Originally ported from the Python reference validator by
> [@andylockran](https://github.com/andylockran).

## Build

```bash
go build -o validate-configs ./cmd/validate-configs
```

## Usage

Provide a directory to scan recursively for `*-config.yaml` / `*-config.yml`
files:

```bash
./validate-configs -c <directory>
# or, equivalently
./validate-configs <directory>
# or, without building
go run ./cmd/validate-configs -c <directory>
```

Each config is validated against the current **or** legacy format; a config is
valid if it conforms to either. The command exits non-zero if any config fails
validation, so it can be used directly in CI.

## Use as a library

The validation logic lives in the importable
[`validator`](../../validator) package so it can be embedded in other tools
(such as the Imposter CLI's `validate` subcommand):

```go
import "github.com/imposter-project/specification/validator"

v, err := validator.New()
if err != nil {
    // ...
}
results, err := v.ValidateDir("path/to/configs")
```

`Validate{Value,File,Dir}` are available for validating an in-memory document,
a single file (including multi-document YAML), or a whole directory tree.
