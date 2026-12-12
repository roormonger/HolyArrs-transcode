//go:build linux

package plugins

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// gpuPaths is what a plugin allowed to use the graphics card gets on top of
// the sandbox's usual paths.
type gpuPaths struct {
	// Devices are opened for reading, writing and device calls.
	Devices []string `json:"devices"`
	// Libs hold the drivers and the loader a dynamic program starts with.
	Libs []string `json:"libs"`
	// Info is what drivers read to find the card.
	Info []string `json:"info"`
	// Extra is opened for reading, writing and making files. Only the test
	// image sets it, to find what a driver needs.
	Extra []string `json:"extra,omitempty"`
}

// hostGPU lists this machine's graphics paths. A path that is not there is
// left out by the rule itself, so one list serves every vendor.
func hostGPU() *gpuPaths {
	nvidia, _ := filepath.Glob("/dev/nvidia*")
	var extra []string
	if v := os.Getenv("HOLYARRS_GPU_TEST_PATHS"); v != "" {
		extra = strings.Split(v, ",")
		log.Printf("plugins: GPU test: also letting GPU plugins write to %s", v)
	}
	return &gpuPaths{
		Extra:   extra,
		Devices: append(nvidia, "/dev/dri"),
		Libs:    []string{"/lib", "/lib64", "/usr/lib", "/usr/lib64"},
		Info:    []string{"/etc/ld.so.cache", "/proc", "/sys/bus/pci", "/sys/class/drm", "/sys/dev/char", "/sys/devices", "/sys/module"},
	}
}

// allow adds the Landlock rules through add, the ruleset's own helper.
func (g *gpuPaths) allow(add func(path string, dirAccess, fileAccess uint64, required bool) error) error {
	const device = llFileRW | unix.LANDLOCK_ACCESS_FS_IOCTL_DEV
	for _, set := range []struct {
		paths     []string
		dir, file uint64
	}{
		{g.Devices, device | unix.LANDLOCK_ACCESS_FS_READ_DIR, device},
		{g.Libs, llDirRead | unix.LANDLOCK_ACCESS_FS_EXECUTE, llFileRead | unix.LANDLOCK_ACCESS_FS_EXECUTE},
		{g.Info, llDirRead, llFileRead},
		{g.Extra, llDirRW, llFileRW},
	} {
		for _, p := range set.paths {
			if err := add(p, set.dir, set.file, false); err != nil {
				return err
			}
		}
	}
	return nil
}
