#!/usr/bin/env python3

import json
import sys
import argparse
from pathlib import Path
import yaml
from jsonschema import Draft7Validator, RefResolver
from urllib.parse import urlparse

def schema_directory():
    """Return the directory holding the canonical JSON schema files.

    The schemas live in the repository's top-level ``schema/`` directory so
    they can be consumed as a dependency by the Imposter engines. This script
    lives at ``tools/validate_config/`` relative to the repository root.
    """
    return (Path(__file__).parent.parent.parent / 'schema').resolve()

def load_schema(schema_path=None, schema_type='current'):
    """Load a JSON schema from file."""
    schema_dir = schema_directory()

    if schema_path:
        schema_file = Path(schema_path).resolve()
    else:
        if schema_type == 'legacy':
            schema_file = schema_dir / 'legacy-format-schema.json'
        else:
            schema_file = schema_dir / 'current-format-schema.json'

        if not schema_file.exists():
            print(f"Error: Schema file not found at {schema_file}")
            sys.exit(1)

    try:
        with open(schema_file, 'r') as f:
            return json.load(f)
    except Exception as e:
        print(f"Error loading schema file: {e}")
        sys.exit(1)

def make_validator(schema):
    """Create a Draft7Validator that resolves the shared-definitions.json $refs."""
    schema_dir = schema_directory()
    shared_schema = json.loads((schema_dir / 'shared-definitions.json').read_text())
    store = {'shared-definitions.json': shared_schema}

    def custom_uri_handler(uri):
        parsed = urlparse(uri)
        if parsed.scheme == '':  # Relative path
            return store.get(parsed.path.lstrip('/'))
        return None

    resolver = RefResolver.from_schema(schema, store=store, handlers={'': custom_uri_handler})
    return Draft7Validator(schema, resolver=resolver)

def load_validators(schema_path=None, schema_type='both'):
    """Return an ordered dict of {format-name: validator} to check configs against.

    A config is considered valid if it conforms to *any* of these formats. By
    default both the current and legacy formats are accepted, since Imposter
    supports both.
    """
    if schema_path:
        return {'custom': make_validator(load_schema(schema_path))}
    if schema_type == 'current':
        return {'current': make_validator(load_schema(schema_type='current'))}
    if schema_type == 'legacy':
        return {'legacy': make_validator(load_schema(schema_type='legacy'))}
    return {
        'current': make_validator(load_schema(schema_type='current')),
        'legacy': make_validator(load_schema(schema_type='legacy')),
    }

def validate_document(config, validators):
    """Validate a single parsed document against the candidate formats.

    Returns (True, None) if it conforms to any format, otherwise
    (False, (format_name, errors)) for the closest-matching format.
    """
    best = None
    for name, validator in validators.items():
        errors = sorted(validator.iter_errors(config), key=lambda e: list(e.path))
        if not errors:
            return True, None
        if best is None or len(errors) < len(best[1]):
            best = (name, errors)
    return False, best

def validate_config_file(file_path, validators):
    """Validate a single config file (possibly multi-document) against the schema."""
    try:
        with open(file_path, 'r') as f:
            documents = list(yaml.safe_load_all(f))
    except Exception as e:
        print(f"✗ {file_path} - Error reading/parsing file:")
        print(f"  {str(e)}")
        return False

    all_valid = True
    for i, config in enumerate(documents):
        if config is None:  # Skip empty documents
            continue
        valid, failure = validate_document(config, validators)
        if not valid:
            name, errors = failure
            label = f" - Document {i+1}" if len([d for d in documents if d is not None]) > 1 else ""
            print(f"✗ {file_path}{label} - Invalid (closest format: {name}):")
            for e in errors:
                path = ' -> '.join(str(p) for p in e.path) or '<root>'
                print(f"  Error: {e.message}")
                print(f"  Path: {path}")
            all_valid = False

    if all_valid:
        doc_count = len([d for d in documents if d is not None])
        suffix = f" ({doc_count} documents)" if doc_count > 1 else ""
        print(f"✓ {file_path} - Valid{suffix}")
    return all_valid

def find_config_files(root_dir):
    """Find all config files in the given directory."""
    config_files = []
    for ext in ['-config.yaml', '-config.yml']:
        config_files.extend(Path(root_dir).rglob(f'*{ext}'))
    return config_files

def main():
    parser = argparse.ArgumentParser(description='Validate Imposter configuration files against the JSON schema.')
    parser.add_argument('directory', help='Directory containing config files to validate')
    parser.add_argument('--schema', help='Path to a custom schema file (optional)')
    parser.add_argument('--schema-type', choices=['current', 'legacy', 'both'], default='both',
                        help="Format(s) to validate against. 'both' (default) accepts a config "
                             "that conforms to either the current or legacy format.")
    args = parser.parse_args()

    validators = load_validators(args.schema, args.schema_type)

    search_dir = Path(args.directory).resolve()
    if not search_dir.exists():
        print(f"Error: Directory not found: {search_dir}")
        sys.exit(1)

    config_files = find_config_files(search_dir)
    if not config_files:
        print("No config files found")
        sys.exit(1)

    print(f"\nValidating {len(config_files)} config files against {args.schema_type} schema...")
    valid_count = sum(validate_config_file(f, validators) for f in sorted(config_files))
    print(f"\nSummary: {valid_count}/{len(config_files)} files valid")

    if valid_count != len(config_files):
        sys.exit(1)

if __name__ == '__main__':
    main()
