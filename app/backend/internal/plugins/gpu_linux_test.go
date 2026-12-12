//go:build linux

package plugins

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Only a plugin with the GPU grant reaches the graphics paths: it may write a
// device, read a library and driver details, and start a dynamically linked
// program. Without the grant none of that works.
func TestLinuxSandboxGPU(t *testing.T) {
	if landlockABI() < 1 {
		t.Skip("kernel has no Landlock; sandbox test skipped")
	}
	root, data, probe := probeDirs(t)
	paths := &gpuPaths{Devices: []string{filepath.Join(root, "dev")}, Libs: []string{filepath.Join(root, "lib")}, Info: []string{filepath.Join(root, "info")}}
	for _, d := range []string{"dev", "lib", "info"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, d, "f"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(gpu bool, args ...string) error {
		p, err := (ExecRunner{Sandbox: LinuxSandbox{gpu: paths}}).Start(context.Background(), Spec{Program: probe, Args: args, DataDir: data, GPU: gpu})
		if err != nil {
			t.Fatal(err)
		}
		return p.Wait()
	}
	if err := run(true, "listen"); err != nil {
		t.Errorf("with the GPU, listen: %v", err)
	}
	if err := run(false, "listen"); err == nil {
		t.Error("without the GPU, listen worked")
	}
	for _, c := range []struct {
		op, dir string
		ok      bool
	}{
		{"write", "dev", true}, {"read", "lib", true}, {"read", "info", true},
		{"write", "lib", false}, {"write", "info", false},
	} {
		if err := run(true, c.op, filepath.Join(root, c.dir, "f")); (err == nil) != c.ok {
			t.Errorf("with the GPU, %s %s: err %v", c.op, c.dir, err)
		}
		if err := run(false, c.op, filepath.Join(root, c.dir, "f")); err == nil {
			t.Errorf("without the GPU, %s %s worked", c.op, c.dir)
		}
	}
}

// The real library folders let a dynamically linked program start, which the
// plain sandbox refuses.
func TestLinuxSandboxGPUDynamicProgram(t *testing.T) {
	if landlockABI() < 1 {
		t.Skip("kernel has no Landlock; sandbox test skipped")
	}
	raw, err := os.ReadFile("/usr/bin/true")
	if err != nil {
		t.Skip("no /usr/bin/true")
	}
	root := t.TempDir()
	data, program := filepath.Join(root, "data"), filepath.Join(root, "run-true")
	if err := os.MkdirAll(data, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, raw, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(gpu bool) error {
		p, err := (ExecRunner{Sandbox: LinuxSandbox{}}).Start(context.Background(), Spec{Program: program, DataDir: data, GPU: gpu})
		if err != nil {
			t.Fatal(err)
		}
		return p.Wait()
	}
	if err := run(true); err != nil {
		t.Errorf("with the GPU: %v", err)
	}
	if err := run(false); err == nil {
		t.Error("a dynamic program started without the GPU grant")
	}
}
