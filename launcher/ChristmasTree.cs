using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Linq;
using System.Net;
using System.Net.Sockets;
using System.Text;
using System.Threading;

// Windows 10/11 include .NET Framework 4.x. No Python or installation required.
internal static class ChristmasTree
{
    private static readonly string Root = AppDomain.CurrentDomain.BaseDirectory;
    private static readonly HashSet<string> ImageTypes = new HashSet<string>(
        new[] { ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".jfif" },
        StringComparer.OrdinalIgnoreCase);
    private static readonly SemaphoreSlim Slots = new SemaphoreSlim(24);
    private static volatile bool Running = true;

    private static int Main(string[] args)
    {
        Console.OutputEncoding = new UTF8Encoding(false);
        Console.Title = "圣诞树 · 关闭此窗口即可退出";
        if (!File.Exists(Path.Combine(Root, "index.html")) || !Directory.Exists(Path.Combine(Root, "vendor")))
        {
            Console.WriteLine("请先解压整个压缩包，再双击启动程序。\n请让启动程序与 index.html、vendor 文件夹放在一起。");
            if (!args.Contains("--no-browser")) Console.ReadKey(true);
            return 1;
        }

        TcpListener listener = new TcpListener(IPAddress.Loopback, 0);
        try
        {
            listener.Start(32);
            int port = ((IPEndPoint)listener.LocalEndpoint).Port;
            string origin = "http://127.0.0.1:" + port;
            Console.WriteLine("圣诞树已启动，无需安装 Python。\n");
            Console.WriteLine("浏览器地址：" + origin + "/index.html");
            Console.WriteLine("点击“选择文件”或“选择文件夹”加载自己的照片。");
            Console.WriteLine("也可以将照片放进 images 文件夹，刷新页面。\n");
            Console.WriteLine("照片只在本机使用，不会上传。\n关闭此窗口即可退出。");
            Console.CancelKeyPress += delegate(object sender, ConsoleCancelEventArgs e)
            {
                e.Cancel = true;
                Running = false;
                listener.Stop();
            };
            if (!args.Contains("--no-browser"))
            {
                try { Process.Start(new ProcessStartInfo(origin + "/index.html") { UseShellExecute = true }); }
                catch { Console.WriteLine("自动打开浏览器失败，请复制上方地址到浏览器。"); }
            }
            while (Running)
            {
                TcpClient client;
                try { client = listener.AcceptTcpClient(); }
                catch (SocketException) { if (!Running) break; throw; }
                if (!Slots.Wait(0)) { client.Close(); continue; }
                ThreadPool.QueueUserWorkItem(delegate
                {
                    try { Serve(client, origin); }
                    catch (IOException) { }
                    catch (SocketException) { }
                    catch (UnauthorizedAccessException) { }
                    finally { client.Close(); Slots.Release(); }
                });
            }
            return 0;
        }
        catch (Exception e)
        {
            Console.WriteLine("启动失败：" + e.Message);
            if (!args.Contains("--no-browser")) Console.ReadKey(true);
            return 1;
        }
        finally { listener.Stop(); }
    }

    private static void Serve(TcpClient client, string origin)
    {
        client.ReceiveTimeout = 5000;
        client.SendTimeout = 15000;
        using (NetworkStream stream = client.GetStream())
        using (StreamReader reader = new StreamReader(stream, Encoding.ASCII, false, 1024, true))
        {
            string requestLine = ReadLine(reader, 4096);
            if (requestLine == null) return;
            string[] request = requestLine.Split(' ');
            if (request.Length != 3) { Reply(stream, 400, "Bad Request", null); return; }
            string host = null, fetchSite = null;
            int headerBytes = requestLine.Length;
            while (true)
            {
                string line = ReadLine(reader, 4096);
                if (line == null) { Reply(stream, 400, "Bad Request", null); return; }
                headerBytes += line.Length;
                if (headerBytes > 16384) { Reply(stream, 431, "Request Header Fields Too Large", null); return; }
                if (line.Length == 0) break;
                int colon = line.IndexOf(':');
                if (colon <= 0) { Reply(stream, 400, "Bad Request", null); return; }
                string key = line.Substring(0, colon).Trim();
                string value = line.Substring(colon + 1).Trim();
                if (key.Equals("Host", StringComparison.OrdinalIgnoreCase)) host = value;
                if (key.Equals("Sec-Fetch-Site", StringComparison.OrdinalIgnoreCase)) fetchSite = value;
            }
            // Restrict local files to this loopback origin (including DNS rebinding protection).
            if (!string.Equals(host, new Uri(origin).Authority, StringComparison.OrdinalIgnoreCase)
                || string.Equals(fetchSite, "cross-site", StringComparison.OrdinalIgnoreCase))
            { Reply(stream, 403, "Forbidden", null); return; }
            bool head = request[0] == "HEAD";
            if (request[0] != "GET" && !head) { Reply(stream, 405, "Method Not Allowed", null); return; }
            string urlPath;
            try { urlPath = Uri.UnescapeDataString(request[1].Split('?')[0]); }
            catch (UriFormatException) { Reply(stream, 400, "Bad Request", null); return; }
            if (!urlPath.StartsWith("/") || urlPath.Contains("\\") || urlPath.Contains(":"))
            { Reply(stream, 403, "Forbidden", null); return; }
            string[] parts = urlPath.Split('/');
            if (parts.Any(p => p == "." || p == ".." || p.StartsWith(".")))
            { Reply(stream, 403, "Forbidden", null); return; }
            if (urlPath == "/photos.json" || urlPath == "/api/photos.json")
            {
                string images = Path.Combine(Root, "images");
                string[] files = Directory.Exists(images) ? Directory.GetFiles(images) : new string[0];
                IEnumerable<string> photos = files
                    .Where(f => ImageTypes.Contains(Path.GetExtension(f)) && !Path.GetFileName(f).StartsWith("."))
                    .OrderBy(f => Path.GetFileName(f).Length).ThenBy(f => Path.GetFileName(f), StringComparer.OrdinalIgnoreCase)
                    .Select(f => JsonString("images/" + Path.GetFileName(f)));
                byte[] body = Encoding.UTF8.GetBytes("{\"photos\":[" + string.Join(",", photos) + "]}");
                Reply(stream, 200, "OK", body, "application/json; charset=utf-8", head);
                return;
            }
            if (urlPath == "/") urlPath = "/index.html";
            // Serve only application assets, not launcher source, metadata, or executables.
            if (urlPath != "/index.html" && urlPath != "/LICENSE"
                && !urlPath.StartsWith("/vendor/", StringComparison.Ordinal)
                && !urlPath.StartsWith("/images/", StringComparison.Ordinal))
            { Reply(stream, 404, "Not Found", null); return; }
            string fullPath;
            try { fullPath = Path.GetFullPath(Path.Combine(Root, urlPath.TrimStart('/').Replace('/', Path.DirectorySeparatorChar))); }
            catch (ArgumentException) { Reply(stream, 400, "Bad Request", null); return; }
            if (!fullPath.StartsWith(Root, StringComparison.OrdinalIgnoreCase) || !File.Exists(fullPath))
            { Reply(stream, 404, "Not Found", null); return; }
            // Do not follow junctions or symbolic links out of the package directory.
            for (string p = fullPath; p != null && p.Length >= Root.TrimEnd(Path.DirectorySeparatorChar).Length; p = Path.GetDirectoryName(p))
            {
                if ((File.GetAttributes(p) & FileAttributes.ReparsePoint) != 0)
                { Reply(stream, 403, "Forbidden", null); return; }
                if (p.TrimEnd(Path.DirectorySeparatorChar).Equals(Root.TrimEnd(Path.DirectorySeparatorChar), StringComparison.OrdinalIgnoreCase)) break;
            }
            using (FileStream file = File.OpenRead(fullPath))
            {
                Headers(stream, 200, "OK", ContentType(fullPath), file.Length);
                if (!head) file.CopyTo(stream);
            }
        }
    }

    private static string ReadLine(StreamReader reader, int limit)
    {
        StringBuilder line = new StringBuilder();
        while (line.Length <= limit)
        {
            int c = reader.Read();
            if (c < 0) return null;
            if (c == '\n') return line.ToString().TrimEnd('\r');
            line.Append((char)c);
        }
        throw new IOException("Request line too long");
    }

    private static string JsonString(string value)
    {
        StringBuilder json = new StringBuilder("\"");
        foreach (char c in value)
        {
            if (c == '"' || c == '\\') json.Append('\\').Append(c);
            else if (c < 32) json.Append("\\u").Append(((int)c).ToString("x4"));
            else json.Append(c);
        }
        return json.Append('"').ToString();
    }

    private static string ContentType(string path)
    {
        switch (Path.GetExtension(path).ToLowerInvariant())
        {
            case ".html": return "text/html; charset=utf-8";
            case ".js": case ".mjs": return "text/javascript; charset=utf-8";
            case ".wasm": return "application/wasm";
            case ".woff2": return "font/woff2";
            case ".png": return "image/png";
            case ".jpg": case ".jpeg": case ".jfif": return "image/jpeg";
            case ".gif": return "image/gif";
            case ".webp": return "image/webp";
            case ".bmp": return "image/bmp";
            case ".txt": return "text/plain; charset=utf-8";
            default: return "application/octet-stream";
        }
    }

    private static void Reply(Stream stream, int code, string reason, byte[] body,
        string type = "text/plain; charset=utf-8", bool head = false)
    {
        body = body ?? Encoding.UTF8.GetBytes(reason);
        Headers(stream, code, reason, type, body.Length);
        if (!head) stream.Write(body, 0, body.Length);
    }

    private static void Headers(Stream stream, int code, string reason, string type, long length)
    {
        byte[] header = Encoding.ASCII.GetBytes("HTTP/1.1 " + code + " " + reason + "\r\n"
            + "Content-Type: " + type + "\r\nContent-Length: " + length + "\r\n"
            + "Connection: close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\n\r\n");
        stream.Write(header, 0, header.Length);
    }
}
