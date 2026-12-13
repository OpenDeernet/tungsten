import assert from 'node:assert/strict';
import { test } from 'node:test';

import { isTranslations, pick, setContentLocales, textOf } from '../src/contentLocale.ts';

test('isTranslations tells a locale → text object from other values', () => {
    assert.ok(isTranslations({ en: 'Hi', tr: 'Merhaba' }));
    assert.ok(isTranslations({}));
    for (const v of [null, 'Hi', 3, ['en'], { en: 3 }, { en: 'Hi', n: null }]) assert.ok(!isTranslations(v), JSON.stringify(v));
});

test('pick falls back to the default language, then any', () => {
    assert.equal(pick({ en: 'Hi', tr: 'Merhaba' }, 'tr', 'en'), 'Merhaba');
    assert.equal(pick({ en: 'Hi', tr: '' }, 'tr', 'en'), 'Hi');
    assert.equal(pick({ de: 'Hallo' }, 'tr', 'en'), 'Hallo');
    assert.equal(pick({}, 'tr', 'en'), '');
});

test('textOf is one line of text', () => {
    setContentLocales(['en', 'tr']);
    assert.equal(textOf(null), '');
    assert.equal(textOf(undefined), '');
    assert.equal(textOf(42), '42');
    assert.equal(textOf({ en: 'Hi', tr: 'Merhaba' }), 'Hi');
});
