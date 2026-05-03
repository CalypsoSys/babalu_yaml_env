package main

import (
	"os"
	"strings"
	"testing"
)

func TestRenderEnvFileFlattensNestedSettings(t *testing.T) {
	lines, err := renderEnvFile([]byte(`
APP_IMAGE: inctrak-api:latest
AppSettings:
  AllowedOrigins:
    - https://shared.inctrak.com
    - https://www.inctrak.com
  RateLimit:
    Enabled: true
    PermitLimit: 120
`))
	if err != nil {
		t.Fatalf("renderEnvFile returned error: %v", err)
	}

	rendered := strings.Join(lines, "\n")
	assertContains(t, rendered, "APP_IMAGE=inctrak-api:latest")
	assertContains(t, rendered, "AppSettings__AllowedOrigins__0=https://shared.inctrak.com")
	assertContains(t, rendered, "AppSettings__AllowedOrigins__1=https://www.inctrak.com")
	assertContains(t, rendered, "AppSettings__RateLimit__Enabled=true")
	assertContains(t, rendered, "AppSettings__RateLimit__PermitLimit=120")
}

func TestRenderEnvFileRequiresEnvironmentVariable(t *testing.T) {
	t.Setenv("POSTGRES_PASSWORD", "")
	if err := os.Unsetenv("POSTGRES_PASSWORD"); err != nil {
		t.Fatalf("Unsetenv failed: %v", err)
	}

	_, err := renderEnvFile([]byte(`
POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
`))
	if err == nil {
		t.Fatal("renderEnvFile succeeded with a missing required environment variable")
	}

	assertContains(t, err.Error(), "required environment variable is not set: POSTGRES_PASSWORD")
}

func TestRenderShellExportsResolvesEmbeddedPlaceholders(t *testing.T) {
	t.Setenv("GATEWAY_SECRET", "gateway-secret")
	t.Setenv("DB_PASSWORD", "super-secret")

	lines, err := renderShellExports([]byte(`
AppSettings:
  GatewaySecret: ${GATEWAY_SECRET}
  ControlPlaneConnection: Host=postgres;Password=${DB_PASSWORD}
`))
	if err != nil {
		t.Fatalf("renderShellExports returned error: %v", err)
	}

	rendered := strings.Join(lines, "\n")
	assertContains(t, rendered, "export AppSettings__GatewaySecret='gateway-secret'")
	assertContains(t, rendered, "export AppSettings__ControlPlaneConnection='Host=postgres;Password=super-secret'")
}

func TestFlattenConfigRendersNullAsEmptyString(t *testing.T) {
	lines, err := renderEnvFile([]byte(`
AppSettings:
  SupabaseJwtSecret:
`))
	if err != nil {
		t.Fatalf("renderEnvFile returned error: %v", err)
	}

	rendered := strings.Join(lines, "\n")
	assertContains(t, rendered, "AppSettings__SupabaseJwtSecret=")
}

func assertContains(t *testing.T, actual string, expected string) {
	t.Helper()
	if !strings.Contains(actual, expected) {
		t.Fatalf("expected %q to contain %q", actual, expected)
	}
}
