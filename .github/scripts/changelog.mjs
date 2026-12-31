#!/usr/bin/env node
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const SCRIPT_DIR = dirname(fileURLToPath(import.meta.url));
export const REPO_ROOT = resolve(SCRIPT_DIR, '../..');

export const PRODUCTS = new Set(['desktop', 'plugin-sdk']);

export const ALLOWED_SECTIONS = {
  'zh-CN': ['破坏性变更', '新增', '优化', '修复'],
  en: ['Breaking Changes', 'Added', 'Improved', 'Fixed'],
};

const VALID_ALERTS = new Set(['NOTE', 'TIP', 'IMPORTANT', 'WARNING', 'CAUTION']);

export function normalizeVersion(raw) {
  const trimmed = String(raw ?? '').trim();
  const clean = trimmed.replace(/^v/, '');
  if (!/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[0-9A-Za-z.-]+)?$/.test(clean)) {
    throw new Error(`Invalid version: "${raw}"`);
  }
  return clean;
}

export function changelogPath(product, version, locale = 'zh-CN', root = REPO_ROOT) {
  if (!PRODUCTS.has(product)) {
    throw new Error(`Unknown product "${product}". Expected one of: ${[...PRODUCTS].join(', ')}`);
  }
  const clean = normalizeVersion(version);
  return resolve(root, 'changelog', product, `v${clean}`, `${locale}.md`);
}

function validateAlertBlock(lines, file) {
  const first = lines[0].replace(/^>\s?/, '').trim();
  const alertMatch = first.match(/^\[!([A-Za-z]+)\](.*)$/);
  if (!alertMatch) {
    return;
  }
  const kind = alertMatch[1].toUpperCase();
  if (!VALID_ALERTS.has(kind)) {
    throw new Error(
      `${file}: unsupported GitHub alert "[!${alertMatch[1]}]". Allowed: ${[...VALID_ALERTS].join(', ')}`,
    );
  }
  if (alertMatch[2].trim() !== '') {
    throw new Error(`${file}: GitHub alert header "> [!${kind}]" must be on its own line`);
  }
  const body = lines
    .slice(1)
    .map((line) => line.replace(/^>\s?/, '').trim())
    .filter(Boolean);
  if (body.length === 0) {
    throw new Error(`${file}: GitHub alert "> [!${kind}]" must have a non-empty body`);
  }
}

function validatePreamble(preamble, file) {
  if (!preamble) {
    return;
  }
  const lines = preamble.split('\n');
  let i = 0;
  while (i < lines.length) {
    const line = lines[i].trimEnd();
    if (line.trim() === '') {
      i += 1;
      continue;
    }
    if (/^#{1,6}\s+/.test(line)) {
      throw new Error(`${file}: unexpected heading "${line}" before the first "## " section`);
    }
    if (line.startsWith('>')) {
      const quoteLines = [];
      while (i < lines.length && lines[i].trimEnd().startsWith('>')) {
        quoteLines.push(lines[i].trimEnd());
        i += 1;
      }
      validateAlertBlock(quoteLines, file);
      continue;
    }
    i += 1;
  }
}

export function parseChangelog(rawText, file = '<memory>', locale = 'zh-CN') {
  const allowed = ALLOWED_SECTIONS[locale];
  if (!allowed) {
    throw new Error(`Unsupported locale: "${locale}"`);
  }

  const normalized = String(rawText ?? '').replace(/\r\n/g, '\n').trim();
  if (!normalized) {
    throw new Error(`${file}: changelog file is empty`);
  }

  const lines = normalized.split('\n');
  const preambleLines = [];
  const sections = [];
  let current = null;

  for (const rawLine of lines) {
    const line = rawLine.trimEnd();
    if (/^#\s+/.test(line)) {
      throw new Error(`${file}: top-level "# " heading is not allowed (found "${line}")`);
    }
    const h2 = line.match(/^##\s+(.+)$/);
    if (h2) {
      if (current) {
        sections.push(current);
      }
      current = { heading: h2[1].trim(), lines: [] };
      continue;
    }
    if (current) {
      current.lines.push(line);
    } else {
      preambleLines.push(line);
    }
  }
  if (current) {
    sections.push(current);
  }

  const preamble = preambleLines.join('\n').trim();
  validatePreamble(preamble, file);

  if (sections.length === 0) {
    throw new Error(
      `${file}: must contain at least one "## " section (${allowed.join(' / ')})`,
    );
  }

  let lastOrder = -1;
  const parsedSections = sections.map((section) => {
    const idx = allowed.indexOf(section.heading);
    if (idx === -1) {
      throw new Error(
        `${file}: unknown section "## ${section.heading}". Allowed sections: ${allowed.join(', ')}`,
      );
    }
    if (idx <= lastOrder) {
      throw new Error(
        `${file}: section "## ${section.heading}" is duplicated or out of order. Expected order: ${allowed.join(' -> ')}`,
      );
    }
    lastOrder = idx;

    const body = section.lines.join('\n').trim();
    if (!body) {
      throw new Error(`${file}: section "## ${section.heading}" must not be empty`);
    }
    return { heading: section.heading, body };
  });

  return { preamble, sections: parsedSections };
}

export function renderSingleLocale(parsed) {
  const parts = [];
  if (parsed.preamble) {
    parts.push(parsed.preamble);
  }
  for (const section of parsed.sections) {
    parts.push(`### ${section.heading}\n\n${section.body}`);
  }
  return parts.join('\n\n');
}

export function renderReleaseNotes(product, version, root = REPO_ROOT) {
  const zhPath = changelogPath(product, version, 'zh-CN', root);
  if (!existsSync(zhPath)) {
    throw new Error(`Missing changelog file: ${zhPath}`);
  }
  const zhParsed = parseChangelog(readFileSync(zhPath, 'utf8'), zhPath, 'zh-CN');
  const zhRendered = renderSingleLocale(zhParsed);

  const enPath = changelogPath(product, version, 'en', root);
  if (existsSync(enPath)) {
    const enParsed = parseChangelog(readFileSync(enPath, 'utf8'), enPath, 'en');
    const enRendered = renderSingleLocale(enParsed);
    return `## 简体中文\n\n${zhRendered}\n\n## English\n\n${enRendered}`;
  }

  return zhRendered;
}

function isListLine(line) {
  return /^(?: {2,}|\t|[-*+]\s|\d+[.)]\s)/.test(line);
}

/**
 * 将单个版本 zh-CN.md 转为 sync/version.json 的 changelog 字符串数组。
 * 与 apps/desktop/ui/components/update_dialog.go 中的 changelogMarkdown 保持一致：
 * - 连续的引用块（如 > [!IMPORTANT]\n> ...）合并为一条，用 \n 连接
 * - 二级标题 ## 转为 ###
 * - 列表项与缩进续行逐行独立
 * - 普通段落合并为一条
 */
export function markdownToVersionJsonLines(rawText, file = '<memory>') {
  const parsed = parseChangelog(rawText, file, 'zh-CN');
  const out = [];

  const pushBlocks = (text) => {
    const lines = text.split('\n');
    let i = 0;
    while (i < lines.length) {
      const line = lines[i].trimEnd();
      if (line.trim() === '') {
        i += 1;
        continue;
      }
      if (line.startsWith('>')) {
        const quote = [];
        while (i < lines.length && lines[i].trimEnd().startsWith('>')) {
          quote.push(lines[i].trimEnd());
          i += 1;
        }
        out.push(quote.join('\n'));
        continue;
      }
      if (isListLine(line)) {
        out.push(line);
        i += 1;
        continue;
      }
      if (/^#{1,6}\s+/.test(line)) {
        out.push(line);
        i += 1;
        continue;
      }
      const para = [line];
      i += 1;
      while (i < lines.length) {
        const next = lines[i].trimEnd();
        if (
          next.trim() === '' ||
          next.startsWith('>') ||
          isListLine(next) ||
          /^#{1,6}\s+/.test(next)
        ) {
          break;
        }
        para.push(next);
        i += 1;
      }
      out.push(para.join('\n'));
    }
  };

  if (parsed.preamble) {
    pushBlocks(parsed.preamble);
  }
  for (const section of parsed.sections) {
    out.push(`### ${section.heading}`);
    pushBlocks(section.body);
  }

  return out;
}

function readDesktopVersionFromGo(root = REPO_ROOT) {
  const goFile = resolve(root, 'packages/backend/version/version.go');
  const content = readFileSync(goFile, 'utf8');
  const match = content.match(/\bVersion\s*=\s*"([^"]+)"/);
  if (!match) {
    throw new Error(`Could not find Version constant in ${goFile}`);
  }
  return normalizeVersion(match[1]);
}

export function syncVersionJson(options = {}) {
  const root = options.root ?? REPO_ROOT;
  const version = options.version ? normalizeVersion(options.version) : readDesktopVersionFromGo(root);
  const checkOnly = Boolean(options.check);
  const dateOverride = options.date ? String(options.date).trim() : '';

  if (dateOverride && !/^\d{4}-\d{2}-\d{2}$/.test(dateOverride)) {
    throw new Error(`Invalid --date "${dateOverride}". Expected YYYY-MM-DD`);
  }

  const mdPath = changelogPath('desktop', version, 'zh-CN', root);
  if (!existsSync(mdPath)) {
    throw new Error(`Missing desktop changelog file: ${mdPath}`);
  }
  const changelogLines = markdownToVersionJsonLines(readFileSync(mdPath, 'utf8'), mdPath);

  const versionJsonPath = resolve(root, 'sync/version.json');
  const current = JSON.parse(readFileSync(versionJsonPath, 'utf8'));
  const next = {
    ...current,
    version,
    ...(dateOverride ? { release_date: dateOverride } : {}),
    changelog: changelogLines,
  };

  const currentSerialized = JSON.stringify(current, null, 2);
  const nextSerialized = JSON.stringify(next, null, 2);

  if (checkOnly) {
    if (current.version !== version) {
      throw new Error(
        `sync/version.json version (${current.version}) does not match ${version}. Run: pnpm changelog:sync`,
      );
    }
    if (JSON.stringify(current.changelog) !== JSON.stringify(changelogLines)) {
      throw new Error(
        `sync/version.json changelog is out of sync with ${mdPath}. Run: pnpm changelog:sync`,
      );
    }
    return { changed: false, version, path: versionJsonPath };
  }

  const changed = currentSerialized !== nextSerialized;
  if (changed) {
    writeFileSync(versionJsonPath, `${nextSerialized}\n`, 'utf8');
  }
  return { changed, version, path: versionJsonPath };
}

function parseFlags(args) {
  const flags = {};
  const positionals = [];
  for (let i = 0; i < args.length; i += 1) {
    const arg = args[i];
    if (arg === '--check') {
      flags.check = true;
    } else if (arg === '--version' || arg === '--date') {
      const value = args[i + 1];
      if (!value || value.startsWith('--')) {
        throw new Error(`Option ${arg} requires a value`);
      }
      flags[arg.slice(2)] = value;
      i += 1;
    } else if (arg.startsWith('--version=')) {
      flags.version = arg.slice('--version='.length);
    } else if (arg.startsWith('--date=')) {
      flags.date = arg.slice('--date='.length);
    } else {
      positionals.push(arg);
    }
  }
  return { flags, positionals };
}

function usage() {
  return [
    'Usage:',
    '  node .github/scripts/changelog.mjs check <desktop|plugin-sdk> <version>',
    '  node .github/scripts/changelog.mjs render <desktop|plugin-sdk> <version>',
    '  node .github/scripts/changelog.mjs sync-version-json [--version <version>] [--date <YYYY-MM-DD>] [--check]',
  ].join('\n');
}

function main() {
  const [command, ...rest] = process.argv.slice(2);
  if (!command || command === '-h' || command === '--help') {
    console.log(usage());
    return;
  }

  const { flags, positionals } = parseFlags(rest);

  if (command === 'check') {
    const [product, version] = positionals;
    if (!product || !version) {
      throw new Error(`Missing arguments.\n${usage()}`);
    }
    renderReleaseNotes(product, version);
    console.log(`Changelog OK: ${product} v${normalizeVersion(version)}`);
    return;
  }

  if (command === 'render') {
    const [product, version] = positionals;
    if (!product || !version) {
      throw new Error(`Missing arguments.\n${usage()}`);
    }
    process.stdout.write(`${renderReleaseNotes(product, version)}\n`);
    return;
  }

  if (command === 'sync-version-json') {
    const res = syncVersionJson(flags);
    if (flags.check) {
      console.log(`sync/version.json matches changelog/desktop/v${res.version}/zh-CN.md`);
    } else if (res.changed) {
      console.log(`Updated sync/version.json from changelog/desktop/v${res.version}/zh-CN.md`);
    } else {
      console.log(`sync/version.json is already up to date (v${res.version})`);
    }
    return;
  }

  throw new Error(`Unknown command "${command}".\n${usage()}`);
}

const isDirectRun =
  process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url);

if (isDirectRun) {
  try {
    main();
  } catch (err) {
    console.error(`Error: ${err instanceof Error ? err.message : String(err)}`);
    process.exit(1);
  }
}
