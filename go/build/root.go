package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func findRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for d := wd; ; {
		if isRepoRoot(d) {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", fmt.Errorf("找不到仓库根（向上没有同时具备 xmake.lua 和 go/build 的目录），请在仓库内执行")
		}
		d = parent
	}
}

func isRepoRoot(d string) bool {
	return exists(filepath.Join(d, "xmake.lua")) && exists(filepath.Join(d, "go", "build"))
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// 链接本身在不在，不跟随目标。目标目录还没装好时软链仍然算在。
func existsLink(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := out.ReadFrom(in); err != nil {
		return err
	}
	return out.Close()
}

func artifactPath(root, artifact string) string {
	return filepath.Join(root, "build", "windows", "x64", "release", artifact)
}
