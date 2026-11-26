package main

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestResourcePath(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	absolute, err := filepath.Abs("/secrets.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, uri, want string
	}{
		{"relative", "sops://config/secrets%20test.yaml#/password", filepath.Join(cwd, "config", "secrets test.yaml")},
		{"opaque", "sops:secrets%23test.yaml", filepath.Join(cwd, "secrets#test.yaml")},
		{"absolute", "sops:///secrets.yaml", absolute},
		{"missing path", "sops:#/password", ""},
		{"query", "sops://config/secrets.yaml?option=value", ""},
		{"port", "sops://config:123/secrets.yaml", ""},
		{"user info", "sops://user@config/secrets.yaml", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uri, err := url.Parse(tc.uri)
			if err != nil {
				t.Fatal(err)
			}
			got, err := resourcePath(*uri)
			if tc.want == "" {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("resourcePath = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestSelectValue(t *testing.T) {
	const document = `{"database":{"password":"line\nvalue","users":[{"enabled":true}],"a/b~c":42,"empty":null}}`
	for _, tc := range []struct {
		name, fragment, want, wantError string
	}{
		{"string", "/database/password", "line\nvalue", ""},
		{"array index", "database/users/0/enabled", "true", ""},
		{"array", "/database/users", `[{"enabled":true}]`, ""},
		{"object", "/database/users/0", `{"enabled":true}`, ""},
		{"escaped key", "/database/a~1b~0c", "42", ""},
		{"null", "/database/empty", "null", ""},
		{"missing key", "/database/missing", "", "has no key"},
		{"invalid index", "/database/users/-1", "", "invalid SOPS array index"},
		{"out of bounds", "/database/users/1", "", "invalid SOPS array index"},
		{"scalar traversal", "/database/password/extra", "", "cannot descend into a scalar"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectValue([]byte(document), tc.fragment)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("selectValue error = %v; want %q", err, tc.wantError)
				}
				return
			}
			if err != nil || string(got) != tc.want {
				t.Fatalf("selectValue = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestExternalReader(t *testing.T) {
	if testing.Short() {
		t.Skip("external reader integration test")
	}
	for _, name := range []string{"pkl", "sops", "age-keygen"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("%s is required for the integration test", name)
		}
	}

	dir := t.TempDir()
	reader := filepath.Join(dir, "pkl-reader-sops.exe")
	runCommand(t, "", "go", "build", "-o", reader, ".")
	key := filepath.Join(dir, "age-key.txt")
	runCommand(t, dir, "age-keygen", "-o", key)
	t.Setenv("SOPS_AGE_KEY_FILE", key)
	recipient := strings.TrimSpace(string(runCommand(t, dir, "age-keygen", "-y", key)))

	configDir := filepath.Join(dir, "config")
	if err := os.Mkdir(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(configDir, "plain.yaml"), []byte("database:\n  password: synthetic value\n  users:\n    - enabled: true\n"))
	encrypted := runCommand(t, dir, "sops", "encrypt", "--age", recipient, "config/plain.yaml")
	writeTestFile(t, filepath.Join(configDir, "secrets test.yaml"), encrypted)

	writeTestFile(t, filepath.Join(dir, "smoke.pkl"), []byte(`password = read("sops://config/secrets%20test.yaml#/database/password").text
enabled = read("sops://config/secrets%20test.yaml#/database/users/0/enabled").text == "true"
document = read("sops://config/secrets%20test.yaml").text.contains("password: synthetic value")
`))
	option := "sops=" + reader
	got := string(runCommand(t, dir, "pkl", "eval", "smoke.pkl", "--external-resource-reader", option))
	const want = "password = \"synthetic value\"\nenabled = true\ndocument = true\n"
	if got != want {
		t.Fatalf("pkl output = %q; want %q", got, want)
	}

	writeTestFile(t, filepath.Join(dir, "missing.pkl"), []byte(`value = read("sops://config/secrets%20test.yaml#/database/missing").text`))
	cmd := exec.Command("pkl", "eval", "missing.pkl", "--external-resource-reader", option)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), `SOPS object has no key "missing"`) {
		t.Fatalf("expected missing-key error, got %v\n%s", err, output)
	}
}

func runCommand(t *testing.T, dir, name string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%s %v: %v\n%s", name, args, err, exit.Stderr)
		}
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return output
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
