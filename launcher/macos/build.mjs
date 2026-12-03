// Maintainer tool only. End users download the ready-to-run ZIP.
import { spawnSync } from 'node:child_process';
import { mkdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const directory = path.dirname(fileURLToPath(import.meta.url));
const source = path.resolve(directory, '../..');
const binaries = path.join(source, 'release', 'mac-binaries');
const output = path.resolve(process.argv[2] || path.join(source, 'release', 'christmas-tree-macos.zip'));
const go = process.env.GO_EXECUTABLE || 'go';
const environment = { ...process.env, CGO_ENABLED: '0', GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' };
mkdirSync(binaries, { recursive: true });
const run = (args, env = environment) => {
    const result = spawnSync(go, args, { cwd: directory, env, stdio: 'inherit', windowsHide: true });
    if (result.error) throw result.error;
    if (result.status !== 0) throw new Error('Go command failed: ' + args.join(' '));
};
run(['test', './...']);
for (const arch of ['arm64', 'amd64']) {
    run(['build', '-trimpath', '-ldflags', '-s -w', '-o', path.join(binaries, 'christmas-tree-' + arch), '.'],
        { ...environment, GOOS: 'darwin', GOARCH: arch });
}
run(['run', 'package.go', '-source', source, '-arm64', path.join(binaries, 'christmas-tree-arm64'),
    '-amd64', path.join(binaries, 'christmas-tree-amd64'), '-output', output]);
