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

// touch creates an empty file at the given path.
func touch(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, nil, 0o644))
}

func TestCollectYAML_DirectoryScan(t *testing.T) {
	dir := t.TempDir()

	// YAML files with various extensions and case variations.
	touch(t, filepath.Join(dir, "20-rbac.yml"))
	touch(t, filepath.Join(dir, "30-service.YAML"))
	touch(t, filepath.Join(dir, "01-namespace.yaml"))
	touch(t, filepath.Join(dir, "10-crd.YML"))
	touch(t, filepath.Join(dir, "05-mixed.Yaml"))
	touch(t, filepath.Join(dir, "07-mixed.Yml"))
	touch(t, filepath.Join(dir, "no-phase.yaml"))
	touch(t, filepath.Join(dir, "no-phase2.YML"))

	// Non-YAML files that must be skipped.
	touch(t, filepath.Join(dir, "README.md"))
	touch(t, filepath.Join(dir, "values.json"))
	touch(t, filepath.Join(dir, "script.sh"))
	touch(t, filepath.Join(dir, "notes.txt"))

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)

	// Verify phased files.
	assert.Len(t, collection["01"], 1)
	assert.Len(t, collection["05"], 1)
	assert.Len(t, collection["07"], 1)
	assert.Len(t, collection["10"], 1)
	assert.Len(t, collection["20"], 1)
	assert.Len(t, collection["30"], 1)

	// Verify no-prefix files go to "last".
	assert.Len(t, collection["last"], 2)

	// Verify total file count: 8 YAML, 0 non-YAML.
	total := 0
	for _, files := range collection {
		total += len(files)
	}
	assert.Equal(t, 8, total)
}

func TestCollectYAML_FilePaths(t *testing.T) {
	dir := t.TempDir()

	yamlFile := filepath.Join(dir, "20-rbac.yml")
	yamlFile2 := filepath.Join(dir, "30-service.YAML")
	txtFile := filepath.Join(dir, "notes.txt")

	touch(t, yamlFile)
	touch(t, yamlFile2)
	touch(t, txtFile)

	// Pass individual file paths, not a directory.
	collection, err := kubeapply.CollectYAML(yamlFile, yamlFile2, txtFile)
	require.NoError(t, err)

	// .yml and .YAML should be collected; .txt should not.
	total := 0
	for _, files := range collection {
		total += len(files)
	}
	assert.Equal(t, 2, total)
	assert.Len(t, collection["20"], 1)
	assert.Len(t, collection["30"], 1)
	assert.Len(t, collection["last"], 0)
}

func TestCollectYAML_NonYAMLSkipped(t *testing.T) {
	dir := t.TempDir()

	nonYAML := []string{
		"config.json",
		"README.md",
		"deploy.sh",
		"main.go",
		"chart.tar.gz",
		"image.png",
		"01-almost.yamll",
		"02-nope.yam",
	}
	for _, name := range nonYAML {
		touch(t, filepath.Join(dir, name))
	}

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)
	assert.Len(t, collection, 0)
}

func TestCollectYAML_PhaseOrdering(t *testing.T) {
	dir := t.TempDir()

	touch(t, filepath.Join(dir, "30-service.YAML"))
	touch(t, filepath.Join(dir, "01-ns.yml"))
	touch(t, filepath.Join(dir, "20-rbac.yml"))
	touch(t, filepath.Join(dir, "unprefixed.yaml"))

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)

	// Collect and sort phase names the same way ApplyAndWait does.
	var phases []string
	for p := range collection {
		phases = append(phases, p)
	}
	sort.Strings(phases)

	assert.Equal(t, []string{"01", "20", "30", "last"}, phases)
}

func TestCollectYAML_AllExtensionVariants(t *testing.T) {
	dir := t.TempDir()

	variants := []string{
		"a.yaml",
		"b.yml",
		"c.YAML",
		"d.YML",
		"e.Yaml",
		"f.Yml",
		"g.yAML",
		"h.yMl",
	}
	for _, name := range variants {
		touch(t, filepath.Join(dir, name))
	}

	collection, err := kubeapply.CollectYAML(dir)
	require.NoError(t, err)

	total := 0
	for _, files := range collection {
		total += len(files)
	}
	assert.Equal(t, len(variants), total)
}
