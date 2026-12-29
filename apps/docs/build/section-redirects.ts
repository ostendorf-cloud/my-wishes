// SPDX-License-Identifier: Apache-2.0

import { readdir, readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { brotliCompressSync, gzipSync } from 'node:zlib'

const refresh = /(<meta http-equiv=["']refresh["'] content=["']0;\s*url=)([^"']+)/i
const script =
  /(<script>\s*location\.replace\(["'])([^"']+)(?=["']\s*\+\s*location\.search\s*\+\s*location\.hash\))/

export async function fixSectionRedirects(publicDir: string, baseURL: string) {
  const base = baseURL.replace(/\/+$/, '')
  if (!base) return

  function withBase(match: string, prefix: string, target: string) {
    if (!target.startsWith('/') || target.startsWith('//')) return match
    const path = target.split(/[?#]/, 1)[0]
    return path === base || path.startsWith(base + '/') ? match : prefix + base + target
  }

  const files = new Set(await readdir(publicDir, { recursive: true }))
  for (const file of files) {
    if (!file.endsWith('.html')) continue
    const path = join(publicDir, file)
    const html = await readFile(path, 'utf8')
    if (!refresh.test(html) || !script.test(html)) continue
    const fixed = html.replace(refresh, withBase).replace(script, withBase)
    if (fixed === html) continue

    await writeFile(path, fixed)
    if (files.has(file + '.gz')) await writeFile(path + '.gz', gzipSync(fixed))
    if (files.has(file + '.br')) await writeFile(path + '.br', brotliCompressSync(fixed))
  }
}
