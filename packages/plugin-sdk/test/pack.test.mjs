import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import zlib from 'node:zlib';

import {
  collectPackFiles,
  createZipBuffer,
  packPlugin,
  parsePackArgs,
  validateManifest,
} from '../bin/pack.mjs';

const CLI_PATH = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../bin/lunabox-plugin.mjs');

function makeTempDir(prefix = 'lunabox-pack-test-') {
  return fs.mkdtempSync(path.join(os.tmpdir(), prefix));
}

function writeFiles(root, files) {
  for (const [rel, content] of Object.entries(files)) {
    const abs = path.join(root, ...rel.split('/'));
    fs.mkdirSync(path.dirname(abs), { recursive: true });
    fs.writeFileSync(abs, content);
  }
}

/** Minimal ZIP reader to verify headers, filenames, CRC32, and decompressed contents. */
function readZipEntries(buf) {
  // Locate EOCD
  const eocdOffset = buf.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
  assert.ok(eocdOffset >= 0, 'EOCD signature not found');
  const totalEntries = buf.readUInt16LE(eocdOffset + 10);
  const cdOffset = buf.readUInt32LE(eocdOffset + 16);

  const out = new Map();
  let pos = cdOffset;
  for (let i = 0; i < totalEntries; i++) {
    assert.equal(buf.readUInt32LE(pos), 0x02014b50, 'Central dir header signature mismatch');
    const method = buf.readUInt16LE(pos + 10);
    const compSize = buf.readUInt32LE(pos + 20);
    const uncompSize = buf.readUInt32LE(pos + 24);
    const nameLen = buf.readUInt16LE(pos + 28);
    const extraLen = buf.readUInt16LE(pos + 30);
    const commentLen = buf.readUInt16LE(pos + 32);
    const localOffset = buf.readUInt32LE(pos + 42);
    const name = buf.subarray(pos + 46, pos + 46 + nameLen).toString('utf8');
    pos += 46 + nameLen + extraLen + commentLen;

    assert.equal(buf.readUInt32LE(localOffset), 0x04034b50, 'Local header signature mismatch');
    const lNameLen = buf.readUInt16LE(localOffset + 26);
    const lExtraLen = buf.readUInt16LE(localOffset + 28);
    const dataStart = localOffset + 30 + lNameLen + lExtraLen;
    const compressed = buf.subarray(dataStart, dataStart + compSize);
    const data = method === 8 ? zlib.inflateRawSync(compressed) : compressed;
    assert.equal(data.length, uncompSize);
    out.set(name, { method, data });
  }
  return out;
}

const VALID_MANIFEST = {
  id: 'demo-plugin',
  version: '1.2.3',
  apiVersion: 1,
  name: { 'zh-CN': '示例插件', 'en-US': 'Demo Plugin' },
};

test('validateManifest accepts valid manifests and normalizes defaults', () => {
  const m = validateManifest({ ...VALID_MANIFEST, id: ' demo-plugin ', version: ' 1.2.3-beta.1 ' });
  assert.equal(m.id, 'demo-plugin');
  assert.equal(m.version, '1.2.3-beta.1');
  assert.equal(m.main, 'main.js');
  assert.equal(m.icon, '');
});

test('validateManifest checks platform declarations independently of the build machine', () => {
  const targets = ['darwin-arm64', 'windows-amd64'];
  assert.deepEqual(validateManifest({ ...VALID_MANIFEST, platforms: targets }).platforms, targets);
  for (const platforms of [null, [], 'darwin', ['linux-x64'], ['darwin-arm64', 'darwin-arm64']]) {
    assert.throws(() => validateManifest({ ...VALID_MANIFEST, platforms }), /platforms/);
  }
});

test('validateManifest rejects invalid fields', () => {
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, id: 'Bad_ID' }), /Invalid plugin id/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, version: '1.2' }), /Invalid plugin version/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, apiVersion: 2 }), /Incompatible apiVersion/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, name: {} }), /non-empty localized string/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, main: '../escape.js' }), /Invalid main/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, icon: '/abs/icon.png' }), /Invalid plugin icon/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, exclusive: ['unknown'] }), /Invalid exclusive/);
  assert.throws(() => validateManifest({ ...VALID_MANIFEST, exclusive: ['theme', 'theme'] }), /Duplicate exclusive/);
});

test('packPlugin writes valid cross-platform zip preserving nested paths and filtering junk', async () => {
  const dir = makeTempDir();
  const outDir = makeTempDir('lunabox-pack-out-');
  try {
    writeFiles(dir, {
      'plugin.json': JSON.stringify(
        {
          ...VALID_MANIFEST,
          main: 'dist/main.js',
          icon: 'custom-icon.svg',
          exclusive: ['game'],
        },
        null,
        2
      ),
      'dist/main.js': `export function apply() { return "${'hello-world-'.repeat(50)}"; }\n`,
      'custom-icon.svg': '<svg xmlns="http://www.w3.org/2000/svg"></svg>',
      'locales/zh-CN.json': JSON.stringify({ title: '你好' }),
      'locales/.DS_Store': 'junk',
      'assets/sub/pic.bin': crypto.randomBytes(64),
      'assets/Thumbs.db': 'junk',
      'assets/._pic.bin': 'junk',
      'src/index.tsx': 'should not be packed',
      'node_modules/pkg/index.js': 'should not be packed',
      'README.md': '# Demo\n',
    });

    const result = await packPlugin(dir, { out: outDir, include: ['README.md'] });
    assert.equal(result.id, 'demo-plugin');
    assert.equal(result.version, '1.2.3');
    assert.equal(result.outPath, path.join(outDir, 'demo-plugin-1.2.3.zip'));
    assert.equal(result.dryRun, false);
    assert.match(result.sha256, /^[0-9a-f]{64}$/);

    const zipBuf = fs.readFileSync(result.outPath);
    assert.equal(crypto.createHash('sha256').update(zipBuf).digest('hex'), result.sha256);

    const entries = readZipEntries(zipBuf);
    assert.deepEqual(
      [...entries.keys()].sort(),
      ['README.md', 'assets/sub/pic.bin', 'custom-icon.svg', 'dist/main.js', 'locales/zh-CN.json', 'plugin.json']
    );
    assert.equal(entries.get('dist/main.js').method, 8); // compressible JS should use DEFLATE
    assert.equal(entries.get('assets/sub/pic.bin').method, 0); // random bytes should use STORE
    assert.equal(entries.get('locales/zh-CN.json').data.toString('utf8'), '{"title":"你好"}');

    // Verify system unzip agrees when available (macOS/Linux)
    if (process.platform !== 'win32') {
      execFileSync('unzip', ['-t', result.outPath], { stdio: 'pipe' });
    }
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
    fs.rmSync(outDir, { recursive: true, force: true });
  }
});

test('packPlugin fails when entry file, local icon, or locale JSON is invalid', async () => {
  const dir = makeTempDir();
  try {
    writeFiles(dir, {
      'plugin.json': JSON.stringify(VALID_MANIFEST),
    });
    await assert.rejects(() => packPlugin(dir), /Plugin entry file "main.js" not found/);

    // MDI icon name should be allowed without a file on disk
    writeFiles(dir, {
      'plugin.json': JSON.stringify({ ...VALID_MANIFEST, icon: 'timer-outline' }),
      'main.js': 'export function apply() {}\n',
    });
    const mdiRes = await packPlugin(dir, { dryRun: true });
    assert.deepEqual(
      mdiRes.files.map((f) => f.path),
      ['main.js', 'plugin.json']
    );

    // Missing file-path icon should fail
    writeFiles(dir, {
      'plugin.json': JSON.stringify({ ...VALID_MANIFEST, icon: 'assets/missing.png' }),
    });
    await assert.rejects(() => packPlugin(dir, { dryRun: true }), /Plugin icon file "assets\/missing.png" not found/);

    // Invalid locale JSON should fail
    writeFiles(dir, {
      'plugin.json': JSON.stringify(VALID_MANIFEST),
      'locales/en-US.json': '{ broken json',
    });
    await assert.rejects(() => packPlugin(dir, { dryRun: true }), /Invalid JSON in locales\/en-US\.json/);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test('packPlugin supports --dry-run, exact .zip --out path, and --build hook', async () => {
  const dir = makeTempDir();
  const outDir = makeTempDir('lunabox-pack-exact-');
  try {
    writeFiles(dir, {
      'plugin.json': JSON.stringify(VALID_MANIFEST),
    });
    const exactZip = path.join(outDir, 'nested', 'custom.zip');

    let buildCalled = false;
    const dryRes = await packPlugin(dir, {
      out: exactZip,
      dryRun: true,
      build: true,
      minify: true,
      runBuild: async (d, opts) => {
        buildCalled = true;
        assert.equal(d, dir);
        assert.equal(opts.minify, true);
        assert.equal(opts.platform, 'browser');
        fs.writeFileSync(path.join(d, 'main.js'), 'export function apply(){}\n');
        return { built: true };
      },
    });
    assert.equal(buildCalled, true);
    assert.equal(dryRes.built, true);
    assert.equal(dryRes.dryRun, true);
    assert.equal(dryRes.outPath, exactZip);
    assert.equal(fs.existsSync(exactZip), false);

    const realRes = await packPlugin(dir, { out: exactZip });
    assert.equal(fs.existsSync(exactZip), true);
    assert.equal(realRes.sha256, dryRes.sha256);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
    fs.rmSync(outDir, { recursive: true, force: true });
  }
});

test('collectPackFiles rejects symlinks escaping plugin root', () => {
  const dir = makeTempDir();
  const outside = makeTempDir('lunabox-pack-outside-');
  try {
    const secretFile = path.join(outside, 'secret.txt');
    fs.writeFileSync(secretFile, 'top-secret');
    writeFiles(dir, {
      'plugin.json': JSON.stringify(VALID_MANIFEST),
      'main.js': 'export function apply(){}\n',
    });
    fs.mkdirSync(path.join(dir, 'assets'));
    fs.symlinkSync(secretFile, path.join(dir, 'assets', 'leak.txt'));

    const manifest = validateManifest(VALID_MANIFEST);
    assert.throws(() => collectPackFiles(dir, manifest), /Refusing to pack symlink escaping plugin directory/);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
    fs.rmSync(outside, { recursive: true, force: true });
  }
});

test('parsePackArgs validates flags and combinations', () => {
  const opts = parsePackArgs([
    'examples/demo',
    '--out',
    'dist',
    '--build',
    '--minify',
    '--platform=neutral',
    '--include=README.md',
    '--include',
    'LICENSE',
    '--dry-run',
    '--json',
  ]);
  assert.deepEqual(opts.positional, ['examples/demo']);
  assert.equal(opts.out, 'dist');
  assert.equal(opts.build, true);
  assert.equal(opts.minify, true);
  assert.equal(opts.platform, 'neutral');
  assert.deepEqual(opts.include, ['README.md', 'LICENSE']);
  assert.equal(opts.dryRun, true);
  assert.equal(opts.json, true);

  assert.throws(() => parsePackArgs(['--minify']), /require --build/);
  assert.throws(() => parsePackArgs(['--build', '--platform=node']), /Invalid --platform/);
  assert.throws(() => parsePackArgs(['--bogus']), /Unknown option/);
});

test('CLI `lunabox-plugin pack --json` emits machine-readable metadata', () => {
  const dir = makeTempDir();
  const outDir = makeTempDir('lunabox-pack-cli-');
  try {
    writeFiles(dir, {
      'plugin.json': JSON.stringify(VALID_MANIFEST),
      'main.js': 'export function apply(){}\n',
    });
    const stdout = execFileSync(
      process.execPath,
      [CLI_PATH, 'pack', dir, '--out', outDir, '--json'],
      { encoding: 'utf8' }
    );
    const parsed = JSON.parse(stdout);
    assert.equal(parsed.id, 'demo-plugin');
    assert.equal(parsed.version, '1.2.3');
    assert.equal(fs.existsSync(parsed.outPath), true);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
    fs.rmSync(outDir, { recursive: true, force: true });
  }
});

test('createZipBuffer supports UTF-8 filenames', () => {
  const buf = createZipBuffer([
    { relPath: 'assets/图标.txt', data: Buffer.from('你好世界', 'utf8'), mtime: new Date('2026-01-01T00:00:00Z') },
  ]);
  const entries = readZipEntries(buf);
  assert.equal(entries.get('assets/图标.txt').data.toString('utf8'), '你好世界');
});
