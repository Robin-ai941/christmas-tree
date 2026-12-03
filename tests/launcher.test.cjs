const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const http = require('node:http');
const { spawn } = require('node:child_process');
const { once } = require('node:events');

test('portable launcher serves modules, WASM, photos and rejects unrelated requests',
    { skip: process.platform !== 'win32', timeout: 15000 }, async t => {
    const root = await fs.mkdtemp(path.join(os.tmpdir(), 'christmas-launcher-'));
    const exe = path.join(root, 'ChristmasTree.exe');
    await fs.copyFile(path.join(__dirname, '..', '启动圣诞树.exe'), exe);
    await fs.mkdir(path.join(root, 'vendor'));
    await fs.mkdir(path.join(root, 'images'));
    await fs.writeFile(path.join(root, 'index.html'), '<title>Christmas Tree</title>');
    await fs.writeFile(path.join(root, 'vendor', 'probe.mjs'), 'export const ok = true;');
    await fs.writeFile(path.join(root, 'vendor', 'probe.wasm'), Buffer.from([0, 97, 115, 109]));
    const photoName = '我的照片 #1%.png';
    await fs.writeFile(path.join(root, 'images', photoName), 'test photo');
    await fs.writeFile(path.join(root, 'images', '说明.txt'), 'not a photo');
    const child = spawn(exe, ['--no-browser'], { windowsHide: true });
    t.after(async () => {
        if (child.exitCode === null) {
            const exit = once(child, 'exit');
            child.kill();
            await exit;
        }
        await fs.rm(root, { recursive: true, force: true });
    });
    const origin = await new Promise((resolve, reject) => {
        let output = '';
        child.stdout.setEncoding('utf8');
        child.stdout.on('data', text => {
            output += text;
            const match = output.match(/http:\/\/127\.0\.0\.1:\d+/);
            if (match) resolve(match[0]);
        });
        child.on('error', reject);
        child.on('exit', code => { if (!output.includes('http://')) reject(new Error('Launcher exited: ' + code)); });
    });
    function request(urlPath, options = {}) {
        return new Promise((resolve, reject) => {
            const base = new URL(origin);
            const req = http.request({ hostname: base.hostname, port: base.port,
                path: urlPath, ...options }, res => {
                const chunks = [];
                res.on('data', chunk => chunks.push(chunk));
                res.on('end', () => resolve({ status: res.statusCode, headers: res.headers,
                    body: Buffer.concat(chunks) }));
            });
            req.on('error', reject);
            req.end();
        });
    }
    const page = await request('/');
    assert.equal(page.status, 200);
    assert.match(page.body.toString(), /Christmas Tree/);
    assert.match((await request('/vendor/probe.mjs')).headers['content-type'], /javascript/);
    const wasm = await request('/vendor/probe.wasm');
    assert.equal(wasm.headers['content-type'], 'application/wasm');
    assert.deepEqual([...wasm.body], [0, 97, 115, 109]);
    const photos = JSON.parse((await request('/photos.json')).body);
    assert.deepEqual(photos.photos, ['images/' + photoName]);
    assert.equal((await request('/images/' + encodeURIComponent(photoName))).body.toString(), 'test photo');
    const head = await request('/vendor/probe.mjs', { method: 'HEAD' });
    assert.equal(head.status, 200);
    assert.equal(head.body.length, 0);
    assert.equal((await request('/%2e%2e/secret')).status, 403);
    assert.equal((await request('/launcher/ChristmasTree.cs')).status, 404);
    assert.equal((await request('/index.html', { method: 'POST' })).status, 405);
    assert.equal((await request('/index.html', { headers: { Host: 'other.example' } })).status, 403);
    assert.equal((await request('/images/' + encodeURIComponent(photoName),
        { headers: { 'Sec-Fetch-Site': 'cross-site' } })).status, 403);
    assert.equal((await request('/vendor/missing.js')).status, 404);
});
