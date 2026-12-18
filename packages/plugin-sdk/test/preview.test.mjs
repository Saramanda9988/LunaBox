import assert from 'node:assert/strict';
import { execFile, spawn } from 'node:child_process';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';
import { parsePreview } from '../bin/preview.mjs';
import { runUI, selectNode } from '../bin/ui.mjs';

const cli = fileURLToPath(new URL('../bin/lunabox-plugin.mjs', import.meta.url));
const run = promisify(execFile);

test('preview validates commands and separates capture options from host flags', () => {
  const { settings, opts } = parsePreview('screenshot', [
    '--theme=light', '--lang', 'en-US', '--width=1024', '--height=700', '--wait-for=Ready', '--out=out.png', '--json',
  ]);
  assert.deepEqual(settings, { theme: 'light', lang: 'en-US', width: '1024', height: '700' });
  assert.equal(opts['wait-for'], 'Ready');
  assert.deepEqual(parsePreview('fill', ['key:input', '']).positionals, ['key:input', '']);
  for (const [cmd, ...args] of [
    ['click'], ['fill', 'one'], ['scroll', '--up', '--down'], ['scroll', '--down', '--x=NaN'],
    ['snapshot', '--window=0'], ['screenshot', '--height=1'], ['screenshot', 'plugin.json'],
    ['screenshot', 'a.png', '--out=b.png'], ['dev', '--theme=red'], ['dev', '--lang=fr'],
    ['dev', '--host='], ['dev', '--platform=node'], ['dev', '--route=bad'], ['eval'],
  ]) assert.throws(() => parsePreview(cmd, args));
});

test('selectors require one enabled action and preserve 64-bit IDs', () => {
  const button = { id: '18446744073709551610', key: 'add', label: 'Add', actions: ['press'] };
  const input = { id: '2', placeholder: 'Name', actions: ['setValue'] };
  const nodes = [button, { label: 'Add' }, input, { ...button, states: ['disabled'] }];
  for (const selector of ['Add', 'key:add', 'id:' + button.id]) {
    assert.equal(selectNode(nodes, selector, 'press'), button);
  }
  assert.equal(selectNode(nodes, 'Name', 'setValue'), input);
  assert.throws(() => selectNode([...nodes, button], 'Add', 'press'), /2 enabled targets/);
  assert.throws(() => selectNode(nodes, 'Add', 'setValue'), /0 enabled targets/);
});

test('the CLI sends authenticated requests to the running desktop and scopes captures to a window', async t => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'lb-'));
  const calls = [];
  const server = http.createServer(async (req, res) => {
    assert.equal(req.url, '/plugin-dev');
    assert.equal(req.headers.authorization, 'Bearer local-test');
    let data = '';
    for await (const chunk of req) data += chunk;
    const { session, method, params } = JSON.parse(data);
    assert.equal(session, 'test-session');
    calls.push({ method, params });
    const response = {
      tree: { result: { window: 9, nodes: [{ id: '1', label: 'Ready', states: ['password'], value: 'secret' }] } },
      capture: { result: { width: 6, height: 7, png: Buffer.from('image').toString('base64') } },
    }[method];
    const json = JSON.stringify(response);
    res.write(json.slice(0, 8));
    res.end(json.slice(8));
  });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  t.after(() => {
    server.close();
    fs.rmSync(dir, { recursive: true, force: true });
  });
  const session = { port: server.address().port, token: 'local-test', id: 'test-session' };
  const opts = { window: '9', out: path.join(dir, 'shot.png'), 'wait-for': 'Ready' };
  const shot = await runUI(session, 'screenshot', [], opts);
  assert.deepEqual(shot, { file: opts.out, width: 6, height: 7 });
  assert.equal(fs.readFileSync(shot.file, 'utf8'), 'image');
  assert.deepEqual(calls.map(c => c.method), ['tree', 'tree', 'tree', 'capture']);
  assert.ok(calls.every(c => c.params.window === 9));
  const snapshot = await runUI(session, 'snapshot', [], {});
  assert.equal(snapshot.nodes[0].value, undefined);
});

test('UI command without a session gives a structured error', async t => {
  const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'lb-test-'));
  t.after(() => fs.rmSync(cwd, { recursive: true, force: true }));
  await assert.rejects(run(process.execPath, [cli, 'ui', 'snapshot', '--json'], { cwd }), err => {
    assert.equal(err.code, 1);
    assert.match(JSON.parse(err.stdout).error, /lunabox-plugin dev/);
    return true;
  });
});

// Opt in on a running test desktop with Developer mode enabled.
test('live session reloads a mounted view and restores the same window after capture', {
  skip: process.env.LUNABOX_TEST_LIVE !== '1', timeout: 60000,
}, async t => {
  const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'lb-native-'));
  const source = path.join(cwd, 'index.tsx');
  const code = `import { Button, Column, Input, Text, useState } from 'lunabox';
    export function apply(ctx) {
      ctx.ui.slot('sidebar.page', { id: 'test', title: 'Demo', render: () => {
        const [value, setValue] = useState('Ready');
        return <Column><Text text={value}/><Input placeholder="Name" onChange={setValue}/>
          <Button label="Run" onPress={() => setValue('Done')}/></Column>;
      } });
    }`;
  fs.writeFileSync(source, code);
  fs.writeFileSync(path.join(cwd, 'plugin.json'), JSON.stringify({
    id: 'demo', apiVersion: 1, version: '1.0.0', name: { 'en-US': 'Demo' }, main: 'main.js',
  }));
  const child = spawn(process.execPath, [cli, 'dev'], { cwd, stdio: ['ignore', 'pipe', 'inherit'] });
  const closed = new Promise(resolve => child.once('close', resolve));
  const ui = async (...args) => JSON.parse((await run(process.execPath, [cli, 'ui', ...args, '--json'], { cwd })).stdout);
  t.after(async () => {
    if (child.exitCode == null) child.kill();
    await closed;
    fs.rmSync(cwd, { recursive: true, force: true });
  });
  await new Promise((resolve, reject) => {
    child.stdout.on('data', chunk => { if (chunk.toString().includes('Preview ready')) resolve(); });
    child.once('close', () => reject(new Error('Host stopped before ready')));
  });
  const before = await ui('windows');
  await ui('wait', 'Ready');
  await ui('fill', 'Name', 'Alice');
  await ui('wait', 'Alice');
  await ui('click', 'Run');
  await ui('wait', 'Done');
  fs.writeFileSync(source, code.replace('Ready', 'Updated'));
  await ui('wait', 'Updated');
  const output = fs.mkdtempSync(path.join(os.tmpdir(), 'lb-shots-'));
  t.after(() => fs.rmSync(output, { recursive: true, force: true }));
  const variant = await ui('screenshot', path.join(output, 'variant.png'), '--theme=dark', '--lang=ja-JP', '--width=1024', '--wait-for=Updated');
  assert.ok(variant.width >= 1024);
  assert.equal(fs.readFileSync(variant.file).subarray(1, 4).toString(), 'PNG');
  await ui('wait', 'Updated');
  const after = await ui('windows');
  assert.equal(before.windows[0].id, after.windows[0].id);
  assert.equal(before.windows[0].contentBounds.width, after.windows[0].contentBounds.width);
  await ui('stop');
  assert.equal(await closed, 0);
});
