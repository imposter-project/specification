# Imposter Config Validator (Go)

A tool to validate Imposter configuration files against a JSON schema.

## Setup

Run
```bash
go build -o validate_configs
```

## Usage

Run the validator by providing a directory containing config files to validate:

```bash
./validate_configs -c <directory>
OR
go run validate_configs.go -c <directory>
```
