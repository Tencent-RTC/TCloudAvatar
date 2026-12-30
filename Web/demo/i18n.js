/**
 * 验证页的中 / 英双语。
 *
 * 移植自 `demo6-trtc-v2/web/i18n.js`，取舍原样保留：**中文原文当 key**，只养英文表。
 *   - HTML 里写 `data-i18n="创建并连接"`，源码本身就是可读的，不用去别处查 key 是什么意思
 *   - 中文态直接返回 key，所以**没有 zh 词表**
 *   - 漏翻的表现是「那个词没变」，不是 undefined，更不是把裸 key 甩到界面上
 *
 * 与 demo6 的差别只有两条：
 *   1. 只支持 zh / en（验证页没有日语需求）；
 *   2. 多了 `data-i18n-key` —— 给**运行时才知道文案**的元素用（状态 pill 之类）。
 *      JS 里 `el.dataset.i18nKey = '任务已结束'`，切语言时 applyI18n() 会重新刷一遍。
 *
 * 日志也参与翻译（和 demo6 不同：那边日志是排查用、故意保持中文；这里的验证页本身
 * 就是交付给客户跑的示例，日志读不懂等于示例不可用）。日志行按原文存起来，切语言时
 * 整段重渲染，不会出现中英混排。
 */

/** 支持的语言。顺序即语言切换器里的顺序 */
export const LANGS = ['zh', 'en']

/** 当前语言的 BCP 47 标签，给 `toLocaleTimeString` 用 */
const LOCALES = { zh: 'zh-CN', en: 'en-US' }

/**
 * 英文词表。**没有 zh 表** —— 中文态由 t() 直接返回 key 本身。
 * key 与 JS / HTML 里的中文原文逐字一致，改中文文案时记得同步改这里
 * （`npm run check:i18n` 会兜底）。
 */
export const EN = {
  // ---------- 页面骨架 ----------
  '数字人 Avatar · SDK 验证页': 'Digital Human Avatar · SDK validation page',
  '界面语言': 'Interface language',
  '接入流程：createAvatarClient 创建客户端 → 挂监听并 start() → 收到 ACTIVE 后可下发指令 / 闭麦 → stop() 结束。房间与进房凭证由服务端下发；AppId / UserId / userSig 仅用于控制面鉴权。':
    'Flow: createAvatarClient creates the client → attach listeners and start() → once ACTIVE you can send commands / mute the mic → stop() ends it. The room and join credentials come from your server; AppId / UserId / userSig are only used for control-plane authentication.',

  // ---------- 表单 ----------
  'Secret（仅本地验证，禁止用于生产）': 'Secret (local validation only, never in production)',
  'TRTC SDK SecretKey（仅本页本地签名）': 'TRTC SDK SecretKey (signed locally on this page only)',
  '⚠️ 生产环境必须由业务服务器签发 userSig，禁止把 Secret 放进浏览器。':
    '⚠️ In production your business server must issue userSig; never ship the Secret to the browser.',
  'Moderation（内容审核）': 'Moderation',
  '服务区域': 'Service region',
  '中国大陆（默认）': 'Mainland China (default)',
  '全球（海外）': 'Global (overseas)',
  '海外客户必须显式切换为「全球」；不切换会走中国大陆后端。':
    'Overseas customers must explicitly switch to “Global”; otherwise the mainland China backend is used.',
  '仅创建时生效，运行中不可修改。':
    'Applies only at creation time and cannot be changed while running.',
  'strict（严格审核，默认）': 'strict (default)',
  'off（关闭审核）': 'off (no moderation)',
  '默认 strict；仅创建时生效，运行中不可修改。':
    'Defaults to strict; applies only at creation time and cannot be changed while running.',
  '数字人': 'Digital human',
  'Persona（必填）': 'Persona (required)',
  'ImageUrl（与 ResourceId 二选一）': 'ImageUrl (or ResourceId, pick one)',
  '数字人资产 ID': 'Avatar asset ID',
  '热情打招呼': 'Greet warmly',
  '语音': 'Voice',
  '语音模型（创建后不可改）': 'Speech model (fixed after creation)',
  'doubao（支持播报）': 'doubao (supports speech)',
  'qwen_omni（支持对话，默认）': 'qwen_omni (supports conversation, default)',
  '指令能力受语音模型约束：对话仅 qwen_omni，播报仅 doubao；动作/打断两者皆可。':
    'Available commands depend on the speech model: conversation only with qwen_omni, speech only with doubao; actions and interrupts work with both.',
  '留空 = 示例推荐音色（doubao: Vivi 2.0 / qwen_omni: Tina）':
    'Leave empty for the example’s recommended voice (doubao: Vivi 2.0 / qwen_omni: Tina)',
  '创建并连接': 'Create and connect',
  '停止': 'Stop',
  '清空日志': 'Clear log',

  // ---------- 待机动作 ----------
  '待机动作（IdleMotion）': 'Idle motions (IdleMotion)',
  '待机动作模式': 'Idle-motion mode',
  '不配置（默认）': 'Not configured (default)',
  '启用': 'Enabled',
  '显式关闭': 'Explicitly disabled',
  '仅创建任务时生效；运行中修改需停止后重新创建。':
    'Applies only when the task is created; stop and recreate to change it while running.',
  '推荐方式': 'Recommendation mode',
  'random（加权随机）': 'random (weighted random)',
  'intelligent（按人设推荐）': 'intelligent (based on persona)',
  '动作间隔（秒）': 'Motion interval (seconds)',
  '动作后静止（秒）': 'Rest after motion (seconds)',
  '自定义动作': 'Custom motions',
  '「适用场景」说明何时适合使用该动作；具体动作由「动作执行文本」描述。':
    '“Scenario” explains when the motion fits; “Motion text” describes what it does.',
  '添加动作': 'Add motion',
  '填入示例': 'Fill example',
  '动作名': 'Motion name',
  '动作执行文本': 'Motion text',
  '权重': 'Weight',
  '适用场景': 'Scenario',
  '删除': 'Remove',
  '待机动作配置已启用': 'Idle motions configured',

  // ---------- 画面与控制 ----------
  '数字人画面': 'Digital human picture',
  '闭麦': 'Mute microphone',
  '开麦': 'Unmute microphone',
  '打开摄像头': 'Turn camera on',
  '关闭摄像头': 'Turn camera off',
  '▶ 点击开启声音': '▶ Click to turn on sound',
  '运行时控制（ModifyAvatarEffect）': 'Runtime controls (ModifyAvatarEffect)',
  '文本': 'Text',
  '对话内容（qwen_omni）或播报内容（doubao）':
    'Conversation text (qwen_omni) or speech text (doubao)',
  '发送对话': 'Send conversation',
  '指定播报': 'Speak',
  '动作描述，如：向观众挥手': 'Action description, e.g. wave at the audience',
  '触发动作': 'Trigger action',
  '打断当前输出': 'Interrupt current output',

  // ---------- 运行时提示 ----------
  '当前任务使用 doubao：支持「指定播报」，不支持「发送对话」。如需对话，请停止后重新创建并选择 qwen_omni。':
    'This task uses doubao: "Speak" is available, "Send conversation" is not. To use conversation, stop and recreate the task with qwen_omni.',
  '当前任务使用 qwen_omni：支持「发送对话」，不支持「指定播报」。如需播报，请停止后重新创建并选择 doubao。':
    'This task uses qwen_omni: "Send conversation" is available, "Speak" is not. To use speech, stop and recreate the task with doubao.',
  '请填写 AppId 与 UserId': 'AppId and UserId are required',
  '请填写 Secret（用于在本地计算 userSig）':
    'Secret is required (it is used to compute userSig locally)',
  '服务区域取值非法': 'Invalid service region',
  '服务区域：{region}': 'Service region: {region}',
  '后端模型取值非法': 'Invalid backend model',
  '后端模型：{model}': 'Backend model: {model}',
  '请填写 VoiceId（当前语音模型没有推荐音色）':
    'VoiceId is required (no recommended voice for the current speech model)',
  'VoiceId 留空，使用推荐音色 {voice}':
    'VoiceId is empty; using the recommended voice {voice}',
  '正在本地计算 userSig…': 'Computing userSig locally…',
  '创建任务…': 'Creating the task…',
  '错误：{msg}': 'Error: {msg}',
  '状态 {name}': 'State {name}',
  '任务已结束': 'Task ended',
  '浏览器拦截了自动播放，请点击「开启声音」':
    'The browser blocked autoplay; click "Turn on sound"',
  '已尝试恢复远端音频': 'Tried to resume remote audio',
  'SDK · {msg}': 'SDK · {msg}',
  '已开播并进房（首次创建会请求麦克风权限）':
    'Live and joined (the first task asks for microphone permission)',
  '启动失败': 'Startup failed',
  '已发出停止请求（停止计费）；结束以状态 ended 为准':
    'Stop requested (billing stops); wait for state "ended"',
  '指令受理：{result}': 'Command accepted: {result}',
  '摄像头已开启': 'Camera on',
  '摄像头已关闭': 'Camera off',
  '摄像头操作失败': 'Camera operation failed',
  '已闭麦（停止上行）': 'Microphone muted (uplink stopped)',
  '已开麦（恢复上行）': 'Microphone unmuted (uplink resumed)',
  '麦克风操作失败': 'Microphone operation failed',
  '已加载配置模板；填写 AppId / Secret / UserId 后点「创建并连接」':
    'Config template loaded; fill in AppId / Secret / UserId and click "Create and connect"',
  '⚠️ 没有检测到 window.TRTC —— 检查页面的 trtc.js script 是否加载成功':
    '⚠️ window.TRTC not found — check that the page loaded trtc.js successfully',

  // ---------- 新协议字段（20261217） ----------
  'AvatarResourceName（资源库资源名，推荐）': 'AvatarResourceName (resource-library name, recommended)',
  'ResourceId（已废弃，仍兼容）': 'ResourceId (deprecated, still accepted)',
  'ImageUrl（与 ResourceName / ResourceId 三选一）':
    'ImageUrl (pick one of ResourceName / ResourceId / ImageUrl)',
  'AvatarResourceName、ResourceId 与 ImageUrl 三选一；填写其中一个会自动清空另外两个。':
    'Choose exactly one of AvatarResourceName, ResourceId, and ImageUrl; filling one clears the other two.',
  'VoiceResourceName（资源库音色资源名，推荐）':
    'VoiceResourceName (resource-library voice name, recommended)',
  'VoiceId（与 ResourceName / ResourceId 三选一）':
    'VoiceId (pick one of ResourceName / VoiceId / VoiceResourceId)',
  'VoiceResourceId（已废弃，仍兼容）': 'VoiceResourceId (deprecated, still accepted)',
  'VoiceResourceName、VoiceId 与 VoiceResourceId 三选一；填写其中一个会自动清空另外两个。':
    'Choose exactly one of VoiceResourceName, VoiceId, and VoiceResourceId; filling one clears the other two.',
  'VAD 与录制': 'VAD and recording',
  '启用 VAD': 'Enable VAD',
  '不启用（默认）': 'Disabled (default)',
  'VAD Mode（0 过滤附和/背景音，1 开口即打断）':
    'VAD mode (0 filters back-channel/background, 1 interrupts on user speech)',
  '0（过滤附和/背景音，默认）': '0 (filter back-channel/background, default)',
  '1（用户开口即打断）': '1 (interrupt when the user speaks)',
  'Threshold（[0, 1]，默认 0.5）': 'Threshold ([0, 1], default 0.5)',
  'AudioFinishDelayMs（[200, 6000]，默认 400）':
    'AudioFinishDelayMs ([200, 6000], default 400)',
  'ProactiveChatDelayMs（0 或 [500, 30000]）':
    'ProactiveChatDelayMs (0 or [500, 30000])',
  '开启录制（仅托管 RTC 可开启）': 'Enable recording (hosted RTC only)',
  '默认关闭；仅创建时生效。': 'Off by default; applies only at creation time.',
  '使用 VoiceResourceName': 'Using VoiceResourceName',
  '使用 VoiceResourceId': 'Using VoiceResourceId',
  'VAD 配置已启用': 'VAD configured',
  '录制已开启': 'Recording enabled',

  // ---------- 切换形象（SwitchAvatar） ----------
  '切换形象（SwitchAvatar）': 'Switch avatar (SwitchAvatar)',
  '目标类型': 'Target type',
  'avatarResourceName（资源库资源名，推荐）':
    'avatarResourceName (resource-library name, recommended)',
  'imageUrl（公网形象图）': 'imageUrl (public image URL)',
  'resourceId（旧版资产 ID，兼容）': 'resourceId (legacy asset ID, compatible)',
  '目标值': 'Target value',
  '资源名 / 公网图片 URL / 资产 ID': 'Resource name / public image URL / asset ID',
  'VideoResourceNames（逗号分隔，0~5 个）':
    'VideoResourceNames (comma-separated, 0–5 items)',
  'Videos（旧版视频 URL，逗号分隔，1~10 个）':
    'Videos (legacy video URLs, comma-separated, 1–10 items)',
  '切换形象': 'Switch avatar',
  '请填写切换形象的目标值': 'Enter a target value for switching the avatar',

  // ---------- 参考图（ReferenceImageOperation） ----------
  '画面操作（ReferenceImageOperation）': 'Picture operations (ReferenceImageOperation)',
  '添加参考图': 'Add reference image',
  '应用参考图': 'Apply reference images',
  '清除参考图': 'Clear reference images',
  '每张图 ResourceName 与 ImageUrl 二选一；ImageId 单次请求内唯一；SceneType：handheld / outfit / background。':
    'Each image needs exactly one of ResourceName / ImageUrl; ImageId must be unique within one request; SceneType: handheld / outfit / background.',
  '资源名（与 ImageUrl 二选一）': 'Resource name (or ImageUrl)',
  '公网图片 URL（与 ResourceName 二选一）': 'Public image URL (or ResourceName)',
  'ImageId（必填，1~64 字符）': 'ImageId (required, 1–64 chars)',
  '描述（可选）': 'Description (optional)',
  '请至少添加一张参考图': 'Add at least one reference image',
  'ImageUrl（与 AvatarResourceName 二选一）':
    'ImageUrl (or AvatarResourceName, pick one)',
  'AvatarResourceName 与 ImageUrl 二选一；填写其中一个会自动清空另一个。':
    'Choose either AvatarResourceName or ImageUrl; filling one clears the other.',
  'VoiceId（与 VoiceResourceName 二选一）':
    'VoiceId (or VoiceResourceName, pick one)',
  'VoiceResourceName 与 VoiceId 二选一；填写其中一个会自动清空另一个（均留空时使用推荐音色）。':
    'Choose either VoiceResourceName or VoiceId; filling one clears the other (both empty uses the recommended voice).',
  '资源名 / 公网图片 URL': 'Resource name / public image URL',
  '请填写 AvatarResourceName 或 ImageUrl': 'Enter AvatarResourceName or ImageUrl',
  '本地校验未通过（REJECTED），请检查必填项、互斥字段与格式（详见上方调试信息）':
    'Local validation failed (REJECTED); check required fields, mutually exclusive fields, and formats (see the debug info above)',
  '目标 ImageUrl 必须是公网 http(s) 地址':
    'Target ImageUrl must be a public http(s) URL',
  '参考图每条必须且只能填写 ResourceName 或 ImageUrl 其中一个':
    'Each reference image needs exactly one of ResourceName or ImageUrl',
  '参考图 ImageUrl 必须是公网 http(s) 地址':
    'Reference image ImageUrl must be a public http(s) URL',
  '参考图每条必须填写 ImageId': 'Each reference image requires an ImageId',
  '参考图 ImageId 不能重复': 'Reference image ImageId values must be unique',
  'ImageUrl（必填，公网 http(s)）': 'ImageUrl (required, public http(s))',
  '目标 ImageUrl': 'Target ImageUrl',
  '每张图必填 ImageUrl 与 ImageId；ImageId 单次请求内唯一；SceneType：handheld / outfit / background。':
    'Each image requires ImageUrl and ImageId; ImageId must be unique within one request; SceneType: handheld / outfit / background.',
  '公网图片 URL（必填）': 'Public image URL (required)',
  '请填写 ImageUrl': 'Enter ImageUrl',
  '参考图每条必须填写 ImageUrl': 'Each reference image requires an ImageUrl',
}

/** 各语言的词表。zh 故意不在里面 */
const TABLES = { en: EN }

let lang = 'zh'

/** 当前语言 */
export const currentLang = () => lang

/** 当前语言的 BCP 47 标签 */
export const locale = () => LOCALES[lang] || 'zh-CN'

/**
 * 取文案。英文表里找不到就原样返回 key（也就是中文）——
 * 漏翻只表现为一个词没变，不会出现 undefined。
 */
export function t(key) {
  return TABLES[lang]?.[key] ?? key
}

/**
 * 带占位符的取文案：`tf('状态 {name}', { name: 'active' })`。
 * 先整串查表再替换 `{name}`，语序不同也不会拼错。
 */
export function tf(key, vars) {
  return t(key).replace(/\{(\w+)\}/g, (m, name) => (vars?.[name] ?? m))
}

/** 语言变化时的回调（用于重渲染日志等 JS 生成的文案） */
const listeners = []
export const onLangChange = (fn) => listeners.push(fn)

/** 切语言。同值直接 return（幂等） */
export function setLang(next) {
  if (!LANGS.includes(next) || next === lang) return
  lang = next
  document.documentElement.lang = locale()
  applyI18n()
  listeners.forEach((fn) => {
    try {
      fn(lang)
    } catch (err) {
      // 一个重绘回调炸了不该拖垮其余的
      console.error('[i18n] onLangChange 回调出错：', err)
    }
  })
}

/** 按 `navigator.languages` 猜语言：en 开头 → 英文，其余（含 zh）→ 中文 */
export function sniff() {
  const tags = navigator.languages?.length > 0 ? navigator.languages : [navigator.language || '']
  for (const tag of tags) {
    const s = String(tag).toLowerCase()
    if (s.startsWith('en')) return 'en'
    if (s.startsWith('zh')) return 'zh'
  }
  return 'zh'
}

/**
 * 决定用哪种语言：`?lang=` → 上次的选择（localStorage）→ 浏览器语言 → 中文。
 * URL 参数永远最高优先级，方便现场演示把语言钉死。
 */
export function resolveLang() {
  const own = new URLSearchParams(location.search).get('lang')
  if (LANGS.includes(own)) return own
  try {
    const saved = localStorage.getItem('tcloud-demo-lang')
    if (LANGS.includes(saved)) return saved
  } catch {
    // 隐私模式下 localStorage 可能抛错 —— 当作没存过
  }
  return sniff()
}

/** 启动时定位语言并刷一遍静态文案 */
export function initLang() {
  lang = resolveLang()
  document.documentElement.lang = locale()
  applyI18n()
}

/**
 * 把带 `data-i18n*` 的节点刷成当前语言。
 * 每次**都从属性里的 key 取值**，来回切不会丢原文（不需要备份初始文案）。
 *
 * ⚠️ `data-i18n` 会整块替换 textContent，只能挂在「内容纯是文字」的元素上。
 *    文字与标签混排的（比如一句提示里夹着 <b>），要么先把那段文字单独包一层，
 *    要么在 HTML 里改写成纯文字 —— 不要直接挂在这类元素上。
 */
export function applyI18n(root = document) {
  root.querySelectorAll('[data-i18n]').forEach((el) => {
    el.textContent = t(el.dataset.i18n)
  })
  root.querySelectorAll('[data-i18n-key]').forEach((el) => {
    el.textContent = t(el.dataset.i18nKey)
  })
  root.querySelectorAll('[data-i18n-title]').forEach((el) => {
    el.title = t(el.dataset.i18nTitle)
  })
  root.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
    el.placeholder = t(el.dataset.i18nPlaceholder)
  })
  root.querySelectorAll('[data-i18n-aria-label]').forEach((el) => {
    el.setAttribute('aria-label', t(el.dataset.i18nAriaLabel))
  })
}

/**
 * 绑定语言切换器（`<select>`）。
 *
 * 选项文案写死在 HTML 里且**不带 data-i18n** —— 「中文 / English」是各种语言的
 * 自称，切到英文时「中文」不该变成 "Chinese"，否则用户就找不到自己那一项了。
 */
export function mountLangSwitch(select) {
  if (!select) return
  select.value = lang
  select.addEventListener('change', () => {
    setLang(select.value)
    if (select.value !== lang) select.value = lang // 传了非法值 → 回弹
    try {
      localStorage.setItem('tcloud-demo-lang', lang)
    } catch {
      // 存不进就算了，下次按浏览器语言猜
    }
  })
}
