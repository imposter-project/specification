// Command validate-configs validates Imposter configuration files in a
// directory against the canonical schema (embedded into the binary).
//
//	validate-configs -c <directory>
//	validate-configs <directory>
//
// It exits with a non-zero status if any configuration fails validation, so it
// can be used directly in CI.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/imposter-project/specification/validator"
)

func main() {
	dir := flag.String("c", "", "Directory containing config files to validate")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: validate-configs [-c] <directory>")
		flag.PrintDefaults()
	}
	flag.Parse()

	target := *dir
	if target == "" {
		target = flag.Arg(0)
	}
	if target == "" {
		flag.Usage()
		os.Exit(2)
	}

	v, err := validator.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initialising validator: %v\n", err)
		os.Exit(2)
	}

	results, err := v.ValidateDir(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}
	if len(results) == 0 {
		fmt.Fprintln(os.Stderr, "No config files found")
		os.Exit(1)
	}

	valid := 0
	for _, r := range results {
		if r.Valid {
			valid++
			fmt.Printf("✓ %s - Valid (%s)\n", r.Source, r.Format)
			continue
		}
		fmt.Printf("✗ %s - Invalid (closest format: %s):\n", r.Source, r.Format)
		for _, e := range r.Errors {
			fmt.Printf("\t- %s\n", e)
		}
	}

	fmt.Printf("\nSummary: %d/%d documents valid\n", valid, len(results))
	if valid != len(results) {
		os.Exit(1)
	}
}
