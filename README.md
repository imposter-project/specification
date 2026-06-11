# Imposter specification

This repository is the home of the **Imposter configuration format specification**.

It owns the canonical JSON Schema for Imposter configuration files and the tools
used to validate configurations against it. The schema is intended to be
consumed as a reference/dependency by the Imposter engine implementations (e.g.
[imposter-go](https://github.com/imposter-project/imposter-go) and
[imposter-jvm-engine](https://github.com/imposter-project/imposter-jvm-engine))
and by the [Imposter CLI](https://github.com/imposter-project/imposter-cli).

## Layout

| Path | Description |
| ---- | ----------- |
| [`schema/`](schema) | Canonical JSON Schema for the Imposter config format (current + legacy formats, shared definitions). |
| [`tools/validate_config/`](tools/validate_config) | Python reference validator. |
| [`cmd/validate-configs/`](cmd/validate-configs) | Go validator CLI (embeds the schema; importable as a library). |

## Schema

The schema is split into three files in [`schema/`](schema):

- `current-format-schema.json` — the current configuration format.
- `legacy-format-schema.json` — the legacy configuration format (retained for
  backward compatibility).
- `shared-definitions.json` — definitions shared between the two formats.

## Validation

Configurations can be validated against the schema using either the Python
validator (see [`tools/validate_config/`](tools/validate_config)) or the Go
validator (see [`cmd/validate-configs/`](cmd/validate-configs)).

The [`imposter-project/examples`](https://github.com/imposter-project/examples)
configurations are validated against this schema on every push via the
[`validate-configs`](.github/workflows/validate-configs.yml) GitHub Actions
workflow.
