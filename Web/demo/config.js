/**
 * 示例页面的配置 —— 填好之后打开页面就是预填状态。
 *
 * 页面上的输入框保留可编辑：临时换 AppId / Secret / 形象时直接在页面上改，不用动这个文件。
 */
export const DEMO_CONFIG = {
  /** TRTC SDKAppID */
  appId: '',

  /**
   * TRTC SDK SecretKey。
   *
   * ⚠️ 仅用于本机验证页：userSig 在浏览器本地用这个密钥算出，**密钥不会上传**。
   *    生产环境不要在页面里放 SecretKey，userSig 应由你的业务服务器签发。
   */
  secret: '',

  /** 控制面鉴权身份 */
  userId: '',

  // 后端模型：avatar_vu_v2（默认）/ avatar_vu_v1
  model: 'avatar_vu_v2',

  resolution: '720p',
  // 内容审核：strict（默认）/ off（关闭审核）
  moderation: 'strict',
  avatar: {
    persona: '你是甜甜 Tina，声音温暖亲切，回答问题简洁有条理。',
    imageUrl: '',
    resourceId: '',
    welcomeMessage: '热情打招呼',
  },
  tts: {
    // 语音模型：doubao / qwen_omni
    model: 'qwen_omni',
    // 音色必须与 model 匹配。留空时示例页会填入该模型的推荐音色
    // （doubao: Vivi 2.0 / qwen_omni: Tina）；服务端要求 VoiceId 或 ResourceId 至少一个。
    // ⚠️ 不匹配的音色不会在创建时报错，而是播报时静默失败（接口仍返回成功）。
    voiceId: '',
  },
  /**
   * 待机动作（可选，仅创建时生效）。
   * null = 不配置；也可以填一个对象用于预填表单：
   * {
   *   enabled: true,
   *   recommend: 'random',       // random / intelligent
   *   motions: [
   *     { name: '点头', content: '轻轻点头', weight: 2, motionDescription: '赞同或确认时' },
   *   ],
   *   scheduling: { motionInterval: 12, restAfterMotion: 4 },
   * }
   */
  idleMotion: null,
}
