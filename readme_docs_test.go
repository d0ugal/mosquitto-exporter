package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// declaredMetrics returns every metric name declared as `Name: "mosquitto_..."` in
// the non-test Go sources of the repository.
func declaredMetrics(t *testing.T, root string) map[string]bool {
	t.Helper()

	re := regexp.MustCompile(`\bName:\s+"(mosquitto_[a-z0-9_]*)"`)
	names := map[string]bool{}

	var files []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if d.Name() == "vendor" || d.Name() == ".git" {
				return filepath.SkipDir
			}

			return nil
		}

		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			names[m[1]] = true
		}
	}

	return names
}

// TestReadmeDocumentsAllMetrics fails when a metric is declared in the code
// but missing from the README.
func TestReadmeDocumentsAllMetrics(t *testing.T) {
	root := "."

	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}

	names := declaredMetrics(t, root)
	if len(names) == 0 {
		t.Fatal("no metrics found in source; the pattern is out of date")
	}

	for name := range names {
		if !strings.Contains(string(readme), "`"+name+"`") {
			t.Errorf("metric %s is declared in code but not documented in README.md", name)
		}
	}
}

// TestReadmeHasNoUnknownMetrics fails when the README mentions a metric name
// that the code does not declare, which catches renamed or removed metrics.
func TestReadmeHasNoUnknownMetrics(t *testing.T) {
	root := "."

	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}

	names := declaredMetrics(t, root)
	mention := regexp.MustCompile(`\bmosquitto_[a-z0-9_]*[a-z0-9]`)
	suffixes := []string{"_bucket", "_sum", "_count"}

	for _, m := range mention.FindAllString(string(readme), -1) {
		if names[m] {
			continue
		}

		base := m
		for _, s := range suffixes {
			base = strings.TrimSuffix(base, s)
		}

		if !names[base] && true {
			t.Errorf("README.md mentions %s, which is not a declared metric", m)
		}
	}
}
