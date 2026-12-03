# 🎄 豪华圣诞树 · Luxury Christmas Tree

一棵由 **5500 个绿色光粒子** 组成的圣诞树，可以用摄像头隔空控制，还能把你的照片挂上去。

![效果](docs/screenshot.png)

## ✨ 有什么

- **光粒子树**：5500 个发光绿点聚成树形，每个点独立闪烁；外圈亮、里圈暗，有体积感
- **开场动画**：先是一团光，停一下，然后从下往上长成一棵树
- **隔空控制**（需要摄像头）：
  - ✊ 握拳 → 粒子聚拢成树
  - 🖐 张开手掌 → 树炸开成星云
  - 🤏 拇指食指捏合 → 一张照片飞到眼前放大，松开手不会消失，再捏一次换下一张
- **挂载回忆**：照片自动变成金框拍立得，沿树身螺旋分布
- **完全离线**：依赖全部在 `vendor/` 里，不连任何 CDN，断网也能跑

## 🚀 怎么用

### 方式一：双击启动（推荐）

| 系统 | 双击这个文件 |
|---|---|
| Windows | `start-windows.bat` |
| macOS / Linux | `start-mac-linux.command` |

脚本会自动起一个本地服务并打开浏览器。**那个黑窗口别关**，关了页面就停了。

> 为什么不能直接双击 `index.html`？
> 浏览器出于安全策略，不允许 `file://` 页面加载 ES 模块，所以必须走一个本地服务器。脚本就是帮你干这个的，用的是 Python 自带的 `http.server`，不用装任何东西（macOS 和 Linux 自带 Python 3，Windows 如果没有，去 [python.org](https://www.python.org/downloads/) 装一个，勾选 Add to PATH）。

### 方式二：命令行

```bash
python serve.py
```

然后打开 http://127.0.0.1:8899/index.html

### 方式三：任何静态服务器

这是个纯静态项目，用 `npx serve`、VS Code 的 Live Server、nginx 都行，指向项目根目录即可。

## 🖼️ 换成自己的照片

把图片丢进 `images/` 文件夹，刷新页面就行。**不用改名，不用管顺序。**

- 支持 jpg / jpeg / png / webp / bmp / gif
- 建议 3～12 张，方图或竖图效果最好
- 用 `serve.py` 启动时会自动读取目录；用别的服务器时，点页面上的「选择文件夹」按钮也能加载

## 📱 手机上

1. 电脑启动后，窗口里会打印一个局域网地址，比如 `http://192.168.1.5:8899/index.html`
2. 手机连**同一个 WiFi**，浏览器打开这个地址
3. 单指拖动转视角，双指捏合缩放，点屏幕左右半边翻照片

**注意**：浏览器只在 HTTPS 或本机地址下才给摄像头权限。手机通过局域网 IP 访问是 HTTP，所以**手机上手势用不了**，但触摸操作、按钮、换照片都正常。

想要手机上也能用手势，请部署到 GitHub Pages 这类 HTTPS 环境（下面有说明）。

## 🎮 键盘和鼠标

| 操作 | 效果 |
|---|---|
| `H` | 隐藏/显示所有按钮和摄像头小窗（录屏用） |
| `←` `→` | 翻照片 |
| `Esc` | 从看照片退回圣诞树 |
| 左键拖拽 | 转视角 |
| 滚轮 | 树形/散开时缩放，看照片时翻页 |
| 点左右半边 | 翻照片（看照片状态下） |

点击摄像头小窗的 `×` 会关闭摄像头并释放手势模型；点击「重试摄像头」会重新开启摄像头和手势识别。

## 🌐 部署到 GitHub Pages（可选）

这样别人点链接就能玩，手机也能用手势（Pages 是 HTTPS）。

1. 把仓库推送到 GitHub
2. 仓库 → Settings → Pages
3. Source 选 `Deploy from a branch`，分支选 `main`，目录选 `/ (root)`
4. 等一分钟，访问 `https://<你的用户名>.github.io/<仓库名>/`

仓库里已经放好了 `.nojekyll`，不用额外配置。

> Pages 上没有 `photos.json` 接口，所以照片要用页面上的「选择文件夹」按钮加载，不能用丢文件的方式。

## 🛠️ 技术栈

- **Three.js 0.160** — 3D 渲染、后期泛光（UnrealBloomPass）
- **MediaPipe Tasks Vision 0.10.3** — 手部关键点识别（CPU 推理）
- **原生 ES Module**，无构建步骤，无框架

树的粒子用 `THREE.Points` + 自定义 ShaderMaterial 绘制，5500 个点只有 1 次 draw call。

开发时可用 Node.js 18 或以上版本运行交互回归测试：`node --test tests/interaction.test.cjs`。测试不需要摄像头或额外依赖。

## 📁 目录结构

```
.
├── index.html              主页面（全部逻辑在这一个文件里）
├── serve.py                本地服务器（附带照片目录清单接口）
├── start-windows.bat       Windows 启动脚本
├── start-mac-linux.command macOS / Linux 启动脚本
├── images/                 放你的照片
├── vendor/                 依赖（three.js / MediaPipe / 字体）
└── docs/screenshot.png     截图
```

## 🙏 致谢

基于 [Blue-berry1120/Christmas-luxury-tree](https://github.com/Blue-berry1120/Christmas-luxury-tree) 改造。

原项目依赖的 CDN 和 Google 模型服务器在国内不好访问，这个版本把依赖全部本地化了，并且重做了树体、手势判定和照片交互。

## 📄 许可

[MIT](LICENSE)
