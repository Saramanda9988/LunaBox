import fs from 'node:fs';
import { diagnose } from './doctor.mjs';

function load(file) {
  return JSON.parse(fs.readFileSync(new URL(`../docs/${file}.json`, import.meta.url), 'utf8'));
}

const { version, entries, demos } = load('api');
const icons = load('icons');
const categories = new Map([['icons', icons], ['demos', Object.keys(demos)]]);
for (const [name, { category }] of Object.entries(entries)) {
  if (!categories.has(category)) categories.set(category, []);
  categories.get(category).push(name);
}
for (const names of categories.values()) names.sort();

function lookup(names, query) {
  return names.includes(query) ? query : names.find(name => name.toLowerCase() === query.toLowerCase());
}

function describe(query) {
  const name = lookup(Object.keys(entries), query) ?? lookup(icons, query);
  if (!name) throw new Error(`Unknown API "${query}". Try lunabox-plugin search <keyword>.`);
  if (!Object.hasOwn(entries, name)) {
    return { name, category: 'icons', example: `<Icon name="${name}" />`, note: 'Built-in UI icon. Use a bundled file for Umbra.' };
  }
  const result = { name, ...entries[name] };
  const { category, propsType, definition, renderProps, members } = result;
  if (['components', 'helpers', 'hooks'].includes(category)) result.import = `import { ${name} } from 'lunabox'`;
  if (propsType) result.props = entries[propsType].fields;
  if (definition) {
    result.registration = `ctx.ui.slot('${name}', definition)`;
    result.fields = entries[definition].fields;
    if (renderProps) result.props = entries[renderProps].fields;
  }
  if (result.listener) result.registration = `ctx.on('${name}', listener)`;
  if (members) result.signatures = members.flatMap(member => entries[member].signatures ?? [member]);
  const fields = [...(result.props ?? []), ...(result.fields ?? [])];
  const tokens = [...new Set(fields.map(f => f.type).filter(t => entries[t]?.category === 'tokens'))];
  if (tokens.length) result.tokens = Object.fromEntries(tokens.map(t => [t, entries[t].signature ?? `See info ${t}`]));
  const signatures = [result.signature, result.listener, ...(result.signatures ?? []), ...fields.map(f => f.type)];
  const references = signatures.join(' ').match(/\b[A-Z]\w*\b/g) ?? [];
  result.related = [...new Set(references.filter(ref => ref !== name && entries[ref]?.category === 'types'))];
  if (result.demos) result.example = demos[result.demos[0]];
  return result;
}

function formatInfo(info) {
  const lines = [`${info.name}  [${info.category}]`];
  if (info.deprecated) lines.push(`Deprecated: ${info.deprecated}`);
  for (const text of [info.note, info.import, info.signature, info.registration]) {
    if (text) lines.push(text);
  }
  if (info.exclusive) lines.push(`Required in plugin.json: "exclusive": ["${info.exclusive}"]`);
  if (info.listener) lines.push(`Listener: ${info.listener}`);
  if (info.signatures) lines.push(...info.signatures);
  for (const [label, fields] of [[info.definition || 'Fields', info.fields], [info.propsType || info.renderProps, info.props]]) {
    if (!fields?.length) continue;
    lines.push('', label);
    for (const f of fields) {
      const dep = f.deprecated ? `  [deprecated: ${f.deprecated}]` : '';
      lines.push(`  ${f.name}${f.optional ? '?' : ''}: ${f.type}${dep}`);
    }
  }
  if (info.tokens) lines.push('', 'Tokens', ...Object.values(info.tokens));
  if (info.related?.length) lines.push('', `Related types: ${info.related.join(', ')}`);
  if (info.example) lines.push('', 'Example', info.example);
  if (info.demos) lines.push('', `Demos: ${info.demos.join(', ')}`);
  return lines.join('\n');
}

function query(command, arg) {
  if (command === 'list') {
    if (!arg) return { items: [...categories.keys()].sort() };
    const items = categories.get(arg);
    if (!items) throw new Error(`Unknown category "${arg}". Run lunabox-plugin list for categories.`);
    return { category: arg, items };
  }
  if (!arg) throw new Error(`Expected lunabox-plugin ${command} <${command === 'search' ? 'keyword' : 'name'}>.`);
  if (command === 'info') return describe(arg);
  if (command === 'demo') {
    const name = lookup(Object.keys(demos), arg) ?? entries[lookup(Object.keys(entries), arg)]?.demos?.[0];
    if (!name) throw new Error(`No demo for "${arg}". Run lunabox-plugin list demos.`);
    return { name, source: demos[name] };
  }
  const keyword = arg.toLowerCase();
  const matches = [];
  for (const [category, names] of categories) {
    for (const name of names) {
      const entry = entries[name];
      const fields = entries[entry?.propsType]?.fields ?? entry?.fields ?? [];
      const text = [name, entry?.note, ...fields.map(f => f.name)].join(' ');
      if (text.toLowerCase().includes(keyword)) matches.push({ category, name });
    }
  }
  return { matches };
}

function format(result) {
  if (result.source) return result.source;
  if (result.items) return result.items.join('\n');
  if (result.matches) return result.matches.map(m => `${m.category}  ${m.name}`).join('\n') || 'No matches.';
  if (result.checks) {
    const lines = result.checks.map(c => {
      const where = c.file ? `${c.file}:${c.line}:${c.column} ` : '';
      return `[${c.status}] ${where}${c.code ? c.code + ' ' : ''}${c.message}`;
    });
    if (!result.ok && !result.checks.some(c => c.status === 'error')) {
      lines.push('Strict mode failed because of warnings.');
    }
    return lines.join('\n');
  }
  return formatInfo(result);
}

export function infoCommand(command, args) {
  const json = args.includes('--json');
  try {
    const positional = args.filter(arg => arg !== '--json');
    let result;
    if (command === 'doctor') {
      result = diagnose(positional, icons, entries);
      if (!result.ok) process.exitCode = 1;
    } else {
      if (positional.length > 1 || positional[0]?.startsWith('-')) {
        throw new Error(`Unexpected arguments: ${positional.join(' ')}`);
      }
      result = query(command, positional[0]?.trim());
    }
    console.log(json ? JSON.stringify({ version, ...result }) : format(result));
  } catch (error) {
    if (!json) throw error;
    console.log(JSON.stringify({ version, error: error.message }));
    process.exitCode = 1;
  }
}
