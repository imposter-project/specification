// Package schema provides the canonical Imposter configuration JSON Schemas.
//
// The schema files are embedded into the binary so that consumers (the
// validator, the Imposter CLI) can validate configurations without needing the
// schema files present on disk.
package schema

import _ "embed"

// Current is the JSON Schema for the current Imposter configuration format.
//
//go:embed current-format-schema.json
var Current []byte

// Legacy is the JSON Schema for the legacy Imposter configuration format.
//
//go:embed legacy-format-schema.json
var Legacy []byte

// Shared holds the definitions referenced by both the current and legacy
// schemas (via `shared-definitions.json#/...` references).
//
//go:embed shared-definitions.json
var Shared []byte
