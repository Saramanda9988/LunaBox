import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const cli = fileURLToPath(new URL('../bin/lunabox-plugin.mjs', import.meta.url));

function fixture(t, files, manifest = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'lunabox-source-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const plugin = { id: 'sample', version: '1.0.0', apiVersion: 1, name: { en: 'Sample' }, ...manifest };
  for (const [name, data] of Object.entries({ 'plugin.json': plugin, ...files })) {
    const file = path.join(root, name);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, typeof data === 'string' ? data : JSON.stringify(data));
  }
  return (args, status = 0) => {
    const result = spawnSync(process.execPath, [cli, 'doctor', root, ...args, '--json'], { encoding: 'utf8' });
    assert.equal(result.status, status, result.stderr || result.stdout);
    const report = JSON.parse(result.stdout);
    assert.equal(report.ok, status === 0);
    return report.checks.filter(c => c.status === 'error' || c.status === 'warn');
  };
}

test('source follows local imports and diagnoses SDK icons, aliases and menu items with positions', t => {
  const run = fixture(t, {
    'src/index.ts': "export { apply } from './view'",
    'src/view.tsx': `import { Icon as SymbolIcon, DropdownMenu, type Context } from 'lunabox'
export function apply(ctx: Context) {
  const icon = 'robot-happy-outline'
  ctx.ui.slot('sidebar.page', { id: 'home', icon, render: () => <SymbolIcon name={icon} /> })
  ctx.config.define({ fields: [], icon: 'palette-outline' })
  return <DropdownMenu items={[{key: 'x', label: '…', icon: 'missing-menu'}]} />
}`,
    'src/unused.ts': 'window.alert("not imported")',
  });
  const checks = run(['--source'], 1);
  assert.ok(checks.every(c => c.file === 'src/view.tsx' && c.column > 0 && c.code === 'unknown-icon'));
  assert.equal(checks.filter(c => c.line === 4).length, 2);
  assert.ok(checks.some(c => c.line === 4 && c.message.includes('Did you mean "robot-happy"')));
  assert.ok(checks.some(c => c.line === 5 && c.message.includes('palette-outline')));
  assert.ok(checks.some(c => c.line === 6 && c.message.includes('missing-menu')));
});

test('checks the exclusive category from the catalog, unknown slots and duplicate pages', t => {
  const run = fixture(t, {
    'src/index.ts': `import type { Context } from 'lunabox'
export function apply(context: Context) {
  const {slot} = context.ui
  const page = 'page.category'
  slot(page, { id: 'one', render: () => null })
  context.ui.slot('page.category', { id: 'two', render: () => null })
  context.ui.slot('game.detail.hero', { id: 'hero', render: () => null })
  context.ui.slot('page.game', { id: '' })
  context.ui.slot('not.real', { id: 'bad' })
}`,
  }, { exclusive: ['game'] });
  const checks = run(['--source'], 1);
  const exclusive = checks.filter(c => c.code === 'slot-exclusive');
  assert.equal(exclusive.length, 2);
  assert.ok(exclusive.every(c => c.message.includes('"categories"')));
  for (const code of ['unknown-slot', 'slot-id', 'slot-render', 'duplicate-page', 'TS2769']) {
    assert.ok(checks.some(c => c.code === code), code);
  }
});

test('reports runtime incompatibilities alongside TS errors, conditional hooks and missing apply', t => {
  const run = fixture(t, {
    'src/index.tsx': `import { useState, Button, type Context } from 'lunabox'
import fs from 'node:fs'
import type {Stats} from 'node:fs'
import {Buffer} from 'node:buffer'
import React from 'react'
export default function setup(ctx: Context) {
  ctx.games.noSuchMethod()
  if (window) useState(false)
  document.title = 'test'
  globalThis.localStorage.clear()
  void import('path')
  return <div><Button className="x" /></div>
}`,
  });
  const checks = run(['--source'], 1);
  for (const code of ['entry-export', 'hook-order', 'runtime-dom', 'runtime-react', 'runtime-css', 'TS2339']) {
    assert.ok(checks.some(c => c.code === code), code);
  }
  assert.deepEqual(checks.filter(c => c.code === 'runtime-module').map(c => c.line), [2, 11]);
  assert.deepEqual(checks.filter(c => c.code === 'runtime-global').map(c => c.line), [8, 9, 10]);
});

test('source permits pre-build checks and respects local bindings, native services and dynamic strings', t => {
  const run = fixture(t, {
    'src/index.tsx': `import { Icon, type Context } from 'lunabox'
export function apply(ctx: Context) {
  const document = { title: 'custom' }
  const {window, process} = ctx
  const key = document.title
  const t = (key: string) => ctx.i18n.t(key)
  ctx.theme.extend({brand: {icon: 'assets/logo.svg'}})
  if (typeof navigator === 'undefined') window.main.focus()
  ctx.logger.info(process.platform, key, t(key))
  ctx.ui.slot('page.category', {id: 'detail', render: () => <Icon name={key} fallback="" />})
}`,
  }, { exclusive: ['categories'] });
  assert.deepEqual(run(['--strict']), []);
  assert.ok(run([], 1).some(c => c.message.includes('main.js')));
  assert.ok(run(['--market', '--source'], 1).some(c => c.message.includes('main.js')));
});

test('translation aliases, nested and dotted keys, missing translations, placeholders and strict warnings', t => {
  const run = fixture(t, {
    'locales/en-US.json': { page: { title: 'Title', greeting: 'Hi {name}', save: 'Save' } },
    'locales/zh-CN.json': { 'page.title': '标题', 'page.greeting': '你好 {user}' },
    'src/index.tsx': `import { Button, type Context } from 'lunabox'
export function apply(ctx: Context) {
  const t = (key: string) => ctx.i18n.t(key)
  const { t: translate } = ctx.i18n
  ctx.ui.toast(t('page.title'))
  ctx.ui.toast(translate('page.save'))
  ctx.ui.toast(ctx.i18n.t('page.greeting', { name: 'Sam' }))
  return <Button label="Save" />
}`,
  });
  const checks = run(['--source']);
  assert.ok(checks.every(c => c.status === 'warn'));
  assert.deepEqual(checks.map(c => c.code), ['missing-translation', 'translation-format', 'translation-argument', 'hardcoded-text']);
  assert.match(checks[0].message, /page.save.*zh-CN/);
  assert.deepEqual(run(['--strict'], 1), checks);
});

test('handwritten JavaScript entries are inspected without running plugin code', t => {
  const run = fixture(t, {
    'main.js': `import { Icon } from 'lunabox'
export function apply(ctx) { ctx.games.missing(); return Icon({name: 'fake-icon'}) }
throw new Error('must never execute')`,
  });
  assert.deepEqual(run([]), []);
  const checks = run(['--source'], 1);
  assert.deepEqual(checks.map(c => c.code), ['unknown-api', 'unknown-icon']);
  assert.equal(checks[0].file, 'main.js');
});

test('warns on deprecated SDK components and props in TSX and JS and fails in strict mode', t => {
  const run = fixture(t, {
    'src/index.tsx': `import { Box, Card, Stack as Layers, jsx, type Context } from 'lunabox'
export function apply(ctx: Context) {
  ctx.ui.slot('sidebar.page', {
    id: 'demo',
    render: () => (
      <Layers>
        <Card />
        <Box modal onClose={() => {}} />
        {jsx(Card, {})}
      </Layers>
    ),
  })
}`,
  });
  const checks = run(['--source']);
  assert.ok(checks.every(c => c.status === 'warn'));
  assert.deepEqual(checks.map(c => c.code), [
    'deprecated-api',
    'deprecated-api',
    'deprecated-prop',
    'deprecated-prop',
    'deprecated-api',
  ]);
  assert.match(checks[0].message, /"Stack" is deprecated/);
  assert.match(checks[1].message, /"Card" is deprecated/);
  assert.match(checks[2].message, /Prop "modal" on Box is deprecated/);
  assert.match(checks[3].message, /Prop "onClose" on Box is deprecated/);
  assert.match(checks[4].message, /"Card" is deprecated/);
  assert.deepEqual(run(['--strict'], 1), checks);

  const runJS = fixture(t, {
    'main.js': `import { Box, HeroBanner, Stack } from 'lunabox'
export function apply() { return Stack({ children: [Box({ modal: true }), HeroBanner({})] }) }`,
  });
  const jsChecks = runJS(['--source']);
  assert.ok(jsChecks.every(c => c.status === 'warn'));
  assert.deepEqual(jsChecks.map(c => c.code), ['deprecated-api', 'deprecated-prop', 'deprecated-api']);
  assert.match(jsChecks[2].message, /"HeroBanner" is deprecated/);
});
