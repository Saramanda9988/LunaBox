import assert from 'node:assert/strict';
import test from 'node:test';
import { englishDescription } from '../bin/init.mjs';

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
