// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'vitest'
import { checkLandingCopy } from '../e2e/copy'

test('visible names beside links and commands still count', () => {
  expect(
    checkLandingCopy('en-US', {
      body: 'https://example.org/help WiShLiSt', // name-ok: detect the former product spelling
      title: '`my-wishes help` MyWishes', // name-ok: detect a malformed name
    }),
  ).toEqual(['en-US body: product name', 'en-US title: product name'])
})

test('links and inline commands can contain technical names', () => {
  expect(
    checkLandingCopy('en-US', { body: 'My Wishes https://example.org/my-wishes `my-wishes help`' }),
  ).toEqual([])
})

test.each([
  ['en-US', 'Build from\nthe source'],
  ['de-DE', 'Aus dem Quellcode bauen'],
  ['en-US', 'Run mise'],
  ['de-DE', 'Starte task'],
])('rejects developer instructions in %s: %s', (locale, title) => {
  expect(checkLandingCopy(locale, { title })).toEqual([`${locale} title: developer instructions`])
})
