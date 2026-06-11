// Package validator validates Imposter configuration files against the
// canonical JSON Schema embedded in the sibling schema package.
//
// It is designed to be embedded into other tools: the standalone
// cmd/validate-configs binary in this repository, and the Imposter CLI's
// `validate` subcommand. Construct a Validator once and reuse it; it is safe
// for concurrent use after construction.
package validator

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/imposter-project/specification/schema"
	"github.com/xeipuuv/gojsonschema"
	"gopkg.in/yaml.v3"
)

// schemaBase is a synthetic base URI under which the schemas are registered.
// gojsonschema requires references to resolve to canonical (absolute) URIs, so
// each schema is given an `$id` under this base; the relative
// `shared-definitions.json` references then resolve against it.
const schemaBase = "https://imposter.sh/schema/"

// Format identifies a configuration format variant.
type Format string

const (
	// FormatCurrent is the current Imposter configuration format.
	FormatCurrent Format = "current"
	// FormatLegacy is the legacy Imposter configuration format.
	FormatLegacy Format = "legacy"
)

// Validator validates configuration documents against one or more schema
// formats. A document is considered valid if it conforms to any of the
// configured formats.
type Validator struct {
	schemas map[Format]*gojsonschema.Schema
	order   []Format
}

// New returns a Validator that accepts configurations conforming to either the
// current or the legacy format. This mirrors the engines, which support both.
func New() (*Validator, error) {
	return newValidator(FormatCurrent, FormatLegacy)
}

// NewForFormat returns a Validator that accepts only the given format.
func NewForFormat(format Format) (*Validator, error) {
	return newValidator(format)
}

func newValidator(formats ...Format) (*Validator, error) {
	v := &Validator{schemas: make(map[Format]*gojsonschema.Schema, len(formats))}
	for _, f := range formats {
		compiled, err := compile(f)
		if err != nil {
			return nil, err
		}
		v.schemas[f] = compiled
		v.order = append(v.order, f)
	}
	return v, nil
}

func compile(format Format) (*gojsonschema.Schema, error) {
	var root []byte
	switch format {
	case FormatCurrent:
		root = schema.Current
	case FormatLegacy:
		root = schema.Legacy
	default:
		return nil, fmt.Errorf("unknown schema format %q", format)
	}

	rootWithID, err := withID(root, schemaBase+string(format)+"-format-schema.json")
	if err != nil {
		return nil, fmt.Errorf("preparing %s schema: %w", format, err)
	}
	sharedWithID, err := withID(schema.Shared, schemaBase+"shared-definitions.json")
	if err != nil {
		return nil, fmt.Errorf("preparing shared definitions: %w", err)
	}

	loader := gojsonschema.NewSchemaLoader()
	// Register the shared definitions under the canonical URL that the
	// `shared-definitions.json#/...` references resolve to.
	if err := loader.AddSchema(schemaBase+"shared-definitions.json", gojsonschema.NewBytesLoader(sharedWithID)); err != nil {
		return nil, fmt.Errorf("loading shared definitions: %w", err)
	}
	compiled, err := loader.Compile(gojsonschema.NewBytesLoader(rootWithID))
	if err != nil {
		return nil, fmt.Errorf("compiling %s schema: %w", format, err)
	}
	return compiled, nil
}

// withID injects an `$id` into a JSON schema document so its relative
// references resolve to canonical URIs.
func withID(raw []byte, id string) ([]byte, error) {
	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	doc["$id"] = id
	return json.Marshal(doc)
}

// Result is the outcome of validating a single configuration document.
type Result struct {
	// Source is the file the document came from. For multi-document files it
	// is suffixed with the document index, e.g. "config.yaml#2".
	Source string
	// Valid reports whether the document conformed to an accepted format.
	Valid bool
	// Format is the format the document conformed to (when valid), or the
	// closest-matching format (when invalid).
	Format Format
	// Errors holds human-readable validation errors when Valid is false.
	Errors []string
}

// ValidateValue validates a single decoded configuration document (as produced
// by unmarshalling YAML or JSON into an interface{}). It returns a valid Result
// if the document conforms to any configured format; otherwise it returns the
// errors from the closest-matching format.
func (v *Validator) ValidateValue(doc interface{}) Result {
	var best Result
	haveBest := false
	for _, f := range v.order {
		result, err := v.schemas[f].Validate(gojsonschema.NewGoLoader(doc))
		if err != nil {
			return Result{Format: f, Errors: []string{err.Error()}}
		}
		if result.Valid() {
			return Result{Valid: true, Format: f}
		}
		if !haveBest || len(result.Errors()) < len(best.Errors) {
			msgs := make([]string, 0, len(result.Errors()))
			for _, e := range result.Errors() {
				msgs = append(msgs, e.String())
			}
			best = Result{Format: f, Errors: msgs}
			haveBest = true
		}
	}
	return best
}

// ValidateFile reads a YAML or JSON configuration file (which may contain
// multiple YAML documents) and validates every document in it.
func (v *Validator) ValidateFile(path string) ([]Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var docs []interface{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc interface{}
		if err := dec.Decode(&doc); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		docs = append(docs, doc)
	}

	// Count non-empty documents to decide whether to annotate indices.
	nonEmpty := 0
	for _, d := range docs {
		if d != nil {
			nonEmpty++
		}
	}

	var results []Result
	for i, doc := range docs {
		if doc == nil { // skip empty documents
			continue
		}
		r := v.ValidateValue(doc)
		r.Source = path
		if nonEmpty > 1 {
			r.Source = fmt.Sprintf("%s#%d", path, i+1)
		}
		results = append(results, r)
	}
	return results, nil
}

// IsConfigFile reports whether name is an Imposter configuration file
// (matching the engines' discovery of *-config.yaml / *-config.yml files).
func IsConfigFile(name string) bool {
	return strings.HasSuffix(name, "-config.yaml") || strings.HasSuffix(name, "-config.yml")
}

// ValidateDir walks dir recursively and validates every Imposter configuration
// file found within it.
func (v *Validator) ValidateDir(dir string) ([]Result, error) {
	var results []Result
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !IsConfigFile(d.Name()) {
			return nil
		}
		fileResults, err := v.ValidateFile(path)
		if err != nil {
			return err
		}
		results = append(results, fileResults...)
		return nil
	})
	return results, err
}
