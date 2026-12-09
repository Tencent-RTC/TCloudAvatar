#!/usr/bin/env node
/**
 * 起一个极简静态服务跑验证页，并把 `/api/avatar` 同源代理到控制端点。
 *
 * ⚠️ 代理是为了避开浏览器 CORS：页面只打自己的 origin。
 * ⚠️ 代理按**区域**分路径：验证页选了哪个区域，请求就落到对应的后端。
 *    `AVATAR_ENDPOINT_CN` / `AVATAR_ENDPOINT_GLOBAL` 可覆盖目标地址（默认与 SDK 内置一致）。
 *    旧的 `/api/avatar` 单一前缀仍保留，按中国大陆后端转发。
 */

import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, resolve, extname, normalize } from 'node:path'

// ⚠️ 交付包不含 src/，默认端点在此写死（构建期取自 src/core/constants.js）
const DEFAULT_ENDPOINT = 'https://aieffect-cn-api.musiclibservice.com'
const DEFAULT_ENDPOINT_GLOBAL = 'https://aieffect-trtc-api.musiclibservice.com'

const here = dirname(fileURLToPath(import.meta.url))
const root = resolve(here, '..')
const PORT = Number(process.env.PORT || 5184)

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.map': 'application/json; charset=utf-8',
}

/** 不往外吐的东西：本地配置与入口源码。 */
const DENY = new Set(['/demo/config.js', '/demo/config.example.js', '/demo/entry.js'])

const CN_UPSTREAM = (process.env.AVATAR_ENDPOINT_CN || DEFAULT_ENDPOINT).replace(/\/$/, '')
const GLOBAL_UPSTREAM =
  (process.env.AVATAR_ENDPOINT_GLOBAL || DEFAULT_ENDPOINT_GLOBAL).replace(/\/$/, '')

/** 路径前缀 → { 区域名, 后端地址 }。长前缀在前，避免被 `/api/avatar` 抢先匹配。 */
const PROXY_ROUTES = [
  { prefix: '/api/avatar/cn', label: 'cn', upstream: CN_UPSTREAM },
  { prefix: '/api/avatar/global', label: 'global', upstream: GLOBAL_UPSTREAM },
  // 旧版单一前缀：没有区域信息，按默认区域（中国大陆）处理
  { prefix: '/api/avatar', label: 'cn(legacy)', upstream: (process.env.AVATAR_ENDPOINT || DEFAULT_ENDPOINT).replace(/\/$/, '') },
]

const server = createServer(async (req, res) => {
  const path = decodeURIComponent(new URL(req.url, 'http://localhost').pathname)

  // ---- 代理转发（POST）----
  const route = PROXY_ROUTES.find(
    (r) => path === r.prefix || path.startsWith(r.prefix + '/'))
  if (req.method === 'POST' && route) {
    try {
      const chunks = []
      for await (const c of req) chunks.push(c)
      const body = Buffer.concat(chunks)
      // SDK 会请求 `${endpoint}/`；代理把后缀原样接在 upstream 后面
      const suffix = path.slice(route.prefix.length) || '/'
      const up = await fetch(route.upstream + suffix, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body,
      })
      const buf = Buffer.from(await up.arrayBuffer())
      res.writeHead(up.status, { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'no-store' })
      res.end(buf)
      console.log(`  [proxy:${route.label}] ${up.status} ${Buffer.byteLength(buf)}B ← ${Buffer.byteLength(body)}B`)
    } catch (err) {
      const body = JSON.stringify({
        Response: {
          Error: { Code: 'InternalError', Message: `proxy failed: ${err?.message || err}` },
        },
      })
      res.writeHead(502, { 'Content-Type': 'application/json; charset=utf-8' })
      res.end(body)
    }
    return
  }

  try {
    const url = new URL(req.url, 'http://localhost')
    let rel = decodeURIComponent(url.pathname)
    if (rel === '/' || rel === '') rel = '/demo/index.html'
    if (DENY.has(rel)) {
      res.writeHead(403).end('forbidden')
      return
    }
    // ⚠️ 防目录穿越
    const target = join(root, normalize(rel).replace(/^(\.\.[/\\])+/, ''))
    if (!target.startsWith(root)) {
      res.writeHead(403).end('forbidden')
      return
    }
    const buf = await readFile(target)
    res.writeHead(200, {
      'Content-Type': MIME[extname(target)] || 'application/octet-stream',
      // 本地一律 no-store —— 改完刷新必须看到新行为
      'Cache-Control': 'no-store',
    })
    res.end(buf)
  } catch (err) {
    res.writeHead(err?.code === 'ENOENT' ? 404 : 500).end(String(err?.message || err))
  }
})

server.listen(PORT, '127.0.0.1', () => {
  console.log('')
  console.log(`  数字人 Avatar · 验证页：http://localhost:${PORT}/demo/index.html`)
  console.log(`  代理：${PROXY_ROUTES.map((r) => `${r.prefix}/ → ${r.upstream}/`).join('；')}`)
  console.log('')
})

if (!existsSync(join(root, 'demo', 'app.bundle.js'))) {
  console.warn('  ⚠ 还没打包：跑 npm run build:demo')
}
