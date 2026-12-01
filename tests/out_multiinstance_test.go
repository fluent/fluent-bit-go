package tests

import (
	"context"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOutMultiinstance(t *testing.T) {
	ctx := context.Background()
	ctr := buildAndRun(ctx, t, "out_multiinstance")

	health := queryHealth(ctx, t, ctr)
	assert.Equal(t, "ok", health["status"])

	out := logsFromFile(ctx, t, ctr, "/tmp/out.log")

	// e.g. [0] dummy.local: [2026-12-01 18:58:02.831616617 +0000 UTC, {"message": hello from multiinstance, }
	reDummy := regexp.MustCompile(`\[0\] dummy\.local: \[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+0000 UTC, \{"message": hello from multiinstance, \}`)
	assert.Regexp(t, reDummy, out)

	// e.g. [0] cpu.local: [2026-12-01 18:58:02.83162595 +0000 UTC, {"user_p": %!s(float64=0.25), "system_p": %!s(float64=1.25), "cpu_p": %!s(float64=1.5), }
	reCPU := regexp.MustCompile(`\[0\] cpu\.local: \[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ \+0000 UTC, \{.*"cpu_p":.*"user_p":.*"system_p":.*\}`)
	assert.Regexp(t, reCPU, out)
}
