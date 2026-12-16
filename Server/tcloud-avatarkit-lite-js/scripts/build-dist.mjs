import { build } from 'esbuild';
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, isAbsolute, join } from 'node:path';

const argv = process.argv.slice(2);
const option = (name, fallback) => {
  const hit = argv.find((arg) => arg.startsWith(`--${name}=`));
  return hit === undefined ? fallback : hit.slice(name.length + 3);
};

const mode = option('mode', 'min');
const out = option('out', `dist-${mode}`);
if (mode !== 'min' || isAbsolute(out) || out.includes('..') || ['', '.', 'src', 'node_modules'].includes(out)) {
  console.error('usage: node scripts/build-dist.mjs --mode=min [--out=<dir>]');
  process.exit(1);
}

const dist = 'dist';
if (!existsSync(join(dist, 'index.d.ts'))) {
  console.error('run "npm run build" first');
  process.exit(1);
}

function cleanJs(dir) {
  if (!existsSync(dir)) return;
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) cleanJs(path);
    else if (/\.(js|js\.map|d\.ts\.map)$/.test(entry.name)) rmSync(path);
  }
}

/**
 * stripSourceMappingUrls 删除 dist 里残留的 `//# sourceMappingURL=...` 注释。
 *
 * tsconfig 已经关掉了 sourceMap/declarationMap，这里是防御性的一步：只要注释还在，
 * 而对应的 .map 不发布（package.json 的 files 排除了它们），消费方在
 * `node --enable-source-maps` 下就会看到 "找不到 map" 的告警，而且 d.ts 的
 * "跳转到源码" 会指向一个不存在的文件。两者必须同时成立或同时不存在。
 */
function stripSourceMappingUrls(dir) {
  if (!existsSync(dir)) return 0;
  let stripped = 0;
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      stripped += stripSourceMappingUrls(path);
      continue;
    }
    if (!/\.(js|d\.ts)$/.test(entry.name)) continue;
    const src = readFileSync(path, 'utf8');
    const next = src.replace(/^[ \t]*\/\/[#@]\s*sourceMappingURL=.*$/gm, '').replace(/\n{3,}/g, '\n\n');
    if (next !== src) {
      writeFileSync(path, next);
      stripped++;
    }
  }
  return stripped;
}

function copyDeclarations(src, dest) {
  for (const entry of readdirSync(src, { withFileTypes: true })) {
    const from = join(src, entry.name);
    const to = join(dest, entry.name);
    if (entry.isDirectory()) copyDeclarations(from, to);
    else if (entry.name.endsWith('.d.ts') && from !== to) {
      mkdirSync(dirname(to), { recursive: true });
      cpSync(from, to);
    }
  }
}

cleanJs(out);
mkdirSync(out, { recursive: true });
copyDeclarations(dist, out);

const distStripped = stripSourceMappingUrls(dist);
if (distStripped > 0) console.log(`stripped sourceMappingURL from ${distStripped} file(s) in ${dist}`);
stripSourceMappingUrls(out);

const outfile = join(out, 'index.js');
// --sourcemap-out=<file>：额外产出 sourcemap 到指定位置（仅供内部排查，不进入发布包）。
const sourcemapOut = option('sourcemap-out', '');
await build({
  entryPoints: [join('src', 'index.ts')],
  outfile,
  bundle: true,
  platform: 'node',
  format: 'cjs',
  target: 'node18',
  external: ['ws', 'tls-sig-api-v2'],
  minify: true,
  sourcemap: sourcemapOut ? 'external' : false,
  legalComments: 'none',
});

if (sourcemapOut) {
  // map 不能留在 out 目录里，否则会被打进包；同时去掉 index.js 末尾的 sourceMappingURL 注释
  // （该注释位于代码之后，删除不影响 map 的行列映射）。
  mkdirSync(dirname(sourcemapOut), { recursive: true });
  cpSync(`${outfile}.map`, sourcemapOut);
  rmSync(`${outfile}.map`);
  stripSourceMappingUrls(out);
  console.log(`sourcemap -> ${sourcemapOut}`);
}

console.log(`${mode} bundle -> ${outfile}`);
