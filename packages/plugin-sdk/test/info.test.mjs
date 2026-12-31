import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const cli = fileURLToPath(new URL('../bin/lunabox-plugin.mjs', import.meta.url));
const read = file => fs.readFileSync(new URL(file, import.meta.url), 'utf8');
const version = JSON.parse(read('../package.json')).version;

function run(args, status = 0) {
  const result = spawnSync(process.execPath, [cli, ...args], { cwd: os.tmpdir(), encoding: 'utf8' });
  assert.equal(result.status, status, result.stderr || result.stdout);
  return result.stdout;
}

function json(args, status) {
  const data = JSON.parse(run([...args, '--json'], status));
  assert.equal(data.version, version);
  return data;
}

test('the committed catalog matches the SDK, type-checked demos and desktop icons', () => {
  const script = fileURLToPath(new URL('../scripts/generate-api.mjs', import.meta.url));
  const result = spawnSync(process.execPath, [script, '--check'], { cwd: os.tmpdir(), encoding: 'utf8' });
  assert.equal(result.status, 0, result.stderr);
  assert.doesNotMatch(read('../docs/api.json'), /\p{Script=Han}/u);
  const pkg = JSON.parse(read('../package.json'));
  assert.ok(pkg.files.includes('skills'));
  const skill = read('../skills/lunabox-plugin/SKILL.md');
  assert.match(skill, new RegExp(`sdk-version:\\s*"${version.replaceAll('.', '\\.')}"`));
  assert.ok(skill.includes(`This skill targets \`lunabox\` SDK \`${version}\`.`));
  const icons = json(['list', 'icons']).items;
  assert.ok(icons.includes('timer-outline'));
  assert.equal(json(['info', 'timer-outline']).category, 'icons');
  assert.ok(json(['search', 'TIMER']).matches.some(m => m.name === 'timer-outline'));
});

test('component fields resolve inheritance, aliases, omitted properties and token types', () => {
  assert.match(run(['--help']), /lunabox-plugin info/);
  assert.ok(json(['list', 'components']).items.includes('HeroBanner'));
  const button = json(['info', 'Button']);
  assert.equal(button.props.find(p => p.name === 'inputKeys').type, 'string[]');
  assert.match(button.tokens.ButtonVariant, /primary/);
  assert.ok(json(['search', 'inputKeys']).matches.some(m => m.name === 'Button'));
  assert.ok(json(['info', 'Column']).props.some(p => p.name === 'gap'));
  const image = json(['info', 'Image']);
  assert.ok(image.props.some(p => p.name === 'padding'));
  assert.equal(image.props.filter(p => p.name === 'onPress').length, 1);
  assert.match(json(['info', 'SpacingToken']).signature, /'md'/);
  assert.match(run(['info', 'useEffect']), /deps\?/);
  assert.match(json(['info', 'Stack']).deprecated, /Box/);
  assert.match(run(['info', 'Card']), /Deprecated:.*surface="card"/);
  assert.match(json(['info', 'HeroBanner']).deprecated, /Box, Column, Row/);
  assert.match(run(['info', 'HeroBanner']), /Deprecated:.*NativeSlot/);
  const box = json(['info', 'Box']);
  assert.match(box.props.find(p => p.name === 'modal').deprecated, /Modal/);
  assert.match(run(['info', 'Box']), /modal\?: boolean  \[deprecated: .*Modal/);
});

test('discovery preserves namespaces, overloads, event payloads and window handles', () => {
  assert.ok(json(['info', 'ctx.games']).members.includes('ctx.games.tags'));
  assert.match(run(['info', 'ctx.games.tags.list']), /gameId: string/);
  assert.equal(json(['info', 'ctx.ui.slot']).signatures.length, 4);
  assert.equal(json(['info', 'ctx.process.exec']).signatures.length, 2);
  assert.match(json(['info', 'ctx.window.open']).signatures[0], /PluginWindowHandle$/);
  assert.match(json(['info', 'game/launched']).listener, /sessionId: string/);
  assert.ok(json(['list', 'events']).items.includes('launch/plan'));
});

test('SDK slots and exclusive requirements agree with the host', () => {
  const { entries } = JSON.parse(read('../docs/api.json'));
  const slots = new Map([...read('../../backend/plugin/slots.go').matchAll(/^\s*(Slot\w+)\s+= "([^"]+)"/gm)]
    .map(([, key, value]) => [key, value]));
  const required = new Map([...read('../../backend/plugin/exclusive.go').matchAll(/^\s*(Slot\w+):\s+Exclusive(\w+),/gm)]
    .map(([, key, category]) => [slots.get(key), category.toLowerCase()]));
  assert.deepEqual(json(['list', 'slots']).items, [...slots.values()].sort());
  for (const name of slots.values()) assert.equal(entries[name].exclusive, required.get(name), name);
  const page = json(['info', 'page.category']);
  assert.equal(page.exclusive, 'categories');
  assert.ok(page.props.some(p => p.name === 'query'));
  assert.match(run(['info', 'game.detail.hero']), /"exclusive": \["game"\]/);
});

test('demo lookup supports named examples and associated APIs with clean JSON failures', () => {
  assert.match(json(['demo', 'DropdownMenu']).source, /<DropdownMenu/);
  assert.match(run(['demo', 'overlay']), /ctx\.window\.open/);
  assert.equal(run(['demo', 'ai-chat']), run(['demo', 'createAIChatStore']));
  assert.equal(json(['search', 'no-such-keyword']).matches.length, 0);
  for (const args of [['list', 'unknown'], ['info', '__proto__'], ['info'], ['demo', '../package.json'], ['search', '--bad']]) {
    assert.ok(json(args, 1).error);
  }
});

test('doctor distinguishes local and marketplace icons and checks host compatibility without creating a ZIP', t => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'lunabox-doctor-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const write = (icon, range = '>=2.1.0 <3') => fs.writeFileSync(path.join(dir, 'plugin.json'), JSON.stringify({
    id: 'demo', version: '1.0.0', apiVersion: 1, name: { en: 'Demo' }, icon, engines: { lunabox: range },
  }));
  const check = (args, status = 0) => json(['doctor', dir, ...args], status);
  write('timer-outline');
  assert.equal(check([], 1).ok, false);
  fs.writeFileSync(path.join(dir, 'main.js'), 'export function apply() {}');
  assert.ok(check(['--host=2.1.0-beta.1']).checks.some(c => c.status === 'warn'));
  assert.equal(check(['--market'], 1).ok, false);
  assert.equal(check(['--host=3.0.0'], 1).ok, false);
  write('does-not-exist');
  assert.equal(check([], 1).ok, false);
  write('icon.svg', '~2.1 || ^3.0');
  fs.writeFileSync(path.join(dir, 'icon.svg'), Buffer.alloc(512 * 1024));
  assert.ok(check(['--market', '--host=3.5.1']).ok);
  assert.equal(check(['--host=2.2.0'], 1).ok, false);
  fs.appendFileSync(path.join(dir, 'icon.svg'), 'x');
  assert.equal(check(['--market'], 1).ok, false);
  write(undefined);
  assert.ok(check(['--market']).ok);
  assert.ok(!fs.readdirSync(dir).some(f => f.endsWith('.zip')));
});
