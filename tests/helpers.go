package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const flbHTTPPort = "2020/tcp"

func buildAndRun(
	ctx context.Context,
	t *testing.T,
	plugin string,
) testcontainers.Container {
	t.Helper()

	flbVersion := "latest"
	if v := os.Getenv("FLB_VERSION"); v != "" {
		flbVersion = v
	}

	req := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Context:    "../",
			Dockerfile: "examples/" + plugin + "/Dockerfile",
			BuildArgs: map[string]*string{
				"FLB_VERSION": &flbVersion,
				"PLUGIN":      &plugin,
			},
			KeepImage: false,
		},
		ExposedPorts: []string{flbHTTPPort},
		WaitingFor: wait.ForHTTP("/api/v2/health").
			WithPort(flbHTTPPort).
			WithStartupTimeout(1 * time.Minute),
	}

	ctr, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: req,
			Started:          true,
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ctr.Terminate(context.Background()) })

	time.Sleep(5 * time.Second)

	return ctr
}

func logsFromFile(
	ctx context.Context,
	t *testing.T,
	ctr testcontainers.Container,
	path string,
) string {
	t.Helper()

	rc, err := ctr.CopyFileFromContainer(ctx, path)
	require.NoError(t, err)
	defer rc.Close()

	out, err := io.ReadAll(rc)
	require.NoError(t, err)

	fmt.Printf("content of %s:\n%s", path, out)
	return string(out)
}

func queryHealth(
	ctx context.Context,
	t *testing.T,
	ctr testcontainers.Container,
) map[string]any {
	t.Helper()

	host, err := ctr.Host(ctx)
	require.NoError(t, err)

	port, err := ctr.MappedPort(ctx, flbHTTPPort)
	require.NoError(t, err)

	resp, err := http.Get(fmt.Sprintf("http://%s:%s/api/v2/health", host, port.Port()))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return body
}
