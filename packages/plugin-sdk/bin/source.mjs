// Static checks for the plugin entry and its local imports. Never evaluate plugin code.
import fs from 'node:fs';
import { createRequire, isBuiltin } from 'node:module';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const unavailable = new Set([
  'window', 'document', 'localStorage', 'sessionStorage', 'navigator', 'location', 'history',
  'WebSocket', 'EventSource', 'XMLHttpRequest', 'indexedDB', 'requestAnimationFrame',
  'cancelAnimationFrame', 'process', 'require', '__dirname', '__filename', 'module', 'exports',
]);
const captions = new Set(['title', 'label', 'text', 'placeholder', 'description', 'message', 'confirmText', 'cancelText']);
const sdk = fileURLToPath(new URL('../src/', import.meta.url));

function compiler(root) {
  const req = createRequire(import.meta.url);
  const file = req.resolve('typescript', { paths: [root, sdk] });
  return req(file);
}

function readLocales(files) {
  const locales = new Map();
  for (const file of files ?? []) {
    if (!/^locales\/[^/]+\.json$/i.test(file.relPath)) continue;
    const strings = new Map();
    function flatten(object, prefix = '') {
      for (const [name, value] of Object.entries(object)) {
        const key = prefix + name;
        if (typeof value === 'string' && value) strings.set(key, value);
        else if (value && typeof value === 'object' && !Array.isArray(value)) flatten(value, key + '.');
      }
    }
    flatten(JSON.parse(fs.readFileSync(file.absPath, 'utf8')));
    locales.set(path.basename(file.relPath).slice(0, -5), strings);
  }
  return locales;
}

function project(ts, root, entry) {
  const configPath = path.join(root, 'tsconfig.json');
  const config = fs.existsSync(configPath) ? ts.readConfigFile(configPath, ts.sys.readFile) : { config: {} };
  if (config.error) throw new Error(ts.flattenDiagnosticMessageText(config.error.messageText, '\n'));
  const parsed = ts.parseJsonConfigFileContent(config.config, ts.sys, root, undefined, configPath);
  const options = {
    target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext, moduleResolution: ts.ModuleResolutionKind.Bundler,
    jsx: ts.JsxEmit.ReactJSX, jsxImportSource: 'lunabox', skipLibCheck: true,
    ...parsed.options, allowJs: true, noEmit: true,
  };
  // A checkout can inspect a template before it has a local SDK installation.
  if (!ts.resolveModuleName('lunabox', entry, options, ts.sys).resolvedModule) {
    options.paths = { lunabox: [path.join(sdk, 'index.ts')], 'lunabox/jsx-runtime': [path.join(sdk, 'jsx-runtime.ts')], ...options.paths };
  }
  const rootNames = [entry, ...parsed.fileNames.filter(f => /\.d\.[cm]?ts$/.test(f))];
  const program = ts.createProgram({ rootNames, options });
  return { program, errors: parsed.errors.filter(d => d.code !== 18003) };
}

export function checkSource({ root, manifest, entry, icons, entries, files }) {
  const main = files?.find(file => file.relPath === manifest.main);
  const input = entry || main?.absPath;
  if (!input) return [{ status: 'error', code: 'source-entry', message: 'No plugin source or JavaScript entry found.' }];
  let ts;
  try {
    ts = compiler(root);
  } catch (error) {
    if (error.code !== 'MODULE_NOT_FOUND') throw error;
    throw new Error('Source checks require TypeScript. Install the plugin development dependencies or run npm install -D typescript.');
  }
  const { program, errors } = project(ts, root, input);
  const checker = program.getTypeChecker();
  const locales = readLocales(files);
  const checks = [];
  const pages = new Set();
  if (!files) checks.push({ status: 'skip', message: 'Fix runtime file errors to check translation keys.' });

  function report(status, code, message, file, offset) {
    const check = { status, code, message };
    if (file && offset !== undefined) {
      const { line, character } = file.getLineAndCharacterOfPosition(offset);
      Object.assign(check, { file: path.relative(root, file.fileName).split(path.sep).join('/'), line: line + 1, column: character + 1 });
    }
    checks.push(check);
  }
  function issue(node, code, message, status = 'error') {
    report(status, code, message, node.getSourceFile(), node.getStart());
  }
  for (const diagnostic of [...errors, ...ts.getPreEmitDiagnostics(program)]) {
    report(diagnostic.category === ts.DiagnosticCategory.Error ? 'error' : 'warn', `TS${diagnostic.code}`,
      ts.flattenDiagnosticMessageText(diagnostic.messageText, '\n'), diagnostic.file, diagnostic.start);
  }

  const source = program.getSourceFile(input);
  if (!source) throw new Error(`Cannot load source entry ${input}.`);
  const module = checker.getSymbolAtLocation(source);
  const apply = module && checker.getExportsOfModule(module).find(s => s.name === 'apply');
  if (!apply || !checker.getTypeOfSymbolAtLocation(apply, source).getCallSignatures().length) {
    issue(source, 'entry-export', 'Export a named function apply(ctx) from the plugin entry.');
  }

  // Resolve imports, aliases and simple const initializers without guessing dynamic values.
  function declaration(node) {
    let symbol = ts.isShorthandPropertyAssignment(node.parent)
      ? checker.getShorthandAssignmentValueSymbol(node.parent)
      : checker.getSymbolAtLocation(node);
    if (symbol?.flags & ts.SymbolFlags.Alias) symbol = checker.getAliasedSymbol(symbol);
    return symbol?.valueDeclaration;
  }
  function unwrap(node) {
    while (node && (ts.isAsExpression(node) || ts.isParenthesizedExpression(node) || ts.isSatisfiesExpression(node)
      || ts.isNonNullExpression(node) || ts.isJsxExpression(node))) node = node.expression;
    return node;
  }
  function initializer(decl) {
    if (decl && ts.isVariableDeclaration(decl) && (decl.parent.flags & ts.NodeFlags.Const)) return decl.initializer;
  }
  function literals(node, visit, depth = 0) {
    node = unwrap(node);
    if (!node || depth > 8) return;
    if (ts.isStringLiteralLike(node)) visit(node.text);
    else if (ts.isConditionalExpression(node)) {
      literals(node.whenTrue, visit, depth + 1);
      literals(node.whenFalse, visit, depth + 1);
    } else if (ts.isIdentifier(node)) {
      literals(initializer(declaration(node)), visit, depth + 1);
    } else if (ts.isPropertyAccessExpression(node) || ts.isElementAccessExpression(node)) {
      const type = checker.getTypeAtLocation(node);
      if (type.isStringLiteral()) visit(type.value);
    }
  }
  function reference(node, depth = 0) {
    node = unwrap(node);
    if (!node || depth > 8) return '';
    const next = child => reference(child, depth + 1);
    if (ts.isPropertyAccessExpression(node)) return next(node.expression) + '.' + node.name.text;
    if (ts.isElementAccessExpression(node) && ts.isStringLiteralLike(node.argumentExpression)) {
      return next(node.expression) + '.' + node.argumentExpression.text;
    }
    if (!ts.isIdentifier(node)) return '';
    const decl = declaration(node);
    if (!decl) return node.text;
    if (ts.isParameter(decl) && (node.text === 'ctx' || checker.getTypeAtLocation(node).symbol?.name === 'Context'
        || (decl.parent.name?.getText() === 'apply' && decl.parent.parameters[0] === decl))) return 'ctx';
    if (ts.isBindingElement(decl) && ts.isVariableDeclaration(decl.parent.parent)) {
      return next(decl.parent.parent.initializer) + '.' + (decl.propertyName ?? node).getText();
    }
    const value = ts.isFunctionDeclaration(decl) ? decl : unwrap(initializer(decl));
    if (!value) return '';
    if (ts.isFunctionLike(value) && value.body) {
      // Only follow wrappers that forward the key unchanged, not prefixing helpers.
      const body = value.body;
      const call = ts.isBlock(body) && body.statements.length === 1 && ts.isReturnStatement(body.statements[0])
        ? body.statements[0].expression : body;
      if (call && ts.isCallExpression(call) && call.arguments[0] && ts.isIdentifier(call.arguments[0])
          && call.arguments[0].text === value.parameters[0]?.name.getText()
          && next(call.expression) === 'ctx.i18n.t') return 'ctx.i18n.t';
      return '';
    }
    return next(value);
  }
  function sdkName(node) {
    const decl = declaration(node);
    if (decl && (ts.isVariableDeclaration(decl) || ts.isFunctionDeclaration(decl))) {
      const file = decl.getSourceFile().fileName;
      if (file === path.join(sdk, 'index.ts') || /[/\\]lunabox[/\\]src[/\\]index\.ts$/.test(file)) return decl.name?.getText();
    }
    if (!decl && ts.isIdentifier(node)) return node.text;
    return '';
  }

  function checkIcon(node) {
    literals(node, name => {
      if (!name || icons.includes(name)) return;
      const base = name.replace(/-outline$/, '');
      const suggestion = [base, base + '-outline'].find(candidate => icons.includes(candidate));
      const hint = suggestion ? `Did you mean "${suggestion}"?` : 'Run lunabox-plugin list icons.';
      issue(node, 'unknown-icon', `Unknown built-in icon "${name}". ${hint}`);
    });
  }
  function checkText(node) {
    const literal = unwrap(node);
    if (!literal) return;
    if (ts.isConditionalExpression(literal)) {
      checkText(literal.whenTrue);
      checkText(literal.whenFalse);
    } else if ((ts.isStringLiteralLike(literal) && /\p{L}/u.test(literal.text))
        || (ts.isTemplateExpression(literal) && [literal.head, ...literal.templateSpans.map(s => s.literal)].some(s => /\p{L}/u.test(s.text)))) {
      issue(node, 'hardcoded-text', 'Move this UI string into locales and use ctx.i18n.t().', 'warn');
    }
  }
  function checkTranslation(node, args) {
    if (!files) return;
    literals(node, key => {
      const missing = [];
      const placeholders = new Set();
      const formats = new Set();
      for (const [locale, bundle] of locales) {
        const value = bundle.get(key);
        if (!value) {
          missing.push(locale);
          continue;
        }
        const names = [...value.matchAll(/\{([\w.-]+)\}/g)].map(m => m[1]);
        for (const name of names) placeholders.add(name);
        formats.add([...new Set(names)].sort().join(','));
      }
      if (!locales.size || missing.length) {
        const where = locales.size ? missing.join(', ') : 'locales/*.json';
        issue(node, 'missing-translation', `Missing translation "${key}" in ${where}.`, 'warn');
      }
      if (formats.size > 1) issue(node, 'translation-format', `Placeholder names differ across translations of "${key}".`, 'warn');
      if (args && (!ts.isObjectLiteralExpression(args) || hasDynamicKeys(args))) return;
      for (const name of placeholders) {
        if (!args?.properties.some(p => p.name?.text === name)) {
          issue(node, 'translation-argument', `Translation "${key}" expects {${name}}.`, 'warn');
        }
      }
    });
  }

  function hasDynamicKeys(object) {
    return object.properties.some(p => ts.isSpreadAssignment(p) || ts.isComputedPropertyName(p.name));
  }
  function checkSlot(call) {
    const [slot, def] = call.arguments;
    literals(slot, name => {
      const entry = entries[name];
      if (entry?.category !== 'slots') {
        issue(slot, 'unknown-slot', `Unknown slot "${name}". Run lunabox-plugin list slots.`);
        return;
      }
      if (entry.exclusive && !manifest.exclusive?.includes(entry.exclusive)) {
        issue(slot, 'slot-exclusive', `Slot "${name}" requires "exclusive": ["${entry.exclusive}"] in plugin.json.`);
      }
      if (name.startsWith('page.')) {
        if (pages.has(name)) issue(slot, 'duplicate-page', `Only one registration of "${name}" may be active.`, 'warn');
        pages.add(name);
      }
      if (!def || !ts.isObjectLiteralExpression(def)) return;
      const props = def.properties;
      if (hasDynamicKeys(def)) return;
      const id = props.find(p => p.name?.text === 'id');
      if (!id || (id.initializer && ts.isStringLiteralLike(id.initializer) && !id.initializer.text.trim())) {
        issue(id ?? def, 'slot-id', `Slot "${name}" needs a non-empty id.`);
      }
      if (entry.renderProps && !props.some(p => p.name?.text === 'render')) {
        issue(def, 'slot-render', `Slot "${name}" needs a render function.`);
      }
    });
  }

  function checkModule(node) {
    if (!node || !ts.isStringLiteralLike(node)) return;
    const name = node.text;
    if (name !== 'node:buffer' && (name.startsWith('node:') || isBuiltin(name))) {
      issue(node, 'runtime-module', `Module "${name}" is unavailable in LunaBox. Use the host APIs or node:buffer.`);
    } else if (/^(react|react-dom)(\/|$)/.test(name)) {
      issue(node, 'runtime-react', 'Import native components and hooks from "lunabox".');
    }
  }
  function checkGlobal(node) {
    const parent = node.parent;
    if (ts.isTypeOfExpression(parent) || ts.isPartOfTypeNode(node)) return;
    if (ts.isPropertyAccessExpression(parent) && parent.name === node) {
      if (parent.expression.getText() !== 'globalThis' || ts.isTypeOfExpression(parent.parent)) return;
    } else {
      const shorthand = ts.isShorthandPropertyAssignment(parent);
      if (!shorthand && (ts.isDeclarationName(node) || !ts.isInExpressionContext(node))) return;
      const symbol = shorthand ? checker.getShorthandAssignmentValueSymbol(parent) : checker.getSymbolAtLocation(node);
      if (symbol?.declarations?.some(d => !d.getSourceFile().isDeclarationFile)) return;
    }
    issue(node, 'runtime-global', `Global "${node.text}" is unavailable in LunaBox.`);
  }
  function checkHook(call) {
    for (let child = call, p = child.parent; p; child = p, p = p.parent) {
      if (ts.isFunctionLike(p)) {
        if (p.name?.getText() === 'apply') issue(call, 'hook-scope', 'Move hooks from apply into a component render.');
        return;
      }
      if ((ts.isIfStatement(p) && p.expression !== child) || (ts.isConditionalExpression(p) && p.condition !== child) || ts.isCaseBlock(p)
          || ts.isIterationStatement(p, false) || (ts.isBinaryExpression(p) && p.right === child &&
          ['&&', '||', '??'].includes(p.operatorToken.getText()))) {
        issue(call, 'hook-order', 'Call hooks in the same order on every render, outside branches and loops.');
        return;
      }
    }
    issue(call, 'hook-scope', 'Call hooks inside a component render.');
  }
  const deprecatedPropsCache = new Map();
  function deprecatedProps(owner) {
    if (deprecatedPropsCache.has(owner)) return deprecatedPropsCache.get(owner);
    const entry = entries[owner];
    const fieldList = entries[entry?.propsType]?.fields ?? entry?.fields ?? [];
    const map = new Map();
    for (const f of fieldList) {
      if (f.deprecated) map.set(f.name, f.deprecated);
    }
    deprecatedPropsCache.set(owner, map);
    return map;
  }
  function checkDeprecatedApi(node, name) {
    const reason = entries[name]?.deprecated;
    if (reason) issue(node, 'deprecated-api', `"${name}" is deprecated: ${reason}`, 'warn');
  }
  function checkDeprecatedProp(owner, key, node) {
    const reason = deprecatedProps(owner).get(key);
    if (reason) issue(node, 'deprecated-prop', `Prop "${key}" on ${owner} is deprecated: ${reason}`, 'warn');
  }
  function checkProp(owner, key, value, keyNode = value) {
    checkDeprecatedProp(owner, key, keyNode);
    if (key === 'icon' || (owner === 'Icon' && (key === 'name' || key === 'fallback'))) checkIcon(value);
    if (captions.has(key)) checkText(value);
    if (key === 'className' || key === 'style') issue(value, 'runtime-css', 'Use native layout props and theme tokens instead of CSS.');
  }
  function checkObjectProp(prop) {
    const object = prop.parent;
    const key = prop.name.text;
    const value = prop.initializer ?? prop.name;
    if (ts.isCallExpression(object.parent)) {
      const fn = object.parent.expression;
      const callee = sdkName(fn);
      if (entries[callee]?.category === 'components') return checkProp(callee, key, value, prop.name);
      if (['h', 'jsx', 'jsxs'].includes(callee) && object.parent.arguments[1] === object) {
        const component = sdkName(object.parent.arguments[0]);
        if (entries[component]?.category === 'components') return checkProp(component, key, value, prop.name);
      }
      const service = reference(fn);
      if (['ctx.ui.slot', 'ctx.config.define', 'ctx.ui.confirm', 'ctx.ui.select', 'ctx.ui.prompt', 'ctx.window.open',
        'ctx.metadata.registerSource'].includes(service)) return checkProp(service, key, value, prop.name);
    }
    // Nested menu items and config fields have contextual SDK types. Theme brand icons are files.
    const type = checker.getContextualType(object)?.symbol?.name;
    if (type && deprecatedProps(type).has(key)) checkDeprecatedProp(type, key, prop.name);
    if (!captions.has(key) && !['icon', 'name', 'fallback', 'className', 'style'].includes(key)) return;
    if (['DropdownMenuItem', 'ConfigFieldSchema', 'SelectOption', 'TabItem', 'SlotDef', 'HeroBannerMetaItem'].includes(type)) {
      checkProp(type, key, value, prop.name);
    }
  }
  function visit(node) {
    if (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) {
      const clause = node.importClause ?? node;
      const bindings = clause.namedBindings ?? clause.exportClause;
      const onlyTypes = !clause.name && bindings?.elements?.length && bindings.elements.every(el => el.isTypeOnly);
      if (!clause.isTypeOnly && !onlyTypes) checkModule(node.moduleSpecifier);
    } else if (ts.isImportEqualsDeclaration(node) && !node.isTypeOnly && ts.isExternalModuleReference(node.moduleReference)) {
      checkModule(node.moduleReference.expression);
    } else if (ts.isElementAccessExpression(node) && ts.isIdentifier(node.expression) && node.expression.text === 'globalThis'
        && ts.isStringLiteralLike(node.argumentExpression) && unavailable.has(node.argumentExpression.text)
        && !ts.isTypeOfExpression(node.parent)) {
      issue(node, 'runtime-global', `Global "${node.argumentExpression.text}" is unavailable in LunaBox.`);
    } else if (ts.isCallExpression(node)) {
      const fn = node.expression;
      if (fn.kind === ts.SyntaxKind.ImportKeyword) checkModule(node.arguments[0]);
      const name = reference(fn);
      // JavaScript and untyped Context parameters can bypass TS2339.
      if (name.startsWith('ctx.') && !entries[name] && ts.isPropertyAccessExpression(fn)
          && entries[name.slice(0, name.lastIndexOf('.'))]?.members
          && (checker.getTypeAtLocation(fn.expression).flags & ts.TypeFlags.Any)) {
        issue(fn, 'unknown-api', `Unknown host method "${name}". Run lunabox-plugin list api.`);
      }
      if (name === 'ctx.ui.slot') checkSlot(node);
      if (name === 'ctx.i18n.t') checkTranslation(node.arguments[0], node.arguments[1]);
      if (name === 'ctx.ui.toast') checkText(node.arguments[0]);
      if (name.startsWith('ctx.')) checkDeprecatedApi(fn, name);
      const callee = sdkName(fn);
      if (callee) {
        checkDeprecatedApi(fn, callee);
        if (['h', 'jsx', 'jsxs'].includes(callee) && node.arguments[0]) {
          const target = sdkName(node.arguments[0]);
          if (target) checkDeprecatedApi(node.arguments[0], target);
        }
      }
      if (entries[callee]?.category === 'hooks') checkHook(node);
    } else if (ts.isJsxOpeningLikeElement(node)) {
      const tag = node.tagName;
      if (ts.isIdentifier(tag) && /^[a-z]/.test(tag.text)) {
        issue(tag, 'runtime-dom', `Unsupported intrinsic element <${tag.text}>. Use LunaBox components.`);
      }
      const component = sdkName(tag);
      if (entries[component]?.category === 'components') {
        checkDeprecatedApi(tag, component);
        for (const attr of node.attributes.properties) {
          if (ts.isJsxAttribute(attr)) checkProp(component, attr.name.text, attr.initializer ?? attr, attr.name);
        }
      }
    } else if (ts.isJsxText(node) && /\p{L}/u.test(node.text)) {
      issue(node, 'hardcoded-text', 'Localize visible text with ctx.i18n.t().', 'warn');
    } else if (ts.isPropertyAssignment(node) || ts.isShorthandPropertyAssignment(node)) {
      checkObjectProp(node);
    } else if (ts.isIdentifier(node) && unavailable.has(node.text)) {
      checkGlobal(node);
    }
    ts.forEachChild(node, visit);
  }

  const sources = program.getSourceFiles().filter(file => !file.isDeclarationFile &&
    !program.isSourceFileFromExternalLibrary(file) && !file.fileName.startsWith(sdk) &&
    !path.relative(root, file.fileName).startsWith('..' + path.sep));
  for (const file of sources) visit(file);
  if (!checks.length) {
    checks.push({ status: 'ok', message: `Checked ${sources.length} source file${sources.length === 1 ? '' : 's'}.` });
  }
  return checks;
}
