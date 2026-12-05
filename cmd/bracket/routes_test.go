package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRoutePackage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
		"app.go": `package demo

//bracket:route GET / -> Home
func Home() {}

//bracket:route POST /users -> CreateUser name=createUser
func CreateUser() {}
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRunRoutes(t *testing.T) {
	dir := writeRoutePackage(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"routes", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	for _, want := range []string{"GET", "/users", "CreateUser", "name=createUser"} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}
}

func TestRunRoutesJSON(t *testing.T) {
	dir := writeRoutePackage(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"routes", "-json", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	var routes []struct {
		Method  string `json:"method"`
		Pattern string `json:"pattern"`
		Handler string `json:"handler"`
		Name    string `json:"name"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &routes); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout.String())
	}
	if len(routes) != 2 {
		t.Fatalf("routes = %d, want 2", len(routes))
	}
	if routes[0].Pattern != "/" || routes[0].Handler != "Home" {
		t.Fatalf("first route = %+v", routes[0])
	}
}

func TestRunRoutesFilters(t *testing.T) {
	dir := writeRoutePackage(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"routes", "-method", "post", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "/users") || strings.Contains(output, "\nGET") {
		t.Fatalf("method filter output = %q", output)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"routes", "-pattern", "users", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	output = stdout.String()
	if !strings.Contains(output, "/users") || strings.Contains(output, "Home") {
		t.Fatalf("pattern filter output = %q", output)
	}
}

func TestRunRoutesNoRoutes(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"routes", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "no routes found") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
