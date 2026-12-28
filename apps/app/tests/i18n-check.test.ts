// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  checkCopy,
  checkFamilies,
  compareLocales,
  findCalledKeys,
  findFixedText,
  findUnused,
  findUsage,
  flatten,
} from '../scripts/i18n-check-lib'

const en = {
  name: 'en-US',
  messages: flatten({ a: { b: 'Hello {name}', c: '{n} wish | {n} wishes' }, d: 'Text' }),
}

describe('the i18n check', () => {
  it('flattens a nested file', () => {
    expect(en.messages).toEqual({ 'a.b': 'Hello {name}', 'a.c': '{n} wish | {n} wishes', d: 'Text' })
  })

  it('finds a missing key, a changed placeholder, a changed plural and an extra key', () => {
    const de = { name: 'de-DE', messages: flatten({ a: { b: 'Hallo {who}', c: '{n} Wunsch' }, extra: 'x' }) }
    const findings = compareLocales(en, [de]).map((f) => `${f.kind}:${f.detail.split(':')[0]}`)
    expect(findings).toEqual(
      expect.arrayContaining(['placeholders:a.b', 'plural:a.c', 'missing:d', 'unknown:extra']),
    )
  })

  it('finds an empty text', () => {
    const empty = { name: 'de-DE', messages: { ...en.messages, d: ' ' } }
    expect(compareLocales(en, [empty]).map((f) => f.kind)).toContain('empty')
  })

  it('finds a key that no code uses and honors a template prefix', () => {
    const usage = findUsage(["t('a.b')", 't(`a.${x}`)'], Object.keys(en.messages))
    expect(findUnused(Object.keys(en.messages), usage).map((f) => f.detail)).toEqual(['d'])
  })

  it('reads the keys of t(), te() and messageKey()', () => {
    expect(findCalledKeys("t('a.b') + te(\"c.d\") + messageKey('e.f') + x.t('no')")).toEqual([
      'a.b',
      'c.d',
      'e.f',
    ])
  })

  it('checks a family against the values of the contract', () => {
    const keys = ['errors.code.one', 'errors.code.extra']
    const findings = checkFamilies(keys, [{ prefix: 'errors.code', values: ['one', 'two'] }])
    expect(findings.map((f) => f.detail)).toEqual(['no text for two', 'extra is not in the contract'])
  })

  it('finds fixed text in a template but not a message key', () => {
    const source = `<template><p>Hello</p><button :aria-label="t('a.b')">{{ t('a.c') }}</button><img alt="A cat"></template>`
    const details = findFixedText('x.vue', source).map((f) => f.detail)
    expect(details).toEqual(['Hello', 'alt="A cat"'])
  })
})

describe.each(['en-US', 'de-DE'])('display copy in %s', (name) => {
  const check = (text: string, landing = false) => checkCopy({ name, messages: { title: text } }, landing)
  it.each([
    'Open My-WISHES.',
    'Willkommen bei my-wishes.de!',
    'WishList', // name-ok: mixed-case fixture for the former product name
    'https://my-wishes.de/ and my-wishes',
    'my-wishes-recovery-codes.txt',
  ])('reports the locale and key for %s', (text) => {
    expect(check(text)).toEqual([{ kind: 'product-name', where: name, detail: 'title' }])
  })
  it.each([
    'Install MiSe',
    'Use TASK build',
    'Build from source',
    'Compile the source code',
    'Quelltext kompilieren',
    'Aus dem Quellcode bauen',
    'Selbst kompilieren',
  ])('limits %s only on the landing page', (text) => {
    expect(check(text)).toEqual([])
    expect(check(text, true)).toEqual([{ kind: 'developer-copy', where: name, detail: 'title' }])
  })
  it('allows commands, addresses, filenames and harmless substrings', () => {
    expect(
      check(
        'My Wishes promises multitasking. https://my-wishes.de/task-test `my-wishes` and `my-wishes reset-password`',
        true,
      ),
    ).toEqual([])
    const file = name === 'en-US' ? 'my-wishes-recovery-codes.txt' : 'my-wishes-wiederherstellungscodes.txt'
    expect(checkCopy({ name, messages: { 'settings.totp.fileName': file } })).toEqual([])
  })
})
