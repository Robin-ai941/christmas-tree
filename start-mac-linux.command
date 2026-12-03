#!/bin/bash
# 豪华圣诞树 · 本地启动（macOS / Linux）
cd "$(dirname "$0")" || exit 1

echo ""
echo "   ================================"
echo "        豪华圣诞树 · 本地版"
echo "   ================================"
echo ""

if command -v python3 >/dev/null 2>&1; then
    exec python3 serve.py
elif command -v python >/dev/null 2>&1; then
    exec python serve.py
else
    echo "   没找到 Python。"
    echo ""
    echo "   macOS: 终端里运行  xcode-select --install"
    echo "   Ubuntu/Debian:  sudo apt install python3"
    echo ""
    echo "   或者用任何静态服务器指向当前目录，例如:"
    echo "     npx serve ."
    echo ""
    read -n 1 -s -r -p "   按任意键关闭..."
fi
