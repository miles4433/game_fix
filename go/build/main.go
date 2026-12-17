package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	os.Exit(run())
}

func run() int {
	root, err := findRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if len(os.Args) < 2 {
		printHelp()
		return 0
	}

	switch os.Args[1] {
	case "help", "-h", "--help":
		printHelp()
		return 0
	case "pack":
		return cmdPack(root)
	case "list", "ls":
		printList()
		return 0
	}

	key := os.Args[1]
	g := gameByKey(key)
	if g == nil {
		fmt.Fprintf(os.Stderr, "未知命令或游戏 %q\n  命令: help, list, pack\n  游戏: %s\n", key, gameKeys())
		return 1
	}

	selected := g.Plugins
	if len(os.Args) > 2 {
		p := g.pluginByName(os.Args[2])
		if p == nil {
			var names []string
			for _, pl := range g.Plugins {
				names = append(names, pl.Dir)
			}
			fmt.Fprintf(os.Stderr, "未知插件 %q，%s 可选: %s\n", os.Args[2], key, strings.Join(names, ", "))
			return 1
		}
		selected = []Plugin{*p}
	}

	var targets []string
	for _, p := range selected {
		targets = append(targets, p.Target)
	}
	fmt.Printf("\n=== 编译 %s: %s\n", key, strings.Join(targets, " "))
	if err := xmakeConfigureRelease(root); err != nil {
		fmt.Printf("\n✗ 配置失败\n")
		return 1
	}
	if err := xmakeBuild(root, targets...); err != nil {
		fmt.Printf("\n✗ 编译失败: %s\n", strings.Join(targets, " "))
		return 1
	}

	deploy(root, g, selected)
	return 0
}

// 有 game_path 软链就把产物拷进去；没有就只编译，不报错。
func deploy(root string, g *Game, plugins []Plugin) {
	link := filepath.Join(root, g.Key, "game_path")
	if !existsLink(link) {
		fmt.Printf("\n无 %s/game_path 软链，仅编译不部署\n", g.Key)
		return
	}
	var done []string
	for _, p := range plugins {
		src := artifactPath(root, p.Artifact)
		if !exists(src) {
			fmt.Fprintf(os.Stderr, "找不到产物 %s，跳过部署\n", src)
			continue
		}
		dst := filepath.Join(link, p.Artifact)
		if err := copyFile(src, dst); err != nil {
			fmt.Fprintf(os.Stderr, "部署 %s 失败: %v\n", p.Artifact, err)
			continue
		}
		done = append(done, p.Artifact)
	}
	if len(done) > 0 {
		fmt.Printf("\n部署完成\n")
		for _, name := range done {
			fmt.Printf("  → %s\n", name)
		}
	}
}

func cmdPack(root string) int {
	var targets []string
	for _, g := range games {
		for _, p := range g.Plugins {
			targets = append(targets, p.Target)
		}
	}
	fmt.Printf("\n=== 编译全部: %s\n", strings.Join(targets, " "))
	if err := xmakeConfigureRelease(root); err != nil {
		fmt.Printf("\n✗ 配置失败\n")
		return 1
	}
	if err := xmakeBuild(root, targets...); err != nil {
		fmt.Printf("\n✗ 编译失败: %s\n", strings.Join(targets, " "))
		return 1
	}

	outDir := filepath.Join(root, "tmp", "dist")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// 清掉上次打包残留，避免旧包被误当成这次的产物上传
	_ = os.Remove(filepath.Join(outDir, "SHA256SUMS.txt"))
	oldZips, _ := filepath.Glob(filepath.Join(outDir, "*.zip"))
	for _, z := range oldZips {
		if err := os.Remove(z); err != nil {
			fmt.Fprintf(os.Stderr, "清理旧包 %s 失败: %v\n", z, err)
		}
	}

	var sums []string
	for _, g := range games {
		for _, p := range g.Plugins {
			src := artifactPath(root, p.Artifact)
			if !exists(src) {
				fmt.Fprintf(os.Stderr, "找不到产物 %s，跳过打包\n", src)
				continue
			}
			zipName := g.Key + "-" + p.Dir + ".zip"
			zipPath := filepath.Join(outDir, zipName)
			if err := zipOne(src, p.Artifact, zipPath); err != nil {
				fmt.Fprintf(os.Stderr, "打包 %s 失败: %v\n", zipName, err)
				continue
			}
			// 哈希放包外，和其他发布页附件并列，校验对象是压缩包本身
			sum, err := sha256File(zipPath)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			sums = append(sums, sum+"  "+zipName)
			fmt.Printf("已打包 %s\n", zipPath)
		}
	}
	if len(sums) == 0 {
		return 1
	}
	sumsPath := filepath.Join(outDir, "SHA256SUMS.txt")
	if err := os.WriteFile(sumsPath, []byte(strings.Join(sums, "\n")+"\n"), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("哈希清单 %s\n", sumsPath)
	return 0
}

func zipOne(src, arcName, dst string) error {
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
	zw := zip.NewWriter(out)
	w, err := zw.CreateHeader(&zip.FileHeader{Name: arcName, Method: zip.Deflate})
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, in); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return out.Close()
}

func sha256File(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func printHelp() {
	fmt.Println(`用法: go run ./go/build <命令或游戏> [插件]

命令:
  help           本说明
  list           列出游戏和插件
  pack           编译全部插件，打包成 zip 到 tmp/dist/，并生成 SHA256SUMS.txt（压缩包本身的哈希，和包并列发发布页）

编译:
  <游戏>         编该游戏全部插件；有 <游戏>/game_path 软链则自动部署进游戏目录，没有仅编译
  <游戏> <插件>  只编一个插件，部署规则同上`)
	fmt.Println("\n游戏：")
	printList()
}

func printList() {
	for _, g := range games {
		var names []string
		for _, p := range g.Plugins {
			names = append(names, p.Dir)
		}
		fmt.Printf("  %-12s exe=%s 插件: %s\n", g.Key, g.Exe, strings.Join(names, ", "))
	}
}
