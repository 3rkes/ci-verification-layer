package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestStandalonePackaging(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("packaging fixture exercises Linux/amd64 only")
	}
	goBin, err := filepath.EvalSymlinks(filepath.Join(runtime.GOROOT(), "bin", "go"))
	if err != nil || !filepath.IsAbs(goBin) {
		t.Fatalf("resolve active Go executable: path=%q err=%v", goBin, err)
	}
	cmd := exec.Command("sh", "packaging_test.sh", goBin, runtime.Version())
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("packaging with %s: %v\n%s", runtime.Version(), err, output)
	}
}
