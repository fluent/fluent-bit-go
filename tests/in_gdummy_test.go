package tests

import (
	"context"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInGdummy(t *testing.T) {
	ctx := context.Background()
	ctr := buildAndRun(ctx, t, "in_gdummy")

	health := queryHealth(ctx, t, ctr)
	assert.Equal(t, "ok", health["status"])

	// FLB file output plugin writes to /tmp/out.log (path=/tmp, file=out.log).
	out := logsFromFile(ctx, t, ctr, "/tmp/out.log")

	// e.g. gdummy.0: [1796151442.831379907, {"message":"example"}]
	re := regexp.MustCompile(`gdummy\.0: \[\d+\.\d+, \{"message":"example"\}\]`)
	assert.Regexp(t, re, out)
}
