// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict'
import { test } from 'node:test'
import { onlyLocales, pageOf, withAlternates } from '../build/sitemap-alternates.ts'

const locales = ['en-US', 'de-DE']
const o = 'https://__ss_origin__.invalid'

const entry = (loc: string, links = '') => `<url>\n        <loc>${loc}</loc>${links}\n    </url>`

test('pageOf names the page and its language, also with doubled base paths', () => {
  assert.deepEqual(pageOf(`${o}/__ss_base__/__ss_base__/de-DE/guides/x`, locales), {
    key: `${o}/guides/x`,
    locale: 'de-DE',
  })
  assert.deepEqual(pageOf(`${o}/en-US/guides/x`, locales), { key: `${o}/guides/x`, locale: 'en-US' })
})

test('localized redirects never become locations or alternates', () => {
  const intro = '/getting-started/what-is-my-wishes'
  for (const prefix of ['', '/__ss_base__', '/__ss_base__/__ss_base__']) {
    const files = new Map<string, string>()
    for (const locale of locales) {
      const root = `${o}${prefix}/${locale}`
      const redirects = ['', '/', '///'].map((suffix) => entry(root + suffix)).join('')
      files.set(locale, redirects + entry(root + intro))
    }
    for (const xml of withAlternates(files, locales, 'en-US').values()) {
      assert.equal(xml.match(/<loc>/g)?.length, 1)
      assert.equal(xml.match(/href=/g)?.length, 3)
      for (const lang of [...locales, 'x-default']) {
        const locale = lang === 'x-default' ? 'en-US' : lang
        assert.ok(xml.includes(`href="${o}${prefix}/${locale}${intro}" hreflang="${lang}"`))
      }
    }
  }
})

test('pageOf finds no page in an address without a language', () => {
  assert.equal(pageOf(`${o}/guides/x`, locales), undefined)
  assert.equal(pageOf(`${o}/`, locales), undefined)
})

test('withAlternates gives every address the links of all its languages and x-default', () => {
  const files = new Map([
    [
      'en',
      `<urlset>${entry(`${o}/en-US/api/auth`)}${entry(`${o}/en-US/guides/x`)}${entry(`${o}/guides/x`)}</urlset>`,
    ],
    ['de', `<urlset>${entry(`${o}/de-DE/api/auth`)}</urlset>`],
  ])
  const out = withAlternates(files, locales, 'en-US')
  const english = out.get('en') ?? ''
  assert.match(english, new RegExp(`href="${o}/de-DE/api/auth" hreflang="de-DE"`))
  assert.match(english, new RegExp(`href="${o}/en-US/api/auth" hreflang="x-default"`))
  // A page without a German version has no German link.
  const guide = english.split('</url>')[1] ?? ''
  assert.doesNotMatch(guide, /de-DE/)
  assert.match(out.get('de') ?? '', new RegExp(`href="${o}/en-US/api/auth" hreflang="en-US"`))
  // An address without a language is no page and is dropped.
  assert.doesNotMatch(english, new RegExp(`<loc>${o}/guides/x</loc>`))
})

test('onlyLocales keeps the sitemaps of the languages of the site', () => {
  const sitemap = (name: string) =>
    `\n    <sitemap>\n        <loc>${o}/__sitemap__/${name}.xml</loc>\n    </sitemap>`
  const index = `<sitemapindex>${['en-GB', 'en-US', 'de-DE', 'pt-PT'].map(sitemap).join('')}\n</sitemapindex>`
  const fixed = onlyLocales(index, locales)
  assert.match(fixed, /en-US/)
  assert.match(fixed, /de-DE/)
  assert.doesNotMatch(fixed, /en-GB|pt-PT/)
})
