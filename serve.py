# -*- coding: utf-8 -*-
"""
豪华圣诞树 · 本地预览服务器
- 静态文件服务（默认 127.0.0.1:8899）
- 额外提供 /photos.json，返回 images/ 目录下的图片清单
  （浏览器无法列目录，靠这个接口实现"丢图片进 images 就自动出现"）
"""
import http.server
import json
import os
import socket
import sys
import threading
import time
import webbrowser

ROOT = os.path.dirname(os.path.abspath(__file__))
PORT = 8899
IMG_EXT = {'.jpg', '.jpeg', '.png', '.webp', '.gif', '.bmp', '.jfif'}


class Handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=ROOT, **kwargs)

    def do_GET(self):
        path = self.path.split('?')[0]
        if path in ('/photos.json', '/api/photos.json'):
            img_dir = os.path.join(ROOT, 'images')
            photos = []
            if os.path.isdir(img_dir):
                names = [f for f in os.listdir(img_dir)
                         if not f.startswith('.')
                         and os.path.splitext(f)[1].lower() in IMG_EXT]
                names.sort(key=lambda s: (len(s), s.lower()))
                photos = ['images/' + n for n in names]
            body = json.dumps({'photos': photos}, ensure_ascii=False).encode('utf-8')
            self.send_response(200)
            self.send_header('Content-Type', 'application/json; charset=utf-8')
            self.send_header('Content-Length', str(len(body)))
            self.send_header('Cache-Control', 'no-store')
            self.end_headers()
            self.wfile.write(body)
            return
        super().do_GET()

    def end_headers(self):
        # 本地调试，禁用缓存，改完刷新就生效
        if not self.path.startswith('/photos.json'):
            self.send_header('Cache-Control', 'no-store')
        super().end_headers()

    def log_message(self, *args):
        pass


def port_in_use(port):
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.settimeout(0.3)
        return s.connect_ex(('127.0.0.1', port)) == 0


def lan_ip():
    """拿本机在局域网里的地址，手机用这个连"""
    try:
        s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        s.connect(('8.8.8.8', 80))
        ip = s.getsockname()[0]
        s.close()
        return ip
    except Exception:
        return None


def main():
    # 控制台编码兜底，避免中文提示在个别终端里抛异常
    try:
        sys.stdout.reconfigure(errors='replace', line_buffering=True)
    except Exception:
        pass

    port = PORT
    if port_in_use(port):
        # 端口被占（多半是上一次没关干净），换一个
        for p in range(port + 1, port + 30):
            if not port_in_use(p):
                port = p
                break

    url = f'http://127.0.0.1:{port}/index.html'
    # 绑 0.0.0.0：同一个 WiFi 下的手机也能打开
    httpd = http.server.ThreadingHTTPServer(('0.0.0.0', port), Handler)

    def open_browser():
        time.sleep(0.8)
        webbrowser.open(url)

    threading.Thread(target=open_browser, daemon=True).start()

    ip = lan_ip()
    print('   ================================')
    print('        豪华圣诞树 · 本地版')
    print('   ================================')
    print()
    print(f'   电脑打开: {url}')
    if ip:
        print(f'   手机打开: http://{ip}:{port}/index.html')
        print('             （手机和电脑要连同一个 WiFi）')
    print()
    print('   按 H 键 = 隐藏/显示按钮和摄像头小窗')
    print('   换照片: 把图片丢进 images 文件夹, 刷新页面即可')
    print()
    print('   手机上的操作: 单指拖动转视角, 双指捏合缩放')
    print('   注意: 手机走局域网访问时浏览器不给摄像头,')
    print('         所以手势用不了, 触摸和按钮都正常。')
    print()
    print('   --- 这个窗口不要关, 关了预览就停了 ---')
    print('   玩完直接关掉窗口 (或按 Ctrl+C)')
    print()
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        httpd.server_close()


if __name__ == '__main__':
    main()
