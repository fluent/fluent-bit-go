package e2e_test

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestMain(m *testing.M) {
	if _, err := exec.LookPath("docker"); err != nil {
		fmt.Println("skipping e2e: docker not found in PATH")
		os.Exit(0)
	}
	os.Exit(m.Run())
}
