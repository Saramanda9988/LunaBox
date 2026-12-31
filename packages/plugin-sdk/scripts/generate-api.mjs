// Build only. The published CLI reads the snapshots with Node's built-in modules.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import ts from 'typescript';
import { notes, slotNotes } from './notes.mjs';

const root = fileURLToPath(new URL('../', import.meta.url));
const read = (file) => fs.readFileSync(path.join(root, file), 'utf8').replaceAll('\r\n', '\n');
const version = JSON.parse(read('package.json')).version;
const config = ts.readConfigFile(path.join(root, 'tsconfig.json'), ts.sys.readFile);
const { options, fileNames, errors } = ts.parseJsonConfigFileContent(config.config, ts.sys, root);
const program = ts.createProgram(fileNames, options);
const diagnostics = [...errors, ...ts.getPreEmitDiagnostics(program)];
if (diagnostics.length) {
  throw new Error(ts.formatDiagnosticsWithColorAndContext(diagnostics, {
    getCurrentDirectory: () => root, getCanonicalFileName: (name) => name, getNewLine: () => '\n',
  }));
}
const checker = program.getTypeChecker();
const sdk = program.getSourceFile(path.join(root, 'src/index.ts'));
const exports = checker.getExportsOfModule(checker.getSymbolAtLocation(sdk));
const printer = ts.createPrinter({ removeComments: true, newLine: ts.NewLineKind.LineFeed });
const print = (node) => printer.printNode(ts.EmitHint.Unspecified, node, node.getSourceFile())
  .replace(/\s+/g, ' ').replace(/;$/, '').trim();
const entries = Object.create(null);

function deprecatedNote(symbol) {
  const tag = symbol?.getJsDocTags(checker).find((item) => item.name === 'deprecated');
  if (!tag) return undefined;
  const text = ts.displayPartsToString(tag.text).replace(/\s+/g, ' ').trim();
  return text || 'Deprecated.';
}

function add(name, category, details, symbol) {
  if (entries[name]) throw new Error(`Duplicate API name: ${name}`);
  const deprecated = deprecatedNote(symbol);
  entries[name] = { category, ...(deprecated ? { deprecated } : {}), ...details };
}

// Resolve inherited properties, aliases and mapped types such as Omit<LayoutProps, ...>.
function fields(type) {
  return type.getProperties().flatMap((symbol) => symbol.getDeclarations().map((decl) => {
    const name = symbol.name;
    const optional = Boolean(symbol.flags & ts.SymbolFlags.Optional);
    const type = ts.isMethodSignature(decl)
      ? print(ts.factory.createFunctionTypeNode(decl.typeParameters, decl.parameters, decl.type))
      : print(decl.type);
    const deprecated = deprecatedNote(symbol);
    return { name, optional, type, ...(deprecated ? { deprecated } : {}) };
  }));
}

function indexContext(parent, type, parentSymbol) {
  const members = [];
  for (const symbol of type.getProperties()) {
    const name = `${parent}.${symbol.name}`;
    members.push(name);
    const declarations = symbol.getDeclarations();
    const decl = declarations[0];
    if (ts.isPropertySignature(decl) && ts.isTypeLiteralNode(decl.type)) {
      indexContext(name, checker.getTypeAtLocation(decl.type), symbol);
    } else {
      const signatures = declarations.map((member) => `${parent}.${print(member)}`);
      add(name, 'api', { signatures }, symbol);
    }
  }
  add(parent, 'api', { members }, parentSymbol);
}

for (const symbol of exports) {
  const name = symbol.name;
  const decl = symbol.getDeclarations()[0];
  if (ts.isVariableDeclaration(decl) && decl.type && ts.isTypeReferenceNode(decl.type)
      && decl.type.typeName.getText() === 'ComponentFactory') {
    add(name, 'components', { propsType: print(decl.type.typeArguments[0]) }, symbol);
  } else if (ts.isFunctionDeclaration(decl) && /^[A-Z]/.test(name) && decl.type && print(decl.type) === 'VNode'
      && decl.parameters.length > 0 && decl.parameters[0].type) {
    const firstParam = print(decl.parameters[0].type);
    const propsMatch = firstParam.match(/^([A-Z]\w*Props)\b/);
    add(name, 'components', { propsType: propsMatch ? propsMatch[1] : firstParam }, symbol);
  } else if (ts.isFunctionDeclaration(decl) || ts.isVariableDeclaration(decl)) {
    const signature = ts.isVariableDeclaration(decl) ? `const ${print(decl)}` : print(decl).replace(/^export declare /, '');
    add(name, /^use[A-Z]/.test(name) ? 'hooks' : 'helpers', { signatures: [signature] }, symbol);
  } else if (ts.isInterfaceDeclaration(decl) || ts.isTypeAliasDeclaration(decl)) {
    const type = checker.getDeclaredTypeOfSymbol(symbol);
    const category = /Tokens?$|^ColorValue$|^Button(Size|Variant)$/.test(name) ? 'tokens' : 'types';
    const details = ts.isInterfaceDeclaration(decl) ? { fields: fields(type) } : { signature: print(decl) };
    add(name, category, details, symbol);
    if (name === 'Context') indexContext('ctx', type);
    if (name === 'EventMap') {
      for (const event of details.fields) add(event.name, 'events', { listener: event.type });
    }
    if (name === 'SlotName') {
      for (const slot of type.types) {
        if (!slot.isStringLiteral()) throw new Error('SlotName must contain string literals');
        const key = slot.value;
        const page = key.startsWith('page.');
        const definition = page ? 'PageSlotDef' : ({
          'game.launch.compat': 'LaunchCompatSlotDef',
          'settings.cloud.provider': 'CloudProviderSlotDef',
          'app.decoration': 'DecorationOptions',
        }[key] || 'SlotDef');
        const renderProps = { PageSlotDef: 'PageSlotProps', LaunchCompatSlotDef: 'LaunchCompatSlotProps',
          CloudProviderSlotDef: 'CloudProviderSlotProps' }[definition];
        const exclusive = page ? (key === 'page.category' ? 'categories' : key.slice(5))
          : key === 'game.detail.hero' ? 'game' : undefined;
        const note = page
          ? 'Replace the page body. Reserve safeTop for window controls. Return null to show the native page for this visit.'
          : slotNotes[key];
        add(key, 'slots', { definition, renderProps, exclusive, note });
      }
    }
  }
}

// Component props may be aliases (ColumnProps) or interfaces with inherited members (ImageProps).
for (const entry of Object.values(entries)) {
  if (!entry.propsType) continue;
  const props = exports.find((s) => s.name === entry.propsType);
  const target = entries[entry.propsType];
  target.fields ??= fields(checker.getDeclaredTypeOfSymbol(props));
}
for (const [name, note] of Object.entries(notes)) {
  if (!entries[name]) throw new Error(`Unknown documentation target: ${name}`);
  entries[name].note = note;
}

const demos = {};
for (const file of fs.readdirSync(path.join(root, 'demos')).sort()) {
  if (!/\.tsx?$/.test(file)) continue;
  const name = path.parse(file).name;
  const source = read(`demos/${file}`);
  const [header, ...lines] = source.split('\n');
  const targets = header.match(/^\/\/ Demo: (.+)$/)?.[1].split(', ') ?? [];
  if (!targets.length) throw new Error(`Missing demo targets: ${file}`);
  for (const target of targets) {
    if (!entries[target]) throw new Error(`Unknown demo target: ${target}`);
    (entries[target].demos ??= []).push(name);
  }
  demos[name] = lines.join('\n').trim();
}

const icons = fs.readdirSync(path.join(root, '../../apps/desktop/ui/assets/icons'))
  .filter((name) => name.endsWith('.svg')).map((name) => name.slice(0, -4)).sort();
const catalog = [`# LunaBox plugin SDK ${version}`, '',
  'Run lunabox-plugin info <name> --json for signatures, or demo <name> for a complete example.',
  'The offline catalog is in api.json. Built-in icon names are in icons.json.'];
for (const category of [...new Set(Object.values(entries).map((e) => e.category)), 'demos', 'icons'].sort()) {
  const names = category === 'icons' ? icons : category === 'demos' ? Object.keys(demos)
    : Object.keys(entries).filter((name) => entries[name].category === category);
  catalog.push('', `## ${category}`, '', names.sort().join(', '));
}

fs.mkdirSync(path.join(root, 'docs'), { recursive: true });
for (const [file, content] of Object.entries({
  'api.json': JSON.stringify({ version, entries, demos }, null, 2),
  'icons.json': JSON.stringify(icons, null, 2),
  'llms.txt': catalog.join('\n'),
})) {
  const dest = path.join(root, 'docs', file);
  if (process.argv.includes('--check')) {
    if (!fs.existsSync(dest) || read(`docs/${file}`) !== content + '\n') {
      throw new Error(`Stale ${file}. Run npm run generate:api.`);
    }
  } else {
    fs.writeFileSync(dest, content + '\n');
  }
}

const skillRel = 'skills/lunabox-plugin/SKILL.md';
const skillPath = path.join(root, skillRel);
if (!fs.existsSync(skillPath)) {
  throw new Error(`Missing ${skillRel}.`);
}
const currentSkill = read(skillRel);
const nextSkill = currentSkill
  .replace(/^(\s*sdk-version:\s*)"[^"]+"$/m, `$1"${version}"`)
  .replace(/^(This skill targets `lunabox` SDK `)[^`]+(`\.)/m, `$1${version}$2`);
if (!nextSkill.includes(`sdk-version: "${version}"`) || !nextSkill.includes(`This skill targets \`lunabox\` SDK \`${version}\`.`)) {
  throw new Error(`Missing SDK version markers in ${skillRel}.`);
}
if (process.argv.includes('--check')) {
  if (currentSkill !== nextSkill) {
    throw new Error(`Stale ${skillRel}. Run npm run generate:api.`);
  }
} else if (currentSkill !== nextSkill) {
  fs.writeFileSync(skillPath, nextSkill);
}
