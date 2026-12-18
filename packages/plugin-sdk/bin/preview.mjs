import { createHash, randomUUID } from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { parseArgs } from 'node:util';
import { readManifest } from './pack.mjs';
import { request, runUI, printResult } from './ui.mjs';

const help = `lunabox-plugin dev [dir] [--platform=browser|neutral] [--minify]
lunabox-plugin ui windows
lunabox-plugin ui snapshot
lunabox-plugin ui screenshot [file.png] [--out=<file.png>] [--wait-for=<text>]
lunabox-plugin ui click <label|key:KEY|id:ID>
lunabox-plugin ui fill <label|placeholder|key:KEY|id:ID> <text>
lunabox-plugin ui scroll --up|--down [--amount=360] [--x=...] [--y=...]
lunabox-plugin ui wait [exact text] [--timeout=5000]
lunabox-plugin ui stop

Enable Developer mode in the running LunaBox Plugins page. Commands use the current project. Specify --dir=<project>
or --window=<id> to target another project or window. Use --json for automation.
dev and ui screenshot accept --route, --state, --theme=light|dark|system,
--lang=zh-CN|zh-TW|en-US|ja-JP, --width and --height. Screenshot overrides
temporarily change the live desktop window. ui stop detaches without quitting LunaBox.`;

const string = { type: 'string' };
const bool = { type: 'boolean' };
const overrides = { route: string, state: string, theme: string, lang: string, width: string, height: string };
const commands = {
  dev: { ...overrides, minify: bool, platform: string },
  windows: {}, snapshot: {}, screenshot: { ...overrides, out: string, 'wait-for': string },
  click: {}, fill: {}, scroll: { up: bool, down: bool, amount: string, x: string, y: string },
  wait: {}, stop: {},
};

export function parsePreview(cmd, args) {
  if (!Object.hasOwn(commands, cmd)) throw new Error('Unknown preview command. See lunabox-plugin ui --help.');
  const common = cmd === 'dev' ? {} : { dir: string, json: bool, timeout: string, window: string };
  const { values: opts, positionals } = parseArgs({ args, options: { ...common, ...commands[cmd] }, allowPositionals: true });
  const count = { click: 1, fill: 2 }[cmd] || 0;
  const max = ['dev', 'wait', 'screenshot'].includes(cmd) ? 1 : count;
  if (positionals.length < count || positionals.length > max || (count && !positionals[0])) {
    throw new Error(`Invalid arguments for ${cmd}. See lunabox-plugin ui --help.`);
  }
  for (const [key, value] of Object.entries(opts)) {
    if (value === '') throw new Error(`Missing --${key} value`);
  }
  for (const [key, low, high] of [['width', 960, 8192], ['height', 600, 8192], ['timeout', 1, 120000],
    ['amount', 1, 100000], ['window', 1, Number.MAX_SAFE_INTEGER], ['x', 0, 100000], ['y', 0, 100000]]) {
    if (opts[key] !== undefined && (!/^\d+$/.test(opts[key]) || +opts[key] < low || +opts[key] > high)) {
      throw new Error(`--${key} must be an integer from ${low} to ${high}`);
    }
  }
  if (opts.theme && !['light', 'dark', 'system'].includes(opts.theme)) throw new Error('Invalid --theme');
  if (opts.lang && !['zh-CN', 'zh-TW', 'en-US', 'ja-JP'].includes(opts.lang)) throw new Error('Invalid --lang');
  if (opts.route && !opts.route.startsWith('/')) throw new Error('--route must begin with /');
  if (opts.platform && !['browser', 'neutral'].includes(opts.platform)) throw new Error('Invalid --platform');
  if (cmd === 'scroll' && !!opts.up === !!opts.down) throw new Error('Specify either --up or --down');
  if (cmd === 'screenshot') {
    if (opts.out && positionals.length) throw new Error('Specify one screenshot destination');
    const file = opts.out || positionals[0];
    if (file && !/\.png$/i.test(file)) throw new Error('Screenshot destination must end in .png');
  }
  const settings = Object.fromEntries(Object.keys(overrides).filter(k => opts[k]).map(k => [k, opts[k]]));
  return { opts, positionals, settings };
}

function sessionFile(project) {
  const key = createHash('sha256').update(project).digest('hex');
  return path.join(os.homedir(), '.lunabox', 'preview', key + '.json');
}

function current(file) {
  try {
    const state = JSON.parse(fs.readFileSync(file, 'utf8'));
    process.kill(state.pid, 0);
    return state;
  } catch (err) {
    if (['ENOENT', 'ESRCH'].includes(err.code)) return null;
    throw err;
  }
}

function endpoint() {
  const file = path.join(os.homedir(), '.lunabox', 'plugin-dev.json');
  try {
    const { port, token } = JSON.parse(fs.readFileSync(file, 'utf8'));
    if (Number.isInteger(port) && port > 0 && port < 65536 && typeof token === 'string' && token) {
      return { port, token };
    }
  } catch (err) {
    if (err.code !== 'ENOENT') throw err;
  }
  throw new Error('Open LunaBox and enable Developer mode in Plugins before running lunabox-plugin dev.');
}

async function develop(project, file, opts, settings, buildPlugin) {
  const manifest = readManifest(project);
  const session = { ...endpoint(), project, id: randomUUID() };
  fs.mkdirSync(path.dirname(file), { recursive: true, mode: 0o700 });
  if (fs.existsSync(file)) {
    if (current(file)) throw new Error('This project is already attached. Use ui stop first.');
    fs.unlinkSync(file);
  }
  const state = { pid: process.pid, id: session.id };
  fs.writeFileSync(file, JSON.stringify(state), { flag: 'wx', mode: 0o600 });
  function publish() {
    fs.writeFileSync(file + '.tmp', JSON.stringify(state), { mode: 0o600 });
    fs.renameSync(file + '.tmp', file);
  }
  let build, attached, stopping = false;
  const stop = () => { stopping = true; };
  process.on('SIGINT', stop);
  process.on('SIGTERM', stop);
  try {
    build = await buildPlugin(project, {
      optional: true, minify: opts.minify, platform: opts.platform, quiet: true,
      watch(error) {
        state.buildError = error;
        // The host debounces directory changes for 200 ms.
        state.readyAt = Date.now() + 350;
        publish();
        if (!error) console.log('Rebuilt ' + manifest.main);
      },
    });
    if (stopping) return;
    await request(session, 'attach', { settings }, 30000);
    attached = true;
    state.readyAt = Date.now() + 250;
    publish();
    console.log('Preview ready for ' + manifest.id + ' in LunaBox. Press Ctrl+C or run lunabox-plugin ui stop to detach.');
    let nextCheck = 0;
    while (!stopping && !fs.existsSync(file + '.stop')) {
      if (Date.now() >= nextCheck) {
        const { status, error } = await request(session, 'status', {}, 15000);
        if (status === 'error' && error !== state.lastError) console.error(error);
        state.lastError = error;
        nextCheck = Date.now() + 2000;
      }
      await delay(150);
    }
  } finally {
    await build?.dispose?.();
    if (attached) {
      try { await request(session, 'detach', {}, 15000); }
      catch (err) { if (stopping) console.error(err.message); }
    }
    process.off('SIGINT', stop);
    process.off('SIGTERM', stop);
    fs.rmSync(file + '.stop', { force: true });
    fs.rmSync(file, { force: true });
  }
}

async function uiCommand(file, cmd, { opts, positionals, settings }) {
  const deadline = Date.now() + Number(opts.timeout || 5000);
  let session;
  for (;;) {
    const state = current(file);
    if (!state) throw new Error('No session for this project. Start lunabox-plugin dev first.');
    if (cmd === 'stop') {
      fs.writeFileSync(file + '.stop', '', { mode: 0o600 });
      while (current(file)?.id === state.id && Date.now() < deadline) await delay(60);
      if (current(file)?.id === state.id) throw new Error('Timed out detaching the plugin');
      return { stopped: true };
    }
    if (state.buildError) throw new Error(state.buildError);
    if (state.readyAt && Date.now() >= state.readyAt) {
      session = { ...endpoint(), id: state.id };
      const { status, error } = await request(session, 'status');
      if (status === 'active') break;
      if (status === 'error') throw new Error(error || 'Plugin failed to load');
    }
    if (Date.now() >= deadline) throw new Error('Plugin is still starting or reloading');
    await delay(60);
  }
  if (!Object.keys(settings).length) return runUI(session, cmd, positionals, opts);
  await request(session, 'configure', { settings }, 15000);
  try {
    await delay(250);
    return await runUI(session, cmd, positionals, opts);
  } finally {
    await request(session, 'restore', {}, 15000);
  }
}

export async function previewCommand(mode, args, buildPlugin) {
  if (args[0] === '--help' || (mode === 'ui' && !args.length)) return console.log(help);
  const cmd = mode === 'dev' ? 'dev' : args.shift();
  try {
    if (mode === 'ui' && cmd === 'dev') throw new Error('Use lunabox-plugin dev');
    const parsed = parsePreview(cmd, args);
    const project = fs.realpathSync((cmd === 'dev' ? parsed.positionals[0] : parsed.opts.dir) || '.');
    const file = sessionFile(project);
    if (cmd === 'dev') return await develop(project, file, parsed.opts, parsed.settings, buildPlugin);
    printResult(cmd, await uiCommand(file, cmd, parsed), parsed.opts.json);
  } catch (err) {
    if (mode !== 'ui' || !args.includes('--json')) throw err;
    console.log(JSON.stringify({ error: err.message }));
    process.exitCode = 1;
  }
}
