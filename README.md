# 🎄 圣诞树 · 你的照片回忆

选择自己的照片，挂上发光粒子圣诞树。支持鼠标、触摸和摄像头手势。

![效果](docs/screenshot.png)

## 在线直接玩

**[打开圣诞树](https://robin-christmas-tree.tanhoop32.chatgpt.site)**

打开后点击「选择文件」或「选择文件夹」加载自己的照片。无需下载、安装软件或登录 GitHub。

照片只在你的浏览器中读取，不会上传到服务器；每个人各自选照片。刷新后需重新选择。
点击「开启手势」后才会申请摄像头权限和加载模型。鼠标、触摸和按钮也能操作。

## Windows 免安装版

**[下载 Windows 免安装 ZIP](https://robin-christmas-tree.tanhoop32.chatgpt.site/downloads/christmas-tree-windows.zip)**

1. 下载并**解压整个 ZIP**。
2. 双击 **启动圣诞树.exe**，浏览器会自动打开。
3. 点击「选择文件」或「选择文件夹」，加载自己的照片。

适用于 Windows 10 / 11，使用系统自带的 .NET Framework 4.x。**无需安装 Python、Node.js 或额外运行环境**。依赖与手势模型包含在包内，断网也能玩。启动窗口保持打开，关闭窗口即可退出。

也可下载本仓库 Code → Download ZIP，解压后运行根目录的「启动圣诞树.exe」，源码 ZIP 同样带启动器。

把照片放进解压目录下的 `images/` 后刷新，也能自动加载。支持 jpg、jpeg、png、webp、bmp、gif、jfif，文件名可以包含中文和空格。

## Mac 免安装版

**[下载 Mac 免安装 ZIP](https://robin-christmas-tree.tanhoop32.chatgpt.site/downloads/christmas-tree-macos.zip)**

解压整个 ZIP，双击「启动圣诞树.command」。浏览器会自动打开，点击「选择文件」或「选择文件夹」加载自己的照片。

支持 macOS 13 或以上，Apple 芯片和 Intel 通用，自动识别，不需要 Python 或额外运行环境。依赖与模型已包含，断网也能玩。玩完在启动的终端中按 Control+C，或关闭窗口并确认结束进程。

此版本未使用 Apple Developer ID 签名或公证，首次运行可能被 macOS 阻止。如果你确认下载来自本项目且信任其内容，可按 [Apple 官方说明](https://support.apple.com/102445) 在尝试打开后，到「系统设置 → 隐私与安全性」选择「仍要打开」。也可直接使用在线版。

Mac 专用 ZIP 保留了启动脚本和两个二进制文件的执行权限。GitHub 的 Code → Download ZIP 是源码包；Mac 免安装使用者请下载上面的专用 ZIP。

Linux 和手机用户可以使用在线版。

## 操作

| 操作 | 效果 |
|---|---|
| 鼠标左键拖动 / 单指拖动 | 旋转视角 |
| 滚轮 / 双指缩放 | 缩放，看照片时滚轮翻页 |
| 「圣诞树」 / 「散开」 | 聚拢成树 / 散开成星云 |
| 「聚焦」 / 捏合 | 放大一张照片 |
| 再次捏合 / 左右方向键 / 点左右半边 | 翻照片 |
| 握拳 / 张开手掌 | 聚拢 / 散开 |
| Esc | 退出照片聚焦 |
| H | 隐藏或显示操作界面 |

点击摄像头小窗的 × 可关闭摄像头并释放手势模型；再点击「开启手势」即可恢复。手势需要摄像头授权，以及 HTTPS 或本机地址。

## 开发与源码运行

这是纯静态网页，无需构建。Three.js、MediaPipe、模型和字体位于 `vendor/`，不依赖外部 CDN。

- Windows：直接运行「启动圣诞树.exe」。
- macOS / Linux 本地运行：安装 Python 3 后执行 `python3 serve.py`，或使用已有静态服务器。
- Mac 免安装启动器源码与打包工具位于 `launcher/macos/`，仅维护者重新编译时需要 Go；使用者不需要安装 Go。
- `serve.py` 支持同一 WiFi 下的手机访问。局域网 HTTP 地址下摄像头可能不可用，在线 HTTPS 地址可在授权后使用。
- `photos.json` 是静态站点空照片清单；本地启动器和 Python 服务会动态列出 `images/`。

修改启动器后，在 Windows 上执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File launcher/build-windows.ps1
```

Node.js 18 或以上可运行回归测试（普通用户不需要）：

```bash
node --test tests/*.test.cjs
```

维护者安装 Go 1.23 或以上后，可在 Windows、macOS 或 Linux 上交叉编译并生成保留 Mac 执行权限的通用 ZIP：

```bash
node launcher/macos/build.mjs
```

输出为 `release/christmas-tree-macos.zip`，自动包含 Apple 芯片和 Intel 两个启动器。发布包不含用户照片。Go 启动器单元测试可在 `launcher/macos/` 中用 `go test ./...` 运行。

测试覆盖拖拽、缩放、照片翻页、手势恢复、异步请求竞态和 Windows 启动器静态文件服务。启动器测试在 Windows 上运行。

## 目录

```
index.html                 圣诞树页面
启动圣诞树.exe              Windows 免安装启动器
launcher/                  启动器源码和编译脚本
vendor/                    Three.js、MediaPipe、模型、字体
images/                    放自己的照片
photos.json                静态站点空清单
serve.py                   可选 Python 本地服务
tests/                     回归测试
```

## 致谢与许可

基于 [Blue-berry1120/Christmas-luxury-tree](https://github.com/Blue-berry1120/Christmas-luxury-tree) 改造。原说明保留在 `ORIGINAL-README.md`。

[MIT](LICENSE)。
