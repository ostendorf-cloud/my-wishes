// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test, type TestContext } from 'node:test'
import { brotliCompressSync, brotliDecompressSync, gunzipSync, gzipSync } from 'node:zlib'
import { fixSectionRedirects } from '../build/section-redirects.ts'

async function fixture(t: TestContext, html: string) {
  const dir = await mkdtemp(join(tmpdir(), 'sections-'))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const folder = join(dir, 'de-DE', 'guides')
  await mkdir(folder, { recursive: true })
  const file = join(folder, 'index.html')
  await writeFile(file, html)
  return { dir, folder, file }
}

const refresh = (url: string) => `<meta http-equiv="refresh" content="0; url=${url}">`
const script = (url: string) => `<script>location.replace('${url}'+location.search+location.hash)</script>`
const page = (js: string, meta = js) => `<html><head>${script(js)}${refresh(meta)}</head></html>`
const target = '/de-DE/guides/article?lang=de#one'

test('both targets and existing compressed copies keep the base exactly once', async (t) => {
  const html = page(target)
  const { dir, file } = await fixture(t, html)
  await writeFile(file + '.gz', gzipSync(html))
  await writeFile(file + '.br', brotliCompressSync(html))
  for (const base of ['/docs///', '/docs']) {
    await fixSectionRedirects(dir, base)
    const bytes = await readFile(file)
    assert.equal(bytes.toString(), page('/docs' + target))
    assert.deepEqual(gunzipSync(await readFile(file + '.gz')), bytes)
    assert.deepEqual(brotliDecompressSync(await readFile(file + '.br')), bytes)
  }
})

for (const [name, base, html, expected] of [
  ['based script', '/docs/', page('/docs/a', '/b'), page('/docs/a', '/docs/b')],
  ['based refresh', '/docs', page('/a', '/docs?x'), page('/docs/a', '/docs?x')],
  ['similar prefix', '/docs/', page('/docs-old/a'), page('/docs/docs-old/a')],
  ['image base', '/__ss_base__/', page(target), page('/__ss_base__' + target)],
  ['root', '/', page(target)],
  ['external targets', '/docs/', page('//example.org/a', 'https://example.org/b')],
  ['ordinary page', '/docs/', '<a href="/guides">Guides</a>'],
  ['refresh only', '/docs/', refresh(target)],
  ['script only', '/docs/', script(target)],
]) {
  test(`${name} without compressed copies`, async (t) => {
    const { dir, folder, file } = await fixture(t, html)
    await fixSectionRedirects(dir, base)
    assert.equal(await readFile(file, 'utf8'), expected ?? html)
    assert.deepEqual(await readdir(folder), ['index.html'])
  })
}
