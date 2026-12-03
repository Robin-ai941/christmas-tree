//go:build ignore

// Build the portable Mac ZIP with Unix executable permissions preserved.
package main

import (
	"archive/zip"
	"debug/macho"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	source := flag.String("source", "../..", "project source directory")
	arm := flag.String("arm64", "", "Apple Silicon launcher")
	intel := flag.String("amd64", "", "Intel launcher")
	output := flag.String("output", "christmas-tree-macos.zip", "output ZIP")
	flag.Parse()
	if err := buildPackage(*source, *arm, *intel, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Created", *output)
}

func buildPackage(source, arm, intel, output string) (result error) {
	for _, entry := range []struct{ path string; cpu macho.Cpu }{{arm, macho.CpuArm64}, {intel, macho.CpuAmd64}} {
		binary, err := macho.Open(entry.path)
		if err != nil { return fmt.Errorf("invalid Mac executable: %w", err) }
		cpu := binary.Cpu
		_ = binary.Close()
		if cpu != entry.cpu { return fmt.Errorf("unexpected CPU in %s", entry.path) }
	}
	if err := os.MkdirAll(filepath.Dir(output), 0755); err != nil { return err }
	file, err := os.Create(output)
	if err != nil { return err }
	defer func() { if err := file.Close(); result == nil { result = err } }()
	w := zip.NewWriter(file)
	defer func() { if err := w.Close(); result == nil { result = err } }()
	addReader := func(name string, mode os.FileMode, reader io.Reader) error {
		header := &zip.FileHeader{Name: "ChristmasTree/" + name, Method: zip.Deflate}
		header.SetMode(mode)
		entry, err := w.CreateHeader(header)
		if err != nil { return err }
		_, err = io.Copy(entry, reader)
		return err
	}
	addFile := func(name, src string, mode os.FileMode) error {
		f, err := os.Open(src)
		if err != nil { return err }
		defer f.Close()
		return addReader(name, mode, f)
	}
	for _, name := range []string{"index.html", "photos.json", "LICENSE"} {
		if err := addFile(name, filepath.Join(source, name), 0644); err != nil { return err }
	}
	if err := filepath.WalkDir(filepath.Join(source, "vendor"), func(path string, d os.DirEntry, err error) error {
		if err != nil { return err }
		if d.IsDir() { return nil }
		if d.Type()&os.ModeSymlink != 0 { return fmt.Errorf("vendor must not contain symlinks") }
		rel, err := filepath.Rel(source, path)
		if err != nil { return err }
		return addFile(filepath.ToSlash(rel), path, 0644)
	}); err != nil { return err }
	if err := addFile(".launcher/christmas-tree-arm64", arm, 0755); err != nil { return err }
	if err := addFile(".launcher/christmas-tree-amd64", intel, 0755); err != nil { return err }
	command := "#!/bin/bash\nset -e\ncd \"$(dirname \"$0\")\"\ncase \"$(uname -m)\" in\n  arm64) arch=arm64 ;;\n  x86_64) arch=amd64 ;;\n  *) echo '此版本仅支持 Apple 芯片或 Intel Mac。'; read -r; exit 1 ;;\nesac\nexec \"./.launcher/christmas-tree-$arch\"\n"
	if err := addReader("启动圣诞树.command", 0755, strings.NewReader(command)); err != nil { return err }
	if err := addReader("images/放照片说明.txt", 0644, strings.NewReader("把照片放进此文件夹，再刷新网页即可自动加载。也可直接使用页面中的选择照片按钮。\n")); err != nil { return err }
	usage := "圣诞树 · Mac 免安装版\n\n支持 macOS 13 或以上，Apple 芯片和 Intel 通用，自动识别。无需 Python。\n\n1. 解压整个 ZIP。\n2. 双击“启动圣诞树.command”。终端窗口会启动本机服务并打开浏览器。\n3. 点击“选择文件”或“选择文件夹”加载自己的照片。照片只在本机读取。\n\n终端窗口保持打开；玩完按 Control+C，或关闭终端窗口并确认结束进程。\n摄像头为可选功能，点击“开启手势”后授权即可。\n\n此版本未使用 Apple Developer ID 签名或公证。macOS 首次打开可能阻止运行。\n如你确认此包来自本项目且信任其内容，可按 Apple 官方说明，在尝试打开后到“系统设置 → 隐私与安全性”选择“仍要打开”。\n官方说明：https://support.apple.com/102445\n也可以直接使用在线版，无需运行本地程序：\nhttps://robin-christmas-tree.tanhoop32.chatgpt.site\n\n源代码：https://github.com/Robin-ai941/christmas-tree\n"
	return addReader("使用说明.txt", 0644, strings.NewReader(usage))
}
