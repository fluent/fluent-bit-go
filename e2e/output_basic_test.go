package e2e_test

import (
	"context"
	"strings"
	"testing"
)

func TestOutputBasicRegistration(t *testing.T) {
	ctx := context.Background()
	for _, fbVersion := range testVersions() {
		fbVersion := fbVersion
		t.Run("fb-"+fbVersion, func(t *testing.T) {
			t.Parallel()
			imageTag := buildImage(ctx, t, "out_basic", fbVersion)
			output, exitCode := runImage(ctx, t, imageTag)
			t.Logf("output:\n%s", output)

			if exitCode != 0 {
				t.Errorf("expected exit code 0, got %d", exitCode)
			}
			if !strings.Contains(output, "[e2e] PARAM=hello_world") {
				t.Errorf("expected '[e2e] PARAM=hello_world' in output:\n%s", output)
			}
			if !strings.Contains(output, "[e2e] FLUSH_OK") {
				t.Errorf("expected '[e2e] FLUSH_OK' in output:\n%s", output)
			}
		})
	}
}
