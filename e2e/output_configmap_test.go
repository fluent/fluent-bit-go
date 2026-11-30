package e2e_test

import (
	"context"
	"strings"
	"testing"
)

// TestOutputConfigMapGracefulDegradation verifies that plugins using WithConfigMap
// load cleanly on Fluent Bit versions before 5.1.1 (which ignore config_map).
func TestOutputConfigMapGracefulDegradation(t *testing.T) {
	ctx := context.Background()
	for _, fbVersion := range testVersions() {
		fbVersion := fbVersion
		t.Run("fb-"+fbVersion, func(t *testing.T) {
			t.Parallel()
			versionBelow(t, fbVersion, "5.1.1")

			imageTag := buildImage(ctx, t, "out_configmap", fbVersion)
			output, exitCode := runImage(ctx, t, imageTag)
			t.Logf("output:\n%s", output)

			if exitCode != 0 {
				t.Errorf("expected exit code 0 (clean load), got %d\noutput:\n%s", exitCode, output)
			}
			if strings.Contains(strings.ToLower(output), "panic") {
				t.Errorf("unexpected panic in output:\n%s", output)
			}
		})
	}
}

// TestOutputConfigMapTypedSchema verifies that WithConfigMap provides proper
// typed schema validation on Fluent Bit 5.1.1+.
func TestOutputConfigMapTypedSchema(t *testing.T) {
	ctx := context.Background()
	for _, fbVersion := range testVersions() {
		fbVersion := fbVersion
		t.Run("fb-"+fbVersion, func(t *testing.T) {
			t.Parallel()
			versionAtLeast(t, fbVersion, "5.1.1")

			imageTag := buildImage(ctx, t, "out_configmap", fbVersion)
			output, exitCode := runImage(ctx, t, imageTag)
			t.Logf("output:\n%s", output)

			if exitCode != 0 {
				t.Errorf("expected exit code 0, got %d\noutput:\n%s", exitCode, output)
			}
			if !strings.Contains(output, "[e2e] ENDPOINT=http://my-server:9200") {
				t.Errorf("expected '[e2e] ENDPOINT=http://my-server:9200' in output:\n%s", output)
			}
		})
	}
}
