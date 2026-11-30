package e2e_test

import (
	"context"
	"strings"
	"testing"
)

func TestInputBasicRegistration(t *testing.T) {
	ctx := context.Background()
	for _, fbVersion := range testVersions() {
		fbVersion := fbVersion
		t.Run("fb-"+fbVersion, func(t *testing.T) {
			t.Parallel()
			versionAtLeast(t, fbVersion, "1.9")

			imageTag := buildImage(ctx, t, "in_basic", fbVersion)
			output, exitCode := runImage(ctx, t, imageTag)
			t.Logf("output:\n%s", output)

			if exitCode != 0 {
				t.Errorf("expected exit code 0, got %d", exitCode)
			}
			if !strings.Contains(output, "[e2e] INPUT_INIT") {
				t.Errorf("expected '[e2e] INPUT_INIT' in output:\n%s", output)
			}
			if !strings.Contains(output, `"e2e"`) || !strings.Contains(output, `"pass"`) {
				t.Errorf("expected e2e=pass record in output:\n%s", output)
			}
		})
	}
}
