package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func findXmake() (string, error) {
	if p, err := exec.LookPath("xmake"); err == nil {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err == nil {
		scoop := filepath.Join(home, "scoop", "shims", "xmake.exe")
		if exists(scoop) {
			return scoop, nil
		}
	}
	return "", fmt.Errorf("找不到 xmake，可先 scoop install xmake")
}

func quoteArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func joinCmd(args []string) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = quoteArg(a)
	}
	return strings.Join(parts, " ")
}

func runXmake(root string, xmakeArgs ...string) error {
	xmake, err := findXmake()
	if err != nil {
		return err
	}
	fmt.Println(joinCmd(append([]string{filepath.Base(xmake)}, xmakeArgs...)))
	cmd := exec.Command(xmake, xmakeArgs...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func xmakeConfigureRelease(root string) error {
	return runXmake(root, "f", "-m", "release", "-y")
}

func xmakeBuild(root string, targets ...string) error {
	// -y 让新包的安装确认自动选是，免得第一次编译停在终端前等输入。
	args := append([]string{"build", "-y"}, targets...)
	return runXmake(root, args...)
}
