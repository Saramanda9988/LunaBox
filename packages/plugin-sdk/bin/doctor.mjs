import path from 'node:path';
import { collectPackFiles, findEntry, readManifest, SEMVER_PATTERN } from './pack.mjs';
import { checkSource } from './source.mjs';

// Match the host's CheckSemverRange, including its major-only ^ and major.minor ~.
// Host prereleases compare as releases, so a comparator's prerelease sorts before an equal core.
function parseVersion(value) {
  const normalized = value.replace(/^v?(\d+(?:\.\d+){0,2})/, (_, core) => {
    return core + '.0'.repeat(3 - core.split('.').length);
  });
  const match = SEMVER_PATTERN.exec(normalized);
  if (!match || match[4]?.split('.').some(id => /^0\d+$/.test(id))) {
    throw new Error(`Invalid version "${value}".`);
  }
  return { parts: match.slice(1, 4).map(BigInt), prerelease: Boolean(match[4]) };
}

function matchesHost(version, range) {
  const host = parseVersion(version).parts;
  return range.split('||').some(branch => branch.trim() && branch.trim().split(/\s+/).every(token => {
    if (token === '*') return true;
    const op = token.match(/^(>=|<=|>|<|=|\^|~)/)?.[0] ?? '';
    const target = parseVersion(token.slice(op.length));
    const cmp = host.map((v, i) => v - target.parts[i]).find(n => n !== 0n) ?? (target.prerelease ? 1n : 0n);
    switch (op) {
      case '>=': return cmp >= 0n;
      case '<=': return cmp <= 0n;
      case '>': return cmp > 0n;
      case '<': return cmp < 0n;
      case '^': return cmp >= 0n && host[0] === target.parts[0];
      case '~': return cmp >= 0n && host[0] === target.parts[0] && host[1] === target.parts[1];
      default: return cmp === 0n;
    }
  }));
}

export function diagnose(args, icons, entries) {
  let host, dir;
  const market = args.includes('--market');
  const strict = args.includes('--strict');
  const source = strict || args.includes('--source');
  for (const arg of args) {
    if (['--market', '--source', '--strict'].includes(arg)) continue;
    if (arg.startsWith('--host=') && host === undefined) host = arg.slice(7);
    else if (!arg.startsWith('-') && !dir) dir = arg;
    else throw new Error(`Unexpected argument: ${arg}`);
  }
  const root = path.resolve(dir || '.');
  const checks = [];
  const record = (status, message) => checks.push({ status, message });
  const report = () => ({ ok: !checks.some(c => c.status === 'error' || (strict && c.status === 'warn')), checks });
  let manifest;
  try {
    manifest = readManifest(root);
    record('ok', `${manifest.id}@${manifest.version} (API ${manifest.apiVersion})`);
  } catch (error) {
    record('error', error.message);
    return report();
  }

  const range = manifest.engines?.lunabox?.trim() || '*';
  if (host?.toLowerCase() === 'dev') {
    record('skip', 'LunaBox development builds skip host version constraints.');
  } else if (host !== undefined) {
    try {
      const compatible = matchesHost(host, range);
      record(compatible ? 'ok' : 'error', `LunaBox ${host} ${compatible ? 'matches' : 'does not match'} ${range}`);
    } catch (error) {
      record('error', error.message);
    }
  } else if (range !== '*') {
    record('skip', `Requires LunaBox ${range}. Pass --host=<version> to check compatibility.`);
  }
  if (manifest.platforms) {
    const os = process.platform === 'win32' ? 'windows' : process.platform;
    const current = `${os}-${process.arch === 'x64' ? 'amd64' : process.arch}`;
    record(manifest.platforms.includes(current) ? 'ok' : 'warn',
      `Local platform: ${current}. Declared targets: ${manifest.platforms.join(', ')}.`);
  }

  const entry = source && findEntry(root);
  let files;
  try {
    files = collectPackFiles(root, manifest, { allowMissingEntry: Boolean(entry) });
    if (files.some(file => file.relPath === manifest.main)) {
      record('ok', `Entry and runtime files: ${files.length} files, including ${manifest.main}.`);
    } else {
      record(market ? 'error' : 'skip', `Build the plugin to check ${manifest.main}.`);
    }
    const icon = manifest.icon;
    const file = files.find(item => item.relPath === icon);
    if (icon && !file && !icons.includes(icon)) {
      record('error', `Unknown built-in icon "${icon}". Run lunabox-plugin list icons.`);
    } else if (icon && (!file || !/\.(svg|png|webp)$/i.test(icon) || file.size > 512 * 1024)) {
      record(market ? 'error' : 'warn', 'Umbra requires a bundled SVG, PNG or WebP icon up to 512 KiB, or no icon.');
    } else {
      record('ok', icon ? `Bundled icon: ${icon}` : 'Optional icon omitted.');
    }
  } catch (error) {
    record('error', error.message);
  }
  if (source) {
    try {
      for (const check of checkSource({ root, manifest, entry, icons, entries, files })) checks.push(check);
    } catch (error) {
      record('error', error.message);
    }
  }
  return report();
}
