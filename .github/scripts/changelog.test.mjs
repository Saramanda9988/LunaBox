import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

import {
  markdownToVersionJsonLines,
  parseChangelog,
  renderReleaseNotes,
  syncVersionJson,
} from './changelog.mjs';

test('supports top > [!IMPORTANT] alert and subset of sections', () => {
  const md = `> [!IMPORTANT]
> **macOS 用户请先手动安装**。此后可在应用内增量更新。

## 修复

- 修复更新提示显示异常
`;

  const parsed = parseChangelog(md, 'test.md');
  assert.equal(
    parsed.preamble,
    '> [!IMPORTANT]\n> **macOS 用户请先手动安装**。此后可在应用内增量更新。',
  );
  assert.deepEqual(parsed.sections, [{ heading: '修复', body: '- 修复更新提示显示异常' }]);

  const lines = markdownToVersionJsonLines(md, 'test.md');
  assert.deepEqual(lines, [
    '> [!IMPORTANT]\n> **macOS 用户请先手动安装**。此后可在应用内增量更新。',
    '### 修复',
    '- 修复更新提示显示异常',
  ]);
});

test('supports preamble paragraph + alert + breaking changes', () => {
  const md = `感谢大家的支持！

> [!WARNING]
> 本版本移除旧版右键事件接口，请提前更新插件。

## 破坏性变更

- 移除 \`onContextMenu\` 支持

## 新增

- 新增虚拟列表组件
`;

  const lines = markdownToVersionJsonLines(md, 'sdk.md');
  assert.deepEqual(lines, [
    '感谢大家的支持！',
    '> [!WARNING]\n> 本版本移除旧版右键事件接口，请提前更新插件。',
    '### 破坏性变更',
    '- 移除 `onContextMenu` 支持',
    '### 新增',
    '- 新增虚拟列表组件',
  ]);
});

test('rejects invalid section order, empty sections, and invalid alerts', () => {
  assert.throws(
    () =>
      parseChangelog(
        `## 修复\n\n- A\n\n## 新增\n\n- B\n`,
        'order.md',
      ),
    /out of order/,
  );

  assert.throws(
    () => parseChangelog(`## 新增\n\n## 修复\n\n- A\n`, 'empty.md'),
    /must not be empty/,
  );

  assert.throws(
    () => parseChangelog(`> [!UNKNOWN]\n> test\n\n## 修复\n\n- A\n`, 'alert.md'),
    /unsupported GitHub alert/,
  );

  assert.throws(
    () => parseChangelog(`> [!IMPORTANT]\n\n## 修复\n\n- A\n`, 'empty-alert.md'),
    /must have a non-empty body/,
  );
});

test('renderReleaseNotes and syncVersionJson work end-to-end', () => {
  const root = mkdtempSync(join(tmpdir(), 'lunabox-changelog-'));
  try {
    mkdirSync(join(root, 'changelog/desktop/v2.3.0'), { recursive: true });
    mkdirSync(join(root, 'sync'), { recursive: true });

    writeFileSync(
      join(root, 'changelog/desktop/v2.3.0/zh-CN.md'),
      `> [!IMPORTANT]\n> 测试重要提示。\n\n## 新增\n\n- 新增功能 A\n\n## 优化\n\n- 优化体验 B\n`,
      'utf8',
    );
    writeFileSync(
      join(root, 'sync/version.json'),
      JSON.stringify(
        {
          version: '2.2.0',
          release_date: '2026-12-19',
          changelog: [],
          downloads: { github: 'https://example.com' },
        },
        null,
        2,
      ),
      'utf8',
    );

    const rendered = renderReleaseNotes('desktop', 'v2.3.0', root);
    assert.equal(
      rendered,
      `> [!IMPORTANT]\n> 测试重要提示。\n\n### 新增\n\n- 新增功能 A\n\n### 优化\n\n- 优化体验 B`,
    );

    assert.throws(
      () => syncVersionJson({ root, version: '2.3.0', check: true }),
      /does not match/,
    );

    const synced = syncVersionJson({ root, version: '2.3.0', date: '2026-12-31' });
    assert.equal(synced.changed, true);

    const saved = JSON.parse(readFileSync(join(root, 'sync/version.json'), 'utf8'));
    assert.equal(saved.version, '2.3.0');
    assert.equal(saved.release_date, '2026-12-31');
    assert.deepEqual(saved.changelog, [
      '> [!IMPORTANT]\n> 测试重要提示。',
      '### 新增',
      '- 新增功能 A',
      '### 优化',
      '- 优化体验 B',
    ]);
    assert.deepEqual(saved.downloads, { github: 'https://example.com' });

    const checked = syncVersionJson({ root, version: '2.3.0', check: true });
    assert.equal(checked.changed, false);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});
