package e2e_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	imageCache sync.Map
	_, b, _, _ = runtime.Caller(0)
	repoRoot   = filepath.Join(filepath.Dir(b), "..")
)

// fbVersions is the full test matrix ordered oldest to newest.
var fbVersions = []string{"1.4", "1.9", "2.2", "3.2", "5.1.0", "5.1.1", "latest"}

// buildImage builds the fixture Docker image for a given FB version.
// Results are cached within the test run.
func buildImage(ctx context.Context, t *testing.T, fixtureName, fbVersion string) string {
	t.Helper()
	cacheKey := fixtureName + "@" + fbVersion
	if v, ok := imageCache.Load(cacheKey); ok {
		return v.(string)
	}

	tag := fmt.Sprintf("flb-e2e-%s-%s", fixtureName, strings.ReplaceAll(fbVersion, ".", ""))
	dockerfilePath := filepath.Join("fixtures", fixtureName, "Dockerfile")
	fbVersionCopy := fbVersion

	t.Logf("building image %s (FB %s)...", tag, fbVersion)
	req := tc.GenericContainerRequest{
		ContainerRequest: tc.ContainerRequest{
			FromDockerfile: tc.FromDockerfile{
				Context:    repoRoot,
				Dockerfile: dockerfilePath,
				BuildArgs: map[string]*string{
					"FB_VERSION": &fbVersionCopy,
				},
				Tag:          tag,
				KeepImage:    true,
				PrintBuildLog: true,
			},
		},
		Started: false,
	}

	c, err := tc.GenericContainer(ctx, req)
	if err != nil {
		t.Fatalf("buildImage %s@%s: %v", fixtureName, fbVersion, err)
	}
	if c != nil {
		_ = c.Terminate(ctx)
	}

	imageCache.Store(cacheKey, tag)
	return tag
}

// runImage runs a pre-built image and returns its combined stdout+stderr and exit code.
func runImage(ctx context.Context, t *testing.T, imageTag string) (output string, exitCode int) {
	t.Helper()

	runCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	c, err := tc.GenericContainer(runCtx, tc.GenericContainerRequest{
		ContainerRequest: tc.ContainerRequest{
			Image:      imageTag,
			WaitingFor: wait.ForExit().WithExitTimeout(45 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("runImage %s: %v", imageTag, err)
	}
	t.Cleanup(func() { _ = c.Terminate(ctx) })

	logs, err := c.Logs(runCtx)
	if err != nil {
		t.Fatalf("runImage logs %s: %v", imageTag, err)
	}
	defer logs.Close()
	raw, _ := io.ReadAll(logs)
	output = string(raw)

	state, err := c.State(runCtx)
	if err != nil {
		t.Fatalf("runImage state %s: %v", imageTag, err)
	}
	return output, state.ExitCode
}

// versionAtLeast skips the test if version is below minimum.
// "latest" is treated as always at least any version.
func versionAtLeast(t *testing.T, version, minimum string) {
	t.Helper()
	if version == "latest" {
		return
	}
	if compareSemver(version, minimum) < 0 {
		t.Skipf("skipping: FB %s < %s", version, minimum)
	}
}

// versionBelow skips the test if version is at or above ceiling.
func versionBelow(t *testing.T, version, ceiling string) {
	t.Helper()
	if version == "latest" {
		t.Skipf("skipping: FB latest is not below %s", ceiling)
		return
	}
	if compareSemver(version, ceiling) >= 0 {
		t.Skipf("skipping: FB %s >= %s", version, ceiling)
	}
}

// compareSemver compares two "major.minor[.patch]" version strings.
// Returns -1, 0, or 1.
func compareSemver(a, b string) int {
	aParts := strings.SplitN(a, ".", 3)
	bParts := strings.SplitN(b, ".", 3)
	for i := 0; i < 3; i++ {
		av, bv := 0, 0
		if i < len(aParts) {
			av, _ = strconv.Atoi(aParts[i])
		}
		if i < len(bParts) {
			bv, _ = strconv.Atoi(bParts[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

// testVersions returns the versions to run based on FLB_VERSION env var.
// If FLB_VERSION is set, only that version is returned (CI matrix mode).
func testVersions() []string {
	if v := strings.TrimSpace(os.Getenv("FLB_VERSION")); v != "" {
		return []string{v}
	}
	return fbVersions
}
