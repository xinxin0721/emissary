package kubeapply_test

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/emissary-ingress/emissary/v3/pkg/kubeapply"
)

// TestCollectYAML_FilePaths verifies that CollectYAML recognizes
// .yaml, .yml and their case variants when passed as direct file paths,
// and that non-YAML files are skipped.
func TestCollectYAML_FilePaths(t *testing.T) {
	dir := t.TempDir()

	// Create files with various extensions.
	names := []string{
		"20-rbac.yml",
		"30-service.YAML",
		"10-deploy.yaml",
		"40-config.YML",
		"50-secret.Yaml",
		"skip-me.json",
		"readme.txt",
	}
	for _, name := range names {
		err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0o644)
		require.NoError(t, err)
	}

	// Pass each file path individually.
	var paths []string
	for _, name := range names {
		paths = append(paths, filepath.Join(dir, name))
	}

	collection, err := kubeapply.CollectYAML(paths...)
	require.NoError(t, err)

	// Non-YAML files must not appear.
	allFiles := flattenCollection(collection)
	assert.NotContains(t, allFiles, filepath.Join(dir, "skip-me.json"))
	assert.NotContains(t, allFiles, filepath.Join(dir, "readme.txt"))

	// YAML files must be grouped into the correct phases.
	assert.Contains(t, collection, "10")
	assert.Contains(t, collection, "20")
	assert.Contains(t, collection, "30")
	assert.Contains(t, collection, "40")
	assert.Contains(t, collection, "50")

	assert.Equal(t, []string{filepath.Join(dir, "10-deploy.yaml")}, collection["10"])
	assert.Equal(t, []string{filepath.Join(dir, "20-rbac.yml")}, collection["20"])
	assert.Equal(t, []string{filepath.Join(dir, "30-service.YAML")}, collection["30"])
	assert.Equal(t, []string{filepath.Join(dir, "40-config.YML")}, collection["40"])
	assert.Equal(t, []string{filepath.Join(dir, "50-secret.Yaml")}, collection["50"])
}

// TestCollectYAML_DirectoryScan verifies that CollectYAML discovers
// YAML files when scanning a directory, including case-insensitive
// extensions, and skips non-YAML files.
func TestCollectYAML_DirectoryScan(t *testing.T) {
	dir := t.TempDir()

	// Create a subdirectory to verify recursive walking.
	sub := filepath.Join(dir, "sub")
	require.NoError(t, os.Mkdir(sub, 0o755))

	files := map[string]string{
		"10-base.yaml":     "phase 10",
		"20-rbac.yml":      "phase 20",
		"30-service.YAML":  "phase 30",
		"sub/40-app.YML":   "phase 40",
		"sub/50-db.Yaml":   "phase 50",
		"notes.md":         "skip",
		"sub/config.json":  "skip",
	}
	for name, content := range files {
		err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
		require.NoError(t, err)
	}

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)

	// Non-YAML files must not appear anywhere.
	allFiles := flattenCollection(collection)
	for _, name := range []string{"notes.md", "config.json"} {
		for _, f := range allFiles {
			assert.NotEqual(t, name, filepath.Base(f), "non-YAML file %q should be skipped", name)
		}
	}

	// Verify phases.
	assert.Contains(t, collection, "10")
	assert.Contains(t, collection, "20")
	assert.Contains(t, collection, "30")
	assert.Contains(t, collection, "40")
	assert.Contains(t, collection, "50")

	// Verify that files without a numeric prefix go to "last" phase.
	// (All our test files have prefixes, so "last" should not exist.)
	assert.NotContains(t, collection, "last")
}

// TestCollectYAML_NoNumericPrefix verifies that files without the NN-
// prefix are assigned to the "last" phase.
func TestCollectYAML_NoNumericPrefix(t *testing.T) {
	dir := t.TempDir()

	err := os.WriteFile(filepath.Join(dir, "extra.yml"), []byte("test"), 0o644)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(dir, "addon.YML"), []byte("test"), 0o644)
	require.NoError(t, err)

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)

	assert.Contains(t, collection, "last")
	got := collection["last"]
	sort.Strings(got)
	assert.Equal(t, []string{
		filepath.Join(dir, "addon.YML"),
		filepath.Join(dir, "extra.yml"),
	}, got)
}

// TestCollectYAML_EmptyDirectory verifies that scanning an empty
// directory returns an empty collection without error.
func TestCollectYAML_EmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)
	assert.Empty(t, collection)
}

// flattenCollection returns all file paths from a YAMLCollection.
func flattenCollection(c kubeapply.YAMLCollection) []string {
	var out []string
	for _, files := range c {
		out = append(out, files...)
	}
	return out
}
