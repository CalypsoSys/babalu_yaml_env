# babalu_yaml_env

`babalu_yaml_env` turns nested YAML configuration into flattened environment variables such as
`AppSettings__AllowedOrigins__0=https://example.com`.

It is useful for:

- ASP.NET Core apps that bind nested config from environment variables
- Docker Compose stacks that want a human-friendly YAML source of truth
- deployment wrappers that need either dotenv-style output or shell exports

## Features

- Flattens nested mappings with `__`
- Flattens arrays with numeric indexes like `__0`, `__1`, `__2`
- Resolves `${PLACEHOLDER}` values from the current process environment
- Emits either:
  - dotenv lines: `KEY=value`
  - shell exports: `export KEY='value'`
- Fails fast when a required placeholder is missing

## Install

### Build locally

```bash
go build -o ./bin/babalu_yaml_env ./cmd/babalu_yaml_env
```

### Run without installing

```bash
go run ./cmd/babalu_yaml_env --format env ./config.yaml
```

## Usage

```text
babalu_yaml_env --format env|shell [--output path] /path/to/config.yaml
```

Examples:

```bash
babalu_yaml_env --format env ./config.yaml
```

```bash
babalu_yaml_env --format shell ./config.yaml
```

```bash
babalu_yaml_env --format env --output .env.rendered ./config.yaml
```

## Example input

```yaml
ASPNETCORE_ENVIRONMENT: Production
AppSettings:
  AllowedOrigins:
    - https://shared.example.com
    - https://www.example.com
  RequireGatewaySecret: true
  GatewaySecret: ${GATEWAY_SECRET}
  RateLimit:
    Enabled: true
    PermitLimit: 120
```

If `GATEWAY_SECRET` is exported in the current shell:

```bash
export GATEWAY_SECRET=replace-me
```

then:

```bash
babalu_yaml_env --format env ./config.yaml
```

produces:

```dotenv
ASPNETCORE_ENVIRONMENT=Production
AppSettings__AllowedOrigins__0=https://shared.example.com
AppSettings__AllowedOrigins__1=https://www.example.com
AppSettings__GatewaySecret=replace-me
AppSettings__RateLimit__Enabled=true
AppSettings__RateLimit__PermitLimit=120
AppSettings__RequireGatewaySecret=true
```

and:

```bash
babalu_yaml_env --format shell ./config.yaml
```

produces:

```bash
export ASPNETCORE_ENVIRONMENT='Production'
export AppSettings__AllowedOrigins__0='https://shared.example.com'
export AppSettings__AllowedOrigins__1='https://www.example.com'
export AppSettings__GatewaySecret='replace-me'
export AppSettings__RateLimit__Enabled='true'
export AppSettings__RateLimit__PermitLimit='120'
export AppSettings__RequireGatewaySecret='true'
```

## Example deployment wrapper

```bash
#!/usr/bin/env bash
set -euo pipefail

RENDERED_ENV_FILE="$(mktemp)"
trap 'rm -f "$RENDERED_ENV_FILE"' EXIT

babalu_yaml_env --format env ./config.yaml --output "$RENDERED_ENV_FILE"
docker compose --env-file "$RENDERED_ENV_FILE" up -d
```

## Behavior notes

- the YAML root must be a mapping
- arrays are rendered as indexed keys
- null scalars render as empty strings
- multiline values are rejected for dotenv output
- placeholders like `${NAME}` must exist in the current process environment

## Development

Run tests:

```bash
go test ./...
```

## License

MIT
