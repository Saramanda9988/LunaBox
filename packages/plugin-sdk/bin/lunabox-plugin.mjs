#!/usr/bin/env node
import fs from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { initCommand, skillsCommand } from './init.mjs';
import { packCommand } from './pack.mjs';

const ENTRY_CANDIDATES = [
  'src/index.tsx',
  'src/index.ts',
  'src/main.tsx',
  'src/main.ts',
  'index.tsx',
  'index.ts',
];
const VALID_PLATFORMS = new Set(['browser', 'neutral']);

function findEntry(cwd) {
  return ENTRY_CANDIDATES.map((c) => path.join(cwd, c)).find((p) => fs.existsSync(p));
}

async function loadEsbuild(cwd) {
  try {
    return await import('esbuild');
  } catch (err) {
    if (err?.code !== 'ERR_MODULE_NOT_FOUND') throw err;
    try {
      const req = createRequire(path.join(cwd, 'package.json'));
      return await import(pathToFileURL(req.resolve('esbuild')).href);
    } catch {
      throw new Error(
        'Cannot find "esbuild". Install esbuild in your plugin project or run `pnpm install` in packages/plugin-sdk.'
      );
    }
  }
}

export function parseBuildArgs(args) {
  const opts = { positional: [], minify: false, platform: 'browser' };
  for (const a of args) {
    if (a === '--minify') {
      opts.minify = true;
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
  return opts;
}

export async function buildPlugin(dir, options = {}) {
  const cwd = path.resolve(dir || '.');
  const manifestPath = path.join(cwd, 'plugin.json');
  if (!fs.existsSync(manifestPath)) {
    throw new Error(`plugin.json not found in ${cwd}`);
  }
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  const entry = findEntry(cwd);
  const outFile = path.join(cwd, manifest.main || 'main.js');
  if (!entry) {
    if (options.optional && fs.existsSync(outFile)) {
      if (!options.quiet) {
        console.log(`No TypeScript entry found in ${cwd}; using existing ${manifest.main || 'main.js'}`);
      }
      return { built: false, outFile };
    }
    throw new Error(`No entry file found in ${cwd} (expected one of ${ENTRY_CANDIDATES.join(', ')})`);
  }

  const esbuild = await loadEsbuild(cwd);
  await esbuild.build({
    entryPoints: [entry],
    outfile: outFile,
    bundle: true,
    format: 'esm',
    // moejs provides Web APIs (fetch, streams, TextDecoder...), not Node built-ins:
    // "browser" lets packages such as the OpenAI / Anthropic SDKs pick their browser builds.
    platform: options.platform || 'browser',
    target: 'es2022',
    minify: Boolean(options.minify),
    jsx: 'automatic',
    jsxImportSource: 'lunabox',
    external: ['lunabox', 'lunabox/jsx-runtime', 'node:buffer'],
    sourcemap: false,
  });
  if (!options.quiet) {
    console.log(`Built ${manifest.id}@${manifest.version} -> ${outFile}`);
  }
  return { built: true, outFile };
}

function printUsage() {
  console.log('Usage: lunabox-plugin init [dir] [--template=<name>] [--id=<id>] [--name=<name>]');
  console.log('                           [--source=<owner/repo[#ref]|dir>] [--skills|--no-skills] [--yes] [--force]');
  console.log('       lunabox-plugin skills [dir] [--source=<owner/repo|dir>] [--yes]');
  console.log('       lunabox-plugin build [dir] [--minify] [--platform=browser|neutral]');
  console.log('       lunabox-plugin pack [dir] [--out=<dir|file.zip>] [--build] [--minify]');
  console.log('                           [--platform=browser|neutral] [--include=<path>] [--dry-run] [--json]');
  console.log('       lunabox-plugin list [components|hooks|helpers|api|slots|events|tokens|types|icons|demos] [--json]');
  console.log('       lunabox-plugin info <name> [--json]');
  console.log('       lunabox-plugin search <keyword> [--json]');
  console.log('       lunabox-plugin demo <name> [--json]');
  console.log('       lunabox-plugin doctor [dir] [--host=<version>] [--market] [--json]');
}

async function main() {
  const [, , cmd, ...rest] = process.argv;
  if (cmd === '--help' || cmd === '-h' || cmd === 'help') {
    printUsage();
  } else if (['list', 'info', 'search', 'demo', 'doctor'].includes(cmd)) {
    const { infoCommand } = await import('./info.mjs');
    infoCommand(cmd, rest);
  } else if (cmd === 'init') {
    await initCommand(rest);
  } else if (cmd === 'skills') {
    await skillsCommand(rest);
  } else if (cmd === 'build') {
    const opts = parseBuildArgs(rest);
    await buildPlugin(opts.positional[0] || '.', {
      minify: opts.minify,
      platform: opts.platform,
    });
  } else if (cmd === 'pack') {
    await packCommand(rest, { runBuild: buildPlugin });
  } else {
    printUsage();
    process.exit(1);
  }
}

function isEntrypoint() {
  if (!process.argv[1]) return false;
  try {
    return fs.realpathSync(process.argv[1]) === fs.realpathSync(fileURLToPath(import.meta.url));
  } catch {
    return path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));
  }
}

if (isEntrypoint()) {
  main().catch((err) => {
    console.error(process.env.DEBUG || !(err instanceof Error) ? err : `Error: ${err.message}`);
    // process.exit() while fetch sockets are closing trips a libuv assertion on Windows.
    process.exitCode = 1;
  });
}
