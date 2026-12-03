package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	noBrowser := flag.Bool("no-browser", false, "do not open a browser (for automated checks)")
	rootFlag := flag.String("root", "", "optional asset directory")
	flag.Parse()
	root, err := assetRoot(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, "无法启动本机预览：", err)
		os.Exit(1)
	}
	origin := "http://" + listener.Addr().String()
	server := &http.Server{
		Handler:           handler(root, listener.Addr().String()),
		ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second,
		IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384,
	}
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)
	go func() {
		<-interrupt
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	fmt.Printf("圣诞树已启动，无需安装 Python。\n\n浏览器地址：%s/index.html\n", origin)
	fmt.Println("点击“选择文件”或“选择文件夹”加载自己的照片。照片只在本机读取。")
	fmt.Println("请保持此终端窗口打开；玩完按 Control+C，或关闭此窗口并确认结束进程。")
	if !*noBrowser {
		command := "open"
		args := []string{origin + "/index.html"}
		switch runtime.GOOS {
		case "windows":
			command, args = "rundll32", append([]string{"url.dll,FileProtocolHandler"}, args...)
		case "linux":
			command = "xdg-open"
		}
		if err := exec.Command(command, args...).Run(); err != nil {
			fmt.Println("自动打开浏览器失败，请复制上方地址到浏览器。")
		}
	}
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, "预览服务已退出：", err)
		os.Exit(1)
	}
}

func assetRoot(explicit string) (string, error) {
	root := explicit
	if root == "" {
		executable, err := os.Executable()
		if err != nil {
			return "", err
		}
		root = filepath.Dir(executable)
		if filepath.Base(root) == ".launcher" {
			root = filepath.Dir(root)
		}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	for _, name := range []string{"index.html", "vendor"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			return "", fmt.Errorf("请先解压整个压缩包，让启动程序、index.html 和 vendor 保持在同一目录：%w", err)
		}
	}
	return root, nil
}

func handler(root, expectedHost string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != expectedHost || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		p := r.URL.Path
		if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "\\:\x00") {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		for _, part := range strings.Split(p, "/") {
			if strings.HasPrefix(part, ".") {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}
		if p == "/photos.json" || p == "/api/photos.json" {
			body, err := photoManifest(root)
			if err != nil {
				http.Error(w, "Cannot read images", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			if r.Method != http.MethodHead {
				_, _ = w.Write(body)
			}
			return
		}
		if p == "/" {
			p = "/index.html"
		}
		if p != "/index.html" && p != "/LICENSE" && !strings.HasPrefix(p, "/vendor/") && !strings.HasPrefix(p, "/images/") {
			http.NotFound(w, r)
			return
		}
		filename, ok := safeFile(root, strings.TrimPrefix(p, "/"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		switch strings.ToLower(filepath.Ext(filename)) {
		case ".mjs", ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case ".wasm":
			w.Header().Set("Content-Type", "application/wasm")
		case ".task":
			w.Header().Set("Content-Type", "application/octet-stream")
		case ".woff2":
			w.Header().Set("Content-Type", "font/woff2")
		}
		http.ServeFile(w, r, filename)
	})
}

func safeFile(root, relative string) (string, bool) {
	current := root
	for _, part := range strings.Split(relative, "/") {
		if part == "" || part == "." || part == ".." {
			return "", false
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return "", false
		}
	}
	info, err := os.Stat(current)
	return current, err == nil && !info.IsDir()
}

func photoManifest(root string) ([]byte, error) {
	photos := []string{}
	imageDir := filepath.Join(root, "images")
	info, err := os.Lstat(imageDir)
	if errors.Is(err, os.ErrNotExist) {
		return json.Marshal(map[string][]string{"photos": photos})
	}
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("invalid images directory")
	}
	entries, err := os.ReadDir(imageDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".jfif":
			photos = append(photos, "images/"+entry.Name())
		}
	}
	sort.Slice(photos, func(i, j int) bool {
		if len(photos[i]) != len(photos[j]) {
			return len(photos[i]) < len(photos[j])
		}
		return strings.ToLower(photos[i]) < strings.ToLower(photos[j])
	})
	return json.Marshal(map[string][]string{"photos": photos})
}
