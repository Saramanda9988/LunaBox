import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { DEFAULT_SOURCE, englishDescription, resolveSkillInstall } from '../bin/init.mjs';

test('init prefers US English, then generic English, then other English locales', () => {
  const descriptions = { 'zh-CN': '游戏笔记', 'en-GB': 'Game journal', en: 'Notes' };
  assert.equal(englishDescription({ ...descriptions, 'en-US': 'Game notes' }), 'Game notes');
  assert.equal(englishDescription(descriptions), 'Notes');
  assert.equal(englishDescription({ ...descriptions, en: ' ' }), 'Game journal');
});

test('init shows only the template name when no English description is available', () => {
  assert.equal(englishDescription({ 'zh-CN': '游戏笔记' }), '');
  assert.equal(englishDescription('游戏笔记'), '');
  assert.equal(englishDescription(undefined), '');
});

test('skills prefers npx skills sync when the installed lunabox package bundles the skill', t => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'lunabox-skills-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));

  assert.deepEqual(resolveSkillInstall(dir, { yes: true }), {
    mode: 'add',
    args: ['-y', 'skills', 'add', DEFAULT_SOURCE, '-y'],
    retry: `npx skills add ${DEFAULT_SOURCE}`,
  });

  const bundled = path.join(dir, 'node_modules', 'lunabox', 'skills', 'lunabox-plugin');
  fs.mkdirSync(bundled, { recursive: true });
  fs.writeFileSync(path.join(bundled, 'SKILL.md'), '---\nname: lunabox-plugin\ndescription: test\n---\n');

  assert.deepEqual(resolveSkillInstall(dir, {}), {
    mode: 'sync',
    args: ['-y', 'skills', 'sync'],
    retry: 'npx skills sync',
  });
  assert.deepEqual(resolveSkillInstall(dir, { yes: true }), {
    mode: 'sync',
    args: ['-y', 'skills', 'sync', '-y'],
    retry: 'npx skills sync',
  });
  assert.deepEqual(resolveSkillInstall(dir, { source: 'owner/custom' }), {
    mode: 'add',
    args: ['-y', 'skills', 'add', 'owner/custom'],
    retry: 'npx skills add owner/custom',
  });
});
