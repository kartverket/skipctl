package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kartverket/skipctl/pkg/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateManifestJsonnetValid(t *testing.T) {
	// The syntax and content is valid.
	validJsonnetManifest := `
{
  apiVersion: "skiperator.kartverket.no/v1alpha1",
  kind: "Application",
  metadata: {
    name: "valid-manifest",
    namespace: "devex",
  },
  spec: {
    image: "kartverket/example",
    port: 8080,
    replicas: {
      min: 1,
      max: 5,
    },
  },
}
`

	doc := newTestDocument(validJsonnetManifest, "valid.jsonnet")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc)
	result := validator.GetResults()

	require.NoError(t, err, "ValidateManifest should not return an error for valid Jsonnet input")
	assert.Equal(t, 0, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 0, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 0, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 1, result.ValidCount, "unexpected result.ValidCount")
}

func TestValidateManifestJsonnetInvalid(t *testing.T) {
	// The syntax is valid but the spec is missing port. This manifest is invalid.
	validJsonnet := `
{
  apiVersion: "skiperator.kartverket.no/v1alpha1",
  kind: "Application",
  metadata: {
    name: "valid-manifest",
    namespace: "devex",
  },
  spec: {
    image: "kartverket/example",
  },
}
`

	doc := newTestDocument(validJsonnet, "valid.jsonnet")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc)
	result := validator.GetResults()

	require.Error(t, err, "ValidateManifest should return an error for invalid manifest")
	assert.Equal(t, 0, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 1, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 0, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 0, result.ValidCount, "unexpected result.ValidCount")
}

func TestValidateManifestJsonnetSyntaxError(t *testing.T) {
	// This document contains syntax errors and should fail validation
	invalidJsonnet := `
	{
  apiVersion: "skiperator.kartverket.no/v1alpha1",
  kind: "Application",
  metadata:
    name: "valid-manifest",
    namespace: "devex"
  },
  spec: {
    image: "kartverket/example",
    port: 8080,
  },
}
`

	doc := newTestDocument(invalidJsonnet, "invalid.jsonnet")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc)
	result := validator.GetResults()

	require.Error(t, err, "expected error for invalid Jsonnet input")

	assert.Equal(t, 1, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 0, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 0, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 0, result.ValidCount, "unexpected result.ValidCount")
}

func TestValidateManifestYamlValid(t *testing.T) {
	// this is a valid manifest
	validYamlManifest := `
apiVersion: skiperator.kartverket.no/v1alpha1
kind: Application
metadata:
  name: valid-manifest
  namespace: devex
spec:
  image: "kartverket/example"
  port: 8080
  replicas:
    min: 1
    max: 5
`

	doc := newTestDocument(validYamlManifest, "valid.yaml")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc)
	result := validator.GetResults()

	require.NoError(t, err, "ValidateManifest should not return an error for valid yaml input")
	assert.Equal(t, 0, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 0, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 0, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 1, result.ValidCount, "unexpected result.ValidCount")
}

func TestValidateManifestYamlInvalid(t *testing.T) {
	// this is valid yaml syntax but spec is missing port field, should fail validation
	validYaml := `
apiVersion: skiperator.kartverket.no/v1alpha1
kind: Application
metadata:
  name: valid-manifest
  namespace: devex
spec:
  image: "kartverket/example"
`

	doc := newTestDocument(validYaml, "valid.yaml")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc)
	result := validator.GetResults()

	require.Error(t, err, "expected  error for invalid Yaml manifest")

	assert.Equal(t, 0, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 1, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 0, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 0, result.ValidCount, "unexpected result.ValidCount")
}

func TestValidateManifestYamlSyntaxError(t *testing.T) {
	// This document has syntax errors, should fail validation
	invalidYaml := `
	apiVersion: skiperator.kartverket.no/v1alpha1
kind Application
metadata
  			name: valid-manifest
  namespace: devex
spec:
  image: "kartverket/example"
`

	doc := newTestDocument(invalidYaml, "invalid.yaml")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc) // TODO does not return error, why?
	result := validator.GetResults()
	hasError := result.HasValidationFailed()

	require.Error(t, err, "expected error for invalid Yaml input")
	assert.True(t, hasError, "expected error for invalid yaml")
	assert.Equal(t, 1, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 0, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 0, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 0, result.ValidCount, "unexpected result.ValidCount")
}

func TestValidateManifestKustomize(t *testing.T) {
	application := `
apiVersion: skiperator.kartverket.no/v1alpha1
kind: Application
metadata:
  name: kustomized
spec:
  image: "kartverket/example"
%s`
	tests := []struct {
		name        string
		resources   string
		application string
		wantErr     bool
		wantValid   int
		wantInvalid int
		wantError   int
	}{
		{name: "valid", resources: "application.yaml", application: "  port: 8080\n", wantValid: 1},
		{name: "invalid resource", resources: "application.yaml", application: "", wantErr: true, wantInvalid: 1},
		{name: "build failure", resources: "missing.yaml", application: "", wantErr: true, wantError: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			kustomization := filepath.Join(dir, constants.ManifestKustomizeYaml)
			writeFile(t, kustomization, "namespace: devex\nresources:\n  - "+tt.resources+"\n")
			writeFile(t, filepath.Join(dir, "application.yaml"), fmt.Sprintf(application, tt.application))

			doc := &Document{Name: kustomization, Extension: constants.ManifestKustomizeYaml}
			validator := NewValidator(t.TempDir(), true)
			err := validator.ValidateManifest(doc)
			result := validator.GetResults()

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantError, result.ErrorCount, "unexpected result.ErrorCount")
			assert.Equal(t, tt.wantInvalid, result.InvalidCount, "unexpected result.InvalidCount")
			assert.Equal(t, tt.wantValid, result.ValidCount, "unexpected result.ValidCount")
		})
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func TestValidateManifestSkipsCustomResourceDefinition(t *testing.T) {
	// The CRD is skipped, while the custom resource next to it is still validated.
	manifests := `
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  group: example.com
---
apiVersion: skiperator.kartverket.no/v1alpha1
kind: Application
metadata:
  name: invalid-manifest
  namespace: devex
spec:
  image: "kartverket/example"
`

	doc := newTestDocument(manifests, "crd.yaml")
	validator := NewValidator(t.TempDir(), true)
	err := validator.ValidateManifest(doc)
	result := validator.GetResults()

	require.Error(t, err, "expected error for the invalid Application")
	assert.Equal(t, 0, result.ErrorCount, "unexpected result.ErrorCount")
	assert.Equal(t, 1, result.InvalidCount, "unexpected result.InvalidCount")
	assert.Equal(t, 1, result.SkippedCount, "unexpected result.SkippedCount")
	assert.Equal(t, 0, result.ValidCount, "unexpected result.ValidCount")
}
