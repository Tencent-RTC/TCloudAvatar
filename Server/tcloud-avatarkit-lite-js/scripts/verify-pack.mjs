/**
 * verify-pack.mjs — 发布内容门禁。
 *
 * `npm run build` 成功不代表发布出去的东西是对的：`files` 配错、忘记 clean、
 * sourcemap 残留这些问题只在 `npm pack` 之后才暴露，而那时往往已经 publish 了。
 * 所以把这个检查做成脚本，挂在 `prepublishOnly` 上。
 *
 * 用法：
 *   node scripts/verify-pack.mjs           # 校验打包内容（需要先 npm run build）
 *   node scripts/verify-pack.mjs --json    # 以 JSON 打印体积统计，便于 CI 存档
 */
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const pkg = JSON.parse(readFileSync('package.json', 'utf8'));
const dist = 'dist';

/** @type {string[]} */
const problems = [];

function fail(msg) {
  problems.push(msg);
}

// ---- 1. 构建产物必须存在 ----------------------------------------------------
for (const f of ['index.js', 'index.d.ts']) {
  if (!existsSync(join(dist, f))) fail(`${dist}/${f} 不存在，先执行 npm run build`);
}

// ---- 2. 实际会被打包的文件列表 ---------------------------------------------
// --ignore-scripts 是必须的：本脚本挂在 prepack 上，如果 npm pack 再触发
// prepack，就会变成 verify-pack -> npm pack -> prepack -> verify-pack 的无限递归。
let pack;
try {
  pack = JSON.parse(execFileSync('npm', ['pack', '--dry-run', '--json', '--ignore-scripts'], { encoding: 'utf8' }))[0];
} catch (err) {
  console.error('无法执行 npm pack --dry-run：', err instanceof Error ? err.message : err);
  process.exit(1);
}

const files = pack.files.map((f) => f.path);
const has = (p) => files.includes(p);

// ---- 3. 入口与契约文件 ------------------------------------------------------
for (const required of ['package.json', 'README.md', 'dist/index.js', 'dist/index.d.ts']) {
  if (!has(required)) fail(`发布内容缺少 ${required}`);
}

// `files` 里写了 README.md 是冗余的（npm 强制包含），但漏写 LICENSE 不会报错，
// 只会在页面上显示 "无许可证"。
if (existsSync('LICENSE') && !has('LICENSE')) fail('仓库有 LICENSE 但没被打进包里');

// ---- 4. 不该发布的东西 ------------------------------------------------------
const forbidden = files.filter((f) => /^(src|tests?|scripts|examples)\//.test(f));
if (forbidden.length > 0) fail(`源码/测试/脚本被打进了包里：${forbidden.join(', ')}`);

const maps = files.filter((f) => f.endsWith('.map'));
const sourceMappingUrls = [];
for (const f of files.filter((p) => p.endsWith('.js') || p.endsWith('.d.ts'))) {
  // pack 列表里的文件都来自当前工作目录，直接读本地即可。
  if (/^[ \t]*\/\/[#@]\s*sourceMappingURL=/m.test(readFileSync(f, 'utf8'))) sourceMappingUrls.push(f);
}
if (maps.length > 0 && sourceMappingUrls.length === 0) {
  // 只有图、没有引用：无害但会让包体翻倍，说明 files 或 tsconfig 有一边配错了。
  fail(`打进了 ${maps.length} 个 .map 文件，但没有任何文件引用它们`);
}
if (sourceMappingUrls.length > 0) {
  fail(`存在 sourceMappingURL 引用但未发布对应 .map：${sourceMappingUrls.slice(0, 3).join(', ')}`);
}

// ---- 5. 运行时依赖必须声明 --------------------------------------------------
// bundle 时期 external 的模块如果不在 dependencies 里，装包的人会拿到
// "Cannot find module 'ws'" —— 而本地开发因为 node_modules 里有，永远发现不了。
const bundled = new Set();
for (const f of files.filter((p) => p.endsWith('.js'))) {
  const src = readFileSync(f, 'utf8');
  for (const m of src.matchAll(/require\(\s*["']([^"']+)["']\s*\)/g)) {
    const id = m[1];
    if (id.startsWith('.') || id.startsWith('node:')) continue;
    // 保留 scoped 包的完整名字（@scope/name），否则 @tencent-rtc 会被截成 @tencent-rtc。
    const pkgName = id.startsWith('@')
      ? id.split('/').slice(0, 2).join('/')
      : id.split('/')[0];
    bundled.add(pkgName);
  }
}
const BUILTIN = new Set([
  'assert', 'buffer', 'child_process', 'crypto', 'events', 'fs', 'http', 'https', 'net',
  'os', 'path', 'perf_hooks', 'process', 'stream', 'string_decoder', 'timers', 'tls',
  'url', 'util', 'zlib', 'diagnostics_channel',
]);
const declared = new Set(Object.keys(pkg.dependencies ?? {}));
for (const dep of bundled) {
  if (BUILTIN.has(dep)) continue;
  if (!declared.has(dep)) fail(`产物 require 了 ${dep}，但它不在 dependencies 里`);
}
for (const dep of declared) {
  if (!bundled.has(dep)) fail(`dependencies 里的 ${dep} 从未被产物 require，应当移除`);
}

// ---- 6. exports 与真实文件一致 ---------------------------------------------
const rootExport = pkg.exports?.['.'];
if (!rootExport) {
  fail('package.json 缺少 exports["."]，moduleResolution: bundler 的项目会解析不到类型');
} else {
  for (const [cond, p] of Object.entries(rootExport)) {
    if (typeof p !== 'string') continue;
    if (!files.includes(p.replace(/^\.\//, ''))) fail(`exports["."] 的 ${cond} 指向未发布的文件 ${p}`);
  }
}

// ---- 7. 包体预算 ------------------------------------------------------------
const BUDGET_BYTES = 300 * 1024;
if (pack.unpackedSize > BUDGET_BYTES) {
  fail(`解包体积 ${(pack.unpackedSize / 1024).toFixed(1)}KB 超过预算 ${BUDGET_BYTES / 1024}KB`);
}

// ---- 输出 -------------------------------------------------------------------
const summary = {
  name: `${pkg.name}@${pkg.version}`,
  files: pack.entryCount,
  unpackedBytes: pack.unpackedSize,
  runtimeDeps: [...bundled].filter((d) => !BUILTIN.has(d)),
};

if (process.argv.includes('--json')) {
  console.log(JSON.stringify({ ...summary, problems }, null, 2));
} else if (problems.length === 0) {
  console.log(
    `pack ok: ${summary.name} — ${summary.files} files, ${(pack.unpackedSize / 1024).toFixed(1)}KB, deps: ${summary.runtimeDeps.join(', ') || '(none)'}`,
  );
}

if (problems.length > 0) {
  console.error(`\npack 校验失败（${problems.length} 项）：`);
  for (const p of problems) console.error(`  - ${p}`);
  process.exit(1);
}
