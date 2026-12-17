import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import http from 'node:http';
import { setTimeout as delay } from 'node:timers/promises';

export function request(session, method, params = {}, timeout = 5000) {
  const { port, token, id } = session;
  return new Promise((resolve, reject) => {
    const req = http.request({
      hostname: '127.0.0.1', port, method: 'POST', path: '/plugin-dev',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
    }, res => {
      const chunks = [];
      res.on('data', chunk => chunks.push(chunk));
      res.on('error', reject);
      res.on('end', () => {
        if (res.statusCode !== 200) return reject(new Error('LunaBox disconnected. Check Developer mode in Plugins.'));
        try {
          const { result, error } = JSON.parse(Buffer.concat(chunks).toString('utf8'));
          if (error) reject(new Error(error));
          else resolve(result);
        } catch (err) { reject(err); }
      });
    });
    req.on('error', reject);
    req.setTimeout(timeout, () => req.destroy(new Error('LunaBox timed out during ' + method)));
    req.end(JSON.stringify({ session: id, method, params, project: session.project, settings: params.settings }));
  });
}

export function selectNode(nodes, selector, action) {
  const matches = nodes.filter(n => {
    if (selector.startsWith('id:')) return n.id === selector.slice(3);
    if (selector.startsWith('key:')) return String(n.key ?? '') === selector.slice(4);
    return n.label === selector || n.placeholder === selector;
  }).filter(n => n.actions?.includes(action) && !n.states?.includes('disabled'));
  if (matches.length !== 1) {
    throw new Error(`Found ${matches.length} enabled targets for "${selector}". Check ui snapshot and use id:<id> or key:<key>.`);
  }
  return matches[0];
}

export async function runUI(session, cmd, args, opts) {
  const timeout = Number(opts.timeout || 5000);
  const target = opts.window ? { window: Number(opts.window) } : {};
  const call = (method, params) => request(session, method, { ...target, ...params }, timeout);
  if (cmd === 'windows') return call('windows');
  async function settle(ms) {
    const end = Date.now() + ms;
    let last;
    do {
      const tree = JSON.stringify(await call('tree'));
      if (last === tree) return true;
      last = tree;
      await delay(100);
    } while (Date.now() < end);
    return false;
  }
  if (cmd === 'wait' && !args.length) {
    if (!await settle(timeout)) throw new Error('Timed out waiting for the plugin view to settle');
    return { idle: true };
  }
  // Animated windows may never go idle. A text condition can still be met.
  const expected = cmd === 'wait' ? args[0] : opts['wait-for'];
  if (expected !== undefined) {
    const deadline = Date.now() + timeout;
    for (;;) {
      const { nodes } = await call('tree');
      if (nodes.some(n => n.label === expected || n.value === expected)) break;
      if (Date.now() >= deadline) throw new Error(`Timed out waiting for "${expected}"`);
      await delay(75);
    }
    if (cmd === 'wait') return { found: expected };
  }
  if (cmd === 'screenshot') {
    // A preview can contain a continuous animation. Capture the current frame
    // after a short bounded wait even if it never goes idle.
    await settle(Math.min(timeout, 750));
    const { png, width, height } = await call('capture');
    const file = opts.out || args[0];
    const output = file ? path.resolve(file) : path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'lunabox-shot-')), 'preview.png');
    fs.mkdirSync(path.dirname(output), { recursive: true });
    fs.writeFileSync(output, Buffer.from(png, 'base64'), { mode: 0o600 });
    return { file: output, width, height };
  }
  if (cmd === 'scroll') {
    const { windows } = await request(session, 'windows');
    const win = target.window ? windows.find(w => w.id === target.window) : windows.find(w => w.focused) || windows[0];
    if (!win) throw new Error('No matching window');
    const { width, height } = win.contentBounds;
    const x = Number(opts.x ?? Math.floor(width / 2));
    const y = Number(opts.y ?? Math.floor(height / 2));
    const dy = (opts.up ? -1 : 1) * Number(opts.amount || 360);
    await request(session, 'scroll', { window: win.id, x, y, dy });
    return { window: win.id, x, y, dy };
  }
  const tree = await call('tree');
  if (cmd === 'snapshot') {
    for (const node of tree.nodes) {
      if (node.states?.includes('password')) delete node.value;
    }
    return tree;
  }
  const action = cmd === 'fill' ? 'setValue' : 'press';
  const { id } = selectNode(tree.nodes, args[0], action);
  await request(session, 'act', { window: tree.window, id, action, text: args[1] });
  return { window: tree.window, id, action };
}

export function printResult(cmd, result, json) {
  if (json) console.log(JSON.stringify(result));
  else if (cmd === 'snapshot') {
    for (const n of result.nodes) {
      const key = n.key == null ? '' : ` key:${n.key}`;
      const label = n.label || n.placeholder || '';
      const value = n.value && !n.states?.includes('password') ? ` value=${JSON.stringify(n.value)}` : '';
      console.log(`id:${n.id} [${n.role}] ${JSON.stringify(label)}${key}${value} ${n.states?.join(' ') || ''}`.trim());
    }
  } else if (cmd === 'screenshot') console.log(`${result.file} (${result.width} × ${result.height})`);
  else console.log(JSON.stringify(result, null, 2));
}
