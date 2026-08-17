package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReportsHonorSeedWhenCacheEnabled(t *testing.T) {
	binName := "goldcalc"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	cacheDir := filepath.Join(t.TempDir(), "cache")
	pricesFile := filepath.Join("..", "..", "examples", "sample_prices.csv")
	runCLI := func(seed, outputFile string) []byte {
		t.Helper()
		cmd := exec.Command(binPath,
			"-prices", pricesFile,
			"-cache=true",
			"-cache-dir", cacheDir,
			"-sim-paths", "100",
			"-sim-days", "25",
			"-ma-period", "5",
			"-seed", seed,
			"-output", outputFile,
		)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("run CLI with seed %s: %v\n%s", seed, err, output)
		}
		report, err := os.ReadFile(outputFile)
		if err != nil {
			t.Fatalf("read report for seed %s: %v", seed, err)
		}
		return report
	}

	first := runCLI("11", filepath.Join(t.TempDir(), "first.txt"))
	second := runCLI("12", filepath.Join(t.TempDir(), "second.txt"))

	withoutTiming := func(report []byte) string {
		text := strings.TrimSuffix(string(report), "\n")
		lines := strings.Split(text, "\n")
		if len(lines) > 0 {
			lines = lines[:len(lines)-1]
		}
		return strings.Join(lines, "\n")
	}
	if withoutTiming(first) == withoutTiming(second) {
		t.Fatal("changing the simulation seed did not change the cached report")
	}
}
