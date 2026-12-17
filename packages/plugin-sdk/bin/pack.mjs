// `lunabox-plugin pack`
//
// Validates plugin.json, optionally runs esbuild via buildPlugin, collects
// runtime files, and writes a cross-platform .zip archive without external
// zip/powershell binaries.
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import zlib from 'node:zlib';

export const ENTRY_CANDIDATES = [
  'src/index.tsx', 'src/index.ts', 'src/main.tsx', 'src/main.ts', 'index.tsx', 'index.ts',
];

export function findEntry(cwd) {
  return ENTRY_CANDIDATES.map(c => path.join(cwd, c)).find(p => fs.existsSync(p));
}

// Keep in sync with packages/backend/plugin/manifest.go & exclusive.go.
export const SUPPORTED_API_VERSION = 1;
export const ID_PATTERN = /^[a-z][a-z0-9-]{0,63}$/;
export const SEMVER_PATTERN =
  /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$/;
export const EXCLUSIVE_CATEGORIES = new Set([
  'theme',
  'home',
  'library',
  'stats',
  'categories',
  'downloads',
  'settings',
  'game',
]);

const SKIP_BASENAMES = new Set([
  '.DS_Store',
  'Thumbs.db',
  'desktop.ini',
  '.git',
  '.gitignore',
  '.gitkeep',
  'node_modules',
]);

const ICON_FILE_EXT_PATTERN = /\.(png|svg|webp|jpe?g|ico|gif|bmp|avif)$/i;
const VALID_PLATFORMS = new Set(['browser', 'neutral']);

const CRC_TABLE = (() => {
  const table = new Uint32Array(256);
  for (let i = 0; i < 256; i++) {
    let c = i;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    table[i] = c >>> 0;
  }
  return table;
})();

function crc32(buf) {
  if (typeof zlib.crc32 === 'function') return zlib.crc32(buf) >>> 0;
  let crc = 0xffffffff;
  for (let i = 0; i < buf.length; i++) {
    crc = CRC_TABLE[(crc ^ buf[i]) & 0xff] ^ (crc >>> 8);
  }
  return (crc ^ 0xffffffff) >>> 0;
}

function toDosTimeDate(date) {
  const d = date instanceof Date && !Number.isNaN(date.getTime()) ? date : new Date(1980, 0, 1);
  const year = Math.min(2107, Math.max(1980, d.getFullYear()));
  const dosTime = ((d.getHours() & 0x1f) << 11) | ((d.getMinutes() & 0x3f) << 5) | ((d.getSeconds() >> 1) & 0x1f);
  const dosDate = (((year - 1980) & 0x7f) << 9) | (((d.getMonth() + 1) & 0x0f) << 5) | (d.getDate() & 0x1f);
  return { dosTime, dosDate };
}

function isUnsafeRelPath(raw) {
  if (typeof raw !== 'string') return true;
  const trimmed = raw.trim();
  if (!trimmed) return true;
  if (trimmed.startsWith('/') || trimmed.startsWith('\\') || /^[a-zA-Z]:/.test(trimmed)) return true;
  const parts = trimmed.replaceAll('\\', '/').split('/');
  return parts.some((seg) => seg === '..');
}

function normalizeRelPath(raw) {
  const parts = raw
    .trim()
    .replaceAll('\\', '/')
    .split('/')
    .filter((seg) => seg !== '' && seg !== '.');
  return parts.join('/');
}

function isSkippedName(name) {
  return SKIP_BASENAMES.has(name) || name.startsWith('._');
}

function isInsideDir(rootReal, targetReal) {
  const rel = path.relative(rootReal, targetReal);
  return rel === '' || (!rel.startsWith('..') && !path.isAbsolute(rel));
}

function looksLikeIconPath(icon) {
  return icon.includes('/') || icon.includes('\\') || ICON_FILE_EXT_PATTERN.test(icon);
}

/**
 * Validate plugin.json contents against the host's manifest rules.
 * Returns a normalized shallow copy with trimmed id/version/main/icon.
 */
export function validateManifest(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) {
    throw new Error('plugin.json must contain a JSON object');
  }

  const id = typeof raw.id === 'string' ? raw.id.trim() : '';
  if (!ID_PATTERN.test(id)) {
    throw new Error(
      `Invalid plugin id "${id}" (must start with a lowercase letter and contain only lowercase letters, digits, or "-", max 64 chars)`
    );
  }

  const version = typeof raw.version === 'string' ? raw.version.trim() : '';
  if (!SEMVER_PATTERN.test(version)) {
    throw new Error(`Invalid plugin version "${version}" (must be valid SemVer, e.g. "1.0.0")`);
  }

  if (raw.apiVersion !== SUPPORTED_API_VERSION) {
    throw new Error(`Incompatible apiVersion=${String(raw.apiVersion)} (expected ${SUPPORTED_API_VERSION})`);
  }

  const mainRaw = raw.main === undefined ? 'main.js' : raw.main;
  if (typeof mainRaw !== 'string' || isUnsafeRelPath(mainRaw)) {
    throw new Error(`Invalid main entry path "${String(raw.main)}"`);
  }
  const main = normalizeRelPath(mainRaw);
  if (!main) {
    throw new Error(`Invalid main entry path "${String(raw.main)}"`);
  }

  if (!raw.name || typeof raw.name !== 'object' || Array.isArray(raw.name)) {
    throw new Error('plugin.json is missing a valid "name" object (e.g. { "en-US": "My Plugin" })');
  }
  const hasNameValue = Object.values(raw.name).some((v) => typeof v === 'string' && v.trim().length > 0);
  if (!hasNameValue) {
    throw new Error('plugin.json "name" must contain at least one non-empty localized string');
  }

  let icon = '';
  if (raw.icon !== undefined && raw.icon !== null && raw.icon !== '') {
    if (typeof raw.icon !== 'string' || isUnsafeRelPath(raw.icon)) {
      throw new Error(`Invalid plugin icon path "${String(raw.icon)}"`);
    }
    icon = normalizeRelPath(raw.icon);
  }

  if (raw.exclusive !== undefined) {
    if (!Array.isArray(raw.exclusive)) {
      throw new Error('plugin.json "exclusive" must be an array');
    }
    const seen = new Set();
    for (const cat of raw.exclusive) {
      if (typeof cat !== 'string' || !EXCLUSIVE_CATEGORIES.has(cat)) {
        throw new Error(
          `Invalid exclusive category "${String(cat)}" (allowed: ${[...EXCLUSIVE_CATEGORIES].join(', ')})`
        );
      }
      if (seen.has(cat)) {
        throw new Error(`Duplicate exclusive category "${cat}"`);
      }
      seen.add(cat);
    }
  }

  if (raw.platforms !== undefined) {
    const allowed = ['darwin-amd64', 'darwin-arm64', 'linux-amd64', 'linux-arm64', 'windows-amd64', 'windows-arm64'];
    const { platforms } = raw;
    if (!Array.isArray(platforms) || !platforms.length || platforms.some(p => !allowed.includes(p))
        || new Set(platforms).size !== platforms.length) {
      throw new Error(`plugin.json "platforms" must be a non-empty array of unique values from: ${allowed.join(', ')}`);
    }
  }

  if (raw.engines !== undefined) {
    if (!raw.engines || typeof raw.engines !== 'object' || Array.isArray(raw.engines)) {
      throw new Error('plugin.json "engines" must be an object');
    }
    if (raw.engines.lunabox !== undefined && typeof raw.engines.lunabox !== 'string') {
      throw new Error('plugin.json "engines.lunabox" must be a string');
    }
  }

  return { ...raw, id, version, main, icon };
}

function validateLocaleJson(absPath, relPath) {
  let parsed;
  try {
    parsed = JSON.parse(fs.readFileSync(absPath, 'utf8'));
  } catch (err) {
    throw new Error(`Invalid JSON in ${relPath}: ${err.message}`);
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new Error(`Locale file ${relPath} must export a JSON object`);
  }
}

/**
 * Collect all runtime files to include in the archive, returning a deterministic
 * sorted list of { relPath, absPath, size, mtime, mode }.
 */
export function collectPackFiles(pluginDir, manifest, options = {}) {
  const rootReal = fs.realpathSync(pluginDir);
  const excludeAbs = options.excludeAbs ? path.resolve(options.excludeAbs) : null;
  const collected = new Map();

  const addFile = (relPath, absPath, stat) => {
    const normalized = normalizeRelPath(relPath);
    if (!normalized) return;
    if (excludeAbs && path.resolve(absPath) === excludeAbs) return;
    const real = fs.realpathSync(absPath);
    if (!isInsideDir(rootReal, real)) {
      throw new Error(`Refusing to pack symlink escaping plugin directory: ${normalized}`);
    }
    if (!collected.has(normalized)) {
      collected.set(normalized, {
        relPath: normalized,
        absPath,
        size: stat.size,
        mtime: stat.mtime,
        mode: stat.mode & 0o777 || 0o644,
      });
    }
  };

  const addTree = (relBase, absBase) => {
    const real = fs.realpathSync(absBase);
    if (!isInsideDir(rootReal, real)) {
      throw new Error(`Refusing to pack symlink escaping plugin directory: ${relBase}`);
    }
    const stat = fs.statSync(absBase);
    if (stat.isFile()) {
      addFile(relBase, absBase, stat);
      return;
    }
    if (!stat.isDirectory()) return;
    const entries = fs.readdirSync(absBase, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name));
    for (const entry of entries) {
      if (isSkippedName(entry.name)) continue;
      const childRel = `${relBase}/${entry.name}`;
      const childAbs = path.join(absBase, entry.name);
      const childStat = fs.statSync(childAbs);
      if (childStat.isDirectory()) {
        addTree(childRel, childAbs);
      } else if (childStat.isFile()) {
        addFile(childRel, childAbs, childStat);
      }
    }
  };

  // 1. plugin.json (required)
  const manifestAbs = path.join(pluginDir, 'plugin.json');
  addFile('plugin.json', manifestAbs, fs.statSync(manifestAbs));

  // 2. Entry file (required)
  const entryAbs = path.join(pluginDir, ...manifest.main.split('/'));
  if (fs.existsSync(entryAbs) && fs.statSync(entryAbs).isFile()) {
    addFile(manifest.main, entryAbs, fs.statSync(entryAbs));
  } else if (!options.allowMissingEntry || fs.existsSync(entryAbs)) {
    throw new Error(
      `Plugin entry file "${manifest.main}" not found in ${pluginDir} (run "lunabox-plugin build" first or pass --build)`
    );
  }

  // 3. Optional standard runtime directories: locales/, assets/
  for (const dirName of ['locales', 'assets']) {
    const dirAbs = path.join(pluginDir, dirName);
    if (fs.existsSync(dirAbs) && fs.statSync(dirAbs).isDirectory()) {
      addTree(dirName, dirAbs);
    }
  }

  // 4. Icon file (required if icon looks like a file path; optional if MDI icon name)
  if (manifest.icon) {
    const iconAbs = path.join(pluginDir, ...manifest.icon.split('/'));
    if (fs.existsSync(iconAbs)) {
      const iconStat = fs.statSync(iconAbs);
      if (!iconStat.isFile()) {
        throw new Error(`Plugin icon "${manifest.icon}" must be a file`);
      }
      addFile(manifest.icon, iconAbs, iconStat);
    } else if (looksLikeIconPath(manifest.icon)) {
      throw new Error(`Plugin icon file "${manifest.icon}" not found in ${pluginDir}`);
    }
  }

  // 5. Extra --include paths
  for (const extraRaw of options.include || []) {
    if (isUnsafeRelPath(extraRaw)) {
      throw new Error(`Invalid --include path "${extraRaw}" (must be relative inside the plugin directory)`);
    }
    const extraRel = normalizeRelPath(extraRaw);
    const extraAbs = path.join(pluginDir, ...extraRel.split('/'));
    if (!fs.existsSync(extraAbs)) {
      throw new Error(`Included path "${extraRel}" not found in ${pluginDir}`);
    }
    addTree(extraRel, extraAbs);
  }

  // Validate locale JSON syntax before writing the archive.
  for (const item of collected.values()) {
    if (item.relPath.startsWith('locales/') && item.relPath.endsWith('.json')) {
      validateLocaleJson(item.absPath, item.relPath);
    }
  }

  return [...collected.values()].sort((a, b) => (a.relPath < b.relPath ? -1 : a.relPath > b.relPath ? 1 : 0));
}

/**
 * Create a standard ZIP buffer from a list of { relPath, data, mtime?, mode? }.
 * Uses DEFLATE when smaller than STORE, sets UTF-8 flags and POSIX modes.
 */
export function createZipBuffer(entries) {
  if (entries.length > 0xffff) {
    throw new Error(`Too many files to pack (${entries.length}, max 65535)`);
  }

  const localParts = [];
  const centralParts = [];
  let offset = 0;

  for (const entry of entries) {
    const nameBuf = Buffer.from(entry.relPath, 'utf8');
    const raw = Buffer.isBuffer(entry.data) ? entry.data : fs.readFileSync(entry.absPath);
    const deflated = zlib.deflateRawSync(raw, { level: 9 });
    const useDeflate = deflated.length < raw.length;
    const method = useDeflate ? 8 : 0;
    const payload = useDeflate ? deflated : raw;
    const checksum = crc32(raw);
    const { dosTime, dosDate } = toDosTimeDate(entry.mtime);
    const flags = 0x0800; // UTF-8 filename
    const mode = entry.mode || 0o644;
    const extAttr = ((0o100000 | (mode & 0o777)) << 16) >>> 0;

    // Local File Header (30 bytes)
    const localHeader = Buffer.alloc(30);
    localHeader.writeUInt32LE(0x04034b50, 0);
    localHeader.writeUInt16LE(20, 4);
    localHeader.writeUInt16LE(flags, 6);
    localHeader.writeUInt16LE(method, 8);
    localHeader.writeUInt16LE(dosTime, 10);
    localHeader.writeUInt16LE(dosDate, 12);
    localHeader.writeUInt32LE(checksum, 14);
    localHeader.writeUInt32LE(payload.length, 18);
    localHeader.writeUInt32LE(raw.length, 22);
    localHeader.writeUInt16LE(nameBuf.length, 26);
    localHeader.writeUInt16LE(0, 28);

    localParts.push(localHeader, nameBuf, payload);

    // Central Directory File Header (46 bytes)
    const centralHeader = Buffer.alloc(46);
    centralHeader.writeUInt32LE(0x02014b50, 0);
    centralHeader.writeUInt16LE((3 << 8) | 20, 4); // UNIX + v2.0
    centralHeader.writeUInt16LE(20, 6);
    centralHeader.writeUInt16LE(flags, 8);
    centralHeader.writeUInt16LE(method, 10);
    centralHeader.writeUInt16LE(dosTime, 12);
    centralHeader.writeUInt16LE(dosDate, 14);
    centralHeader.writeUInt32LE(checksum, 16);
    centralHeader.writeUInt32LE(payload.length, 20);
    centralHeader.writeUInt32LE(raw.length, 24);
    centralHeader.writeUInt16LE(nameBuf.length, 28);
    centralHeader.writeUInt16LE(0, 30);
    centralHeader.writeUInt16LE(0, 32);
    centralHeader.writeUInt16LE(0, 34);
    centralHeader.writeUInt16LE(0, 36);
    centralHeader.writeUInt32LE(extAttr, 38);
    centralHeader.writeUInt32LE(offset, 42);

    centralParts.push(centralHeader, nameBuf);

    offset += localHeader.length + nameBuf.length + payload.length;
    if (offset > 0xffffffff) {
      throw new Error('Archive exceeds 4 GiB standard ZIP limit');
    }
  }

  const centralDir = Buffer.concat(centralParts);
  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0);
  eocd.writeUInt16LE(0, 4);
  eocd.writeUInt16LE(0, 6);
  eocd.writeUInt16LE(entries.length, 8);
  eocd.writeUInt16LE(entries.length, 10);
  eocd.writeUInt32LE(centralDir.length, 12);
  eocd.writeUInt32LE(offset, 16);
  eocd.writeUInt16LE(0, 20);

  return Buffer.concat([...localParts, centralDir, eocd]);
}

function resolveOutZip(pluginDir, manifest, outArg) {
  const defaultName = `${manifest.id}-${manifest.version}.zip`;
  if (!outArg) return path.join(pluginDir, defaultName);
  const resolved = path.resolve(outArg);
  if (resolved.toLowerCase().endsWith('.zip')) return resolved;
  return path.join(resolved, defaultName);
}

function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KiB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MiB`;
}

export function parsePackArgs(args) {
  const opts = {
    positional: [],
    include: [],
    build: false,
    minify: false,
    dryRun: false,
    json: false,
    out: undefined,
    platform: undefined,
  };

  for (let i = 0; i < args.length; i++) {
    const a = args[i];
    if (a === '--build') {
      opts.build = true;
    } else if (a === '--minify') {
      opts.minify = true;
    } else if (a === '--dry-run') {
      opts.dryRun = true;
    } else if (a === '--json') {
      opts.json = true;
    } else if (a === '-o' || a === '--out') {
      const next = args[++i];
      if (!next) throw new Error(`${a} requires a value`);
      opts.out = next;
    } else if (a.startsWith('--out=')) {
      const val = a.slice('--out='.length);
      if (!val) throw new Error('--out requires a value');
      opts.out = val;
    } else if (a === '--include') {
      const next = args[++i];
      if (!next) throw new Error('--include requires a value');
      opts.include.push(next);
    } else if (a.startsWith('--include=')) {
      const val = a.slice('--include='.length);
      if (!val) throw new Error('--include requires a value');
      opts.include.push(val);
    } else if (a.startsWith('--platform=')) {
      const val = a.slice('--platform='.length);
      if (!VALID_PLATFORMS.has(val)) {
        throw new Error(`Invalid --platform "${val}" (expected "browser" or "neutral")`);
      }
      opts.platform = val;
    } else if (a.startsWith('-')) {
      throw new Error(`Unknown option: ${a}`);
    } else {
      opts.positional.push(a);
    }
  }

  if (opts.positional.length > 1) {
    throw new Error(`Unexpected extra argument: ${opts.positional[1]}`);
  }
  if (!opts.build && (opts.minify || opts.platform)) {
    throw new Error('--minify and --platform require --build');
  }
  return opts;
}

export function readManifest(dir) {
  if (!fs.existsSync(dir) || !fs.statSync(dir).isDirectory()) {
    throw new Error(`Plugin directory not found: ${dir}`);
  }

  const manifestPath = path.join(dir, 'plugin.json');
  if (!fs.existsSync(manifestPath)) {
    throw new Error(`plugin.json not found in ${dir}`);
  }

  let rawManifest;
  try {
    rawManifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  } catch (err) {
    throw new Error(`Failed to parse ${manifestPath}: ${err.message}`);
  }
  return validateManifest(rawManifest);
}

/**
 * Pack a plugin directory into a distributable .zip archive.
 */
export async function packPlugin(pluginDir, options = {}) {
  const dir = path.resolve(pluginDir || '.');
  const manifest = readManifest(dir);

  let built = false;
  if (options.build) {
    if (typeof options.runBuild !== 'function') {
      throw new Error('Internal error: build handler not provided');
    }
    const buildResult = await options.runBuild(dir, {
      minify: Boolean(options.minify),
      platform: options.platform || 'browser',
      optional: true,
      quiet: Boolean(options.json),
    });
    built = Boolean(buildResult?.built);
  }

  const outPath = resolveOutZip(dir, manifest, options.out);
  const files = collectPackFiles(dir, manifest, {
    include: options.include,
    excludeAbs: outPath,
  });

  const zipBuf = createZipBuffer(files);
  const sha256 = crypto.createHash('sha256').update(zipBuf).digest('hex');

  if (!options.dryRun) {
    fs.mkdirSync(path.dirname(outPath), { recursive: true });
    const tmpPath = `${outPath}.${process.pid}.tmp`;
    try {
      fs.writeFileSync(tmpPath, zipBuf);
      fs.renameSync(tmpPath, outPath);
    } catch (err) {
      if (fs.existsSync(tmpPath)) fs.unlinkSync(tmpPath);
      throw err;
    }
  }

  return {
    id: manifest.id,
    version: manifest.version,
    outPath,
    bytes: zipBuf.length,
    sha256,
    built,
    dryRun: Boolean(options.dryRun),
    files: files.map((f) => ({ path: f.relPath, bytes: f.size })),
  };
}

export async function packCommand(args, { runBuild }) {
  const opts = parsePackArgs(args);
  const targetDir = opts.positional[0] || '.';
  const result = await packPlugin(targetDir, {
    out: opts.out,
    build: opts.build,
    minify: opts.minify,
    platform: opts.platform,
    include: opts.include,
    dryRun: opts.dryRun,
    json: opts.json,
    runBuild,
  });

  if (opts.json) {
    console.log(JSON.stringify(result, null, 2));
    return result;
  }

  const verb = result.dryRun ? '[dry-run] Would pack' : 'Packed';
  console.log(`${verb} ${result.id}@${result.version} -> ${result.outPath} (${formatBytes(result.bytes)})`);
  console.log(`SHA-256: ${result.sha256}`);
  console.log(`Files (${result.files.length}):`);
  for (const f of result.files) {
    console.log(`  ${f.path} (${formatBytes(f.bytes)})`);
  }
  return result;
}
