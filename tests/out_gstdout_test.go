package tests

import (
	"context"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOutGstdout(t *testing.T) {
	ctx := context.Background()
	ctr := buildAndRun(ctx, t, "out_gstdout")

	health := queryHealth(ctx, t, ctr)
	assert.Equal(t, "ok", health["status"])

	out := logsFromFile(ctx, t, ctr, "/tmp/out.log")

	// e.g. [0] test: [2026-12-01 18:57:42.831715681 +0000 UTC, {"message": hello from gstdout, }
	re := regexp.MustCompile(`\[0\] test: \[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+0000 UTC, \{"message": hello from gstdout, \}`)
	assert.Regexp(t, re, out)
}
