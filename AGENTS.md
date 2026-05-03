# Repository Guidelines

## Project Structure & Module Organization
The CLI entrypoint lives in `cmd/babalu_yaml_env/`. Keep parsing, flattening, placeholder resolution, and rendering logic close to the CLI until there is a clear reason to split packages. Repo metadata files such as `README.md`, `LICENSE`, `.gitleaks.toml`, and `.pre-commit-config.yaml` should remain minimal and public-friendly.

## Build, Test, and Development Commands
Use `go build -o ./bin/babalu_yaml_env ./cmd/babalu_yaml_env` to build the binary directly. Use `go test ./...` for automated verification. Use `make build`, `make test`, `make fmt`, and `make clean` if you want the short-path workflow.

## Coding Style & Naming Conventions
Use standard Go formatting with `gofmt`. Favor small focused functions, explicit error messages, and behavior that is deterministic and easy to test. Keep command-line UX straightforward and avoid repo-specific naming in code, docs, or error text.

## Testing Guidelines
Add or update unit tests for every functional change. Prefer table-driven tests when expanding renderer behavior. Cover both happy-path rendering and failure cases such as missing placeholders or malformed YAML.

## Security & Configuration Tips
Do not commit secrets, real environment values, or machine-specific credentials. Keep examples obviously fake. Preserve fail-fast behavior for unresolved `${PLACEHOLDER}` values.

## Agent-Specific Instructions
Ask qualifying questions before making code changes when the intended behavior is ambiguous. Avoid unrelated refactors. Do not commit or push without explicit user approval.
