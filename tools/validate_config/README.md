# Imposter Config Validator (Python)

A tool to validate Imposter configuration files against the canonical JSON
schema in this repository.

> The schema files live in the top-level [`schema/`](../../schema) directory and
> are the source of truth consumed by the Imposter engines. This validator is a
> reference implementation; a Go-based validator is also available (see
> [`cmd/validate-configs`](../../cmd/validate-configs)).

## Setup

1. Create and activate the virtual environment:
```bash
python3 -m venv venv
source venv/bin/activate  # On Unix/macOS
# or
.\venv\Scripts\activate  # On Windows
```

2. Install dependencies:
```bash
pip install -r requirements.txt
```

## Usage

Run the validator by providing a directory containing config files to validate:

```bash
./validate_configs.py <directory>
```

For example:
```bash
# Validate configs in a checkout of the imposter-project/examples repo
./validate_configs.py /path/to/examples

# Restrict validation to a single format
./validate_configs.py /path/to/examples --schema-type current
./validate_configs.py /path/to/examples --schema-type legacy
```

The script finds all files ending in `-config.yaml` or `-config.yml` in the
specified directory (recursively) and validates them against the schema. By
default (`--schema-type both`) a config is considered valid if it conforms to
either the current or the legacy format. The process exits with a non-zero
status if any file fails validation, so it can be used directly in CI.

## Schema

The schema is defined in the top-level [`schema/`](../../schema) directory and
supports:
- REST and SOAP configurations
- HBase configurations
- OpenAPI configurations
- Various matching conditions (EqualTo, NotEqualTo, etc.)
- String and numeric values
- Response templates
- Stores and XML namespaces

The schema uses JSON Schema inheritance to represent the type hierarchy:
- `matchCondition` - base type for all matchers (can be string/number or object)
- `bodyMatchCondition` - extends `matchCondition` with JSON/XML path support
- `requestBody` - extends `bodyMatchCondition` with allOf/anyOf support
- `requestMatcher` - base type for resources and interceptors

## Example Output

```
Validating 69 config files against both schema...
✓ /path/to/config1.yaml - Valid
✓ /path/to/config2.yaml - Valid
...

Summary: 69/69 files valid
```

If a file is invalid, the output will show the error and its location in the file:
```
✗ /path/to/config.yaml - Invalid:
  Error: 'value' is not of type 'string'
  Path: resources -> 0 -> requestBody -> value
```
