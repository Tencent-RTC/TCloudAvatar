/// 音色清单：来源 `docs/zh/音色列表.md`，由脚本从文档表格生成（不要手改）。
///
/// ⚠️ 音色必须与创建任务时的语音模型匹配：
///    · `kDoubaoVoices` 只能配 `TCloudAvatarTtsModel.doubao`
///    · `kQwenOmniVoices` 只能配 `TCloudAvatarTtsModel.qwenOmni`
///    两套混用会被服务端拒绝。
class AvatarVoice {
  const AvatarVoice(this.name, this.id, this.note);

  /// 展示名，如 `Vivi 2.0` / `甜甜 Tina`。
  final String name;

  /// 传给 `voiceId` 的取值（区分大小写，原样传）。
  final String id;

  /// 场景 / 口音，仅用于展示。
  final String note;

  String get label => note.isEmpty ? name : '$name · $note';
}

/// 一个语音模型对应的整套音色。
class AvatarVoiceSet {
  const AvatarVoiceSet({
    required this.label,
    required this.voices,
    required this.defaultVoiceId,
  });

  final String label;
  final List<AvatarVoice> voices;
  final String defaultVoiceId;

  AvatarVoice get defaultVoice => voices.firstWhere(
        (AvatarVoice v) => v.id == defaultVoiceId,
        orElse: () => voices.first,
      );
}

const List<AvatarVoice> kDoubaoVoices = <AvatarVoice>[
  AvatarVoice('Vivi 2.0', 'zh_female_vv_uranus_bigtts', '通用场景'),
  AvatarVoice('小何 2.0', 'zh_female_xiaohe_uranus_bigtts', '通用场景'),
  AvatarVoice('云舟 2.0', 'zh_male_m191_uranus_bigtts', '通用场景'),
  AvatarVoice('小天 2.0', 'zh_male_taocheng_uranus_bigtts', '通用场景'),
  AvatarVoice('刘飞 2.0', 'zh_male_liufei_uranus_bigtts', '通用场景'),
  AvatarVoice('魅力苏菲 2.0', 'zh_female_sophie_uranus_bigtts', '通用场景'),
  AvatarVoice('清新女声 2.0', 'zh_female_qingxinnvsheng_uranus_bigtts', '通用场景'),
  AvatarVoice('知性灿灿 2.0', 'zh_female_cancan_uranus_bigtts', '角色扮演'),
  AvatarVoice('撒娇学妹 2.0', 'zh_female_sajiaoxuemei_uranus_bigtts', '角色扮演'),
  AvatarVoice('甜美小源 2.0', 'zh_female_tianmeixiaoyuan_uranus_bigtts', '通用场景'),
  AvatarVoice('甜美桃子 2.0', 'zh_female_tianmeitaozi_uranus_bigtts', '通用场景'),
  AvatarVoice('爽快思思 2.0', 'zh_female_shuangkuaisisi_uranus_bigtts', '通用场景'),
  AvatarVoice('佩奇猪 2.0', 'zh_female_peiqi_uranus_bigtts', '视频配音'),
  AvatarVoice('邻家女孩 2.0', 'zh_female_linjianvhai_uranus_bigtts', '通用场景'),
  AvatarVoice('少年梓辛 2.0', 'zh_male_shaonianzixin_uranus_bigtts', '通用场景'),
  AvatarVoice('猴哥 2.0', 'zh_male_sunwukong_uranus_bigtts', '视频配音'),
  AvatarVoice('Tina老师 2.0', 'zh_female_yingyujiaoxue_uranus_bigtts', '教育场景'),
  AvatarVoice('暖阳女声 2.0', 'zh_female_kefunvsheng_uranus_bigtts', '客服场景'),
  AvatarVoice('儿童绘本 2.0', 'zh_female_xiaoxue_uranus_bigtts', '有声阅读'),
  AvatarVoice('大壹 2.0', 'zh_male_dayi_uranus_bigtts', '视频配音'),
  AvatarVoice('黑猫侦探社咪仔 2.0', 'zh_female_mizai_uranus_bigtts', '视频配音'),
  AvatarVoice('鸡汤女 2.0', 'zh_female_jitangnv_uranus_bigtts', '视频配音'),
  AvatarVoice('魅力女友 2.0', 'zh_female_meilinvyou_uranus_bigtts', '通用场景'),
  AvatarVoice('流畅女声 2.0', 'zh_female_liuchangnv_uranus_bigtts', '视频配音'),
  AvatarVoice('儒雅逸辰 2.0', 'zh_male_ruyayichen_uranus_bigtts', '视频配音'),
  AvatarVoice('Tim', 'en_male_tim_uranus_bigtts', '外语音色'),
  AvatarVoice('Dacey', 'en_female_dacey_uranus_bigtts', '外语音色'),
  AvatarVoice('Stokie', 'en_female_stokie_uranus_bigtts', '外语音色'),
  AvatarVoice('温柔妈妈 2.0', 'zh_female_wenroumama_uranus_bigtts', '通用场景'),
  AvatarVoice('解说小明 2.0', 'zh_male_jieshuoxiaoming_uranus_bigtts', '通用场景'),
  AvatarVoice('TVB女声 2.0', 'zh_female_tvbnv_uranus_bigtts', '通用场景'),
  AvatarVoice('译制片男 2.0', 'zh_male_yizhipiannan_uranus_bigtts', '通用场景'),
  AvatarVoice('俏皮女声 2.0', 'zh_female_qiaopinv_uranus_bigtts', '通用场景'),
  AvatarVoice('直率英子 2.0', 'zh_female_zhishuaiyingzi_uranus_bigtts', '角色扮演'),
  AvatarVoice('邻家男孩 2.0', 'zh_male_linjiananhai_uranus_bigtts', '通用场景'),
  AvatarVoice('四郎 2.0', 'zh_male_silang_uranus_bigtts', '角色扮演'),
  AvatarVoice('儒雅青年 2.0', 'zh_male_ruyaqingnian_uranus_bigtts', '通用场景'),
  AvatarVoice('擎苍 2.0', 'zh_male_qingcang_uranus_bigtts', '角色扮演'),
  AvatarVoice('熊二 2.0', 'zh_male_xionger_uranus_bigtts', '角色扮演'),
  AvatarVoice('樱桃丸子 2.0', 'zh_female_yingtaowanzi_uranus_bigtts', '角色扮演'),
  AvatarVoice('温暖阿虎 2.0', 'zh_male_wennuanahu_uranus_bigtts', '通用场景'),
  AvatarVoice('奶气萌娃 2.0', 'zh_male_naiqimengwa_uranus_bigtts', '通用场景'),
  AvatarVoice('婆婆 2.0', 'zh_female_popo_uranus_bigtts', '通用场景'),
  AvatarVoice('高冷御姐 2.0', 'zh_female_gaolengyujie_uranus_bigtts', '通用场景'),
  AvatarVoice('傲娇霸总 2.0', 'zh_male_aojiaobazong_uranus_bigtts', '通用场景'),
  AvatarVoice('懒音绵宝 2.0', 'zh_male_lanyinmianbao_uranus_bigtts', '角色扮演'),
  AvatarVoice('反卷青年 2.0', 'zh_male_fanjuanqingnian_uranus_bigtts', '通用场景'),
  AvatarVoice('温柔淑女 2.0', 'zh_female_wenroushunv_uranus_bigtts', '通用场景'),
  AvatarVoice('古风少御 2.0', 'zh_female_gufengshaoyu_uranus_bigtts', '角色扮演'),
  AvatarVoice('活力小哥 2.0', 'zh_male_huolixiaoge_uranus_bigtts', '通用场景'),
  AvatarVoice('霸气青叔 2.0', 'zh_male_baqiqingshu_uranus_bigtts', '有声阅读'),
  AvatarVoice('悬疑解说 2.0', 'zh_male_xuanyijieshuo_uranus_bigtts', '有声阅读'),
  AvatarVoice('萌丫头 2.0', 'zh_female_mengyatou_uranus_bigtts', '通用场景'),
  AvatarVoice('贴心女声 2.0', 'zh_female_tiexinnvsheng_uranus_bigtts', '通用场景'),
  AvatarVoice('鸡汤妹妹 2.0', 'zh_female_jitangmei_uranus_bigtts', '通用场景'),
  AvatarVoice('磁性解说男声 2.0', 'zh_male_cixingjieshuonan_uranus_bigtts', '通用场景'),
  AvatarVoice('亮嗓萌仔 2.0', 'zh_male_liangsangmengzai_uranus_bigtts', '通用场景'),
  AvatarVoice('开朗姐姐 2.0', 'zh_female_kailangjiejie_uranus_bigtts', '通用场景'),
  AvatarVoice('高冷沉稳 2.0', 'zh_male_gaolengchenwen_uranus_bigtts', '通用场景'),
  AvatarVoice('深夜播客 2.0', 'zh_male_shenyeboke_uranus_bigtts', '通用场景'),
  AvatarVoice('鲁班七号 2.0', 'zh_male_lubanqihao_uranus_bigtts', '角色扮演'),
  AvatarVoice('娇喘女声 2.0', 'zh_female_jiaochuannv_uranus_bigtts', '通用场景'),
  AvatarVoice('林潇 2.0', 'zh_female_linxiao_uranus_bigtts', '角色扮演'),
  AvatarVoice('玲玲姐姐 2.0', 'zh_female_lingling_uranus_bigtts', '角色扮演'),
  AvatarVoice('春日部姐姐 2.0', 'zh_female_chunribu_uranus_bigtts', '角色扮演'),
  AvatarVoice('唐僧 2.0', 'zh_male_tangseng_uranus_bigtts', '角色扮演'),
  AvatarVoice('庄周 2.0', 'zh_male_zhuangzhou_uranus_bigtts', '角色扮演'),
  AvatarVoice('开朗弟弟 2.0', 'zh_male_kailangdidi_uranus_bigtts', '通用场景'),
  AvatarVoice('猪八戒 2.0', 'zh_male_zhubajie_uranus_bigtts', '角色扮演'),
  AvatarVoice('感冒电音姐姐 2.0', 'zh_female_ganmaodianyin_uranus_bigtts', '角色扮演'),
  AvatarVoice('谄媚女声 2.0', 'zh_female_chanmeinv_uranus_bigtts', '通用场景'),
  AvatarVoice('女雷神 2.0', 'zh_female_nvleishen_uranus_bigtts', '角色扮演'),
  AvatarVoice('亲切女声 2.0', 'zh_female_qinqienv_uranus_bigtts', '通用场景'),
  AvatarVoice('快乐小东 2.0', 'zh_male_kuailexiaodong_uranus_bigtts', '通用场景'),
  AvatarVoice('开朗学长 2.0', 'zh_male_kailangxuezhang_uranus_bigtts', '通用场景'),
  AvatarVoice('悠悠君子 2.0', 'zh_male_youyoujunzi_uranus_bigtts', '通用场景'),
  AvatarVoice('文静毛毛 2.0', 'zh_female_wenjingmaomao_uranus_bigtts', '通用场景'),
  AvatarVoice('知性女声 2.0', 'zh_female_zhixingnv_uranus_bigtts', '通用场景'),
  AvatarVoice('清爽男大 2.0', 'zh_male_qingshuangnanda_uranus_bigtts', '通用场景'),
  AvatarVoice('渊博小叔 2.0', 'zh_male_yuanboxiaoshu_uranus_bigtts', '通用场景'),
  AvatarVoice('阳光青年 2.0', 'zh_male_yangguangqingnian_uranus_bigtts', '通用场景'),
  AvatarVoice('清澈梓梓 2.0', 'zh_female_qingchezizi_uranus_bigtts', '通用场景'),
  AvatarVoice('甜美悦悦 2.0', 'zh_female_tianmeiyueyue_uranus_bigtts', '通用场景'),
  AvatarVoice('心灵鸡汤 2.0', 'zh_female_xinlingjitang_uranus_bigtts', '通用场景'),
  AvatarVoice('温柔小哥 2.0', 'zh_male_wenrouxiaoge_uranus_bigtts', '通用场景'),
  AvatarVoice('柔美女友 2.0', 'zh_female_roumeinvyou_uranus_bigtts', '通用场景'),
  AvatarVoice('东方浩然 2.0', 'zh_male_dongfanghaoran_uranus_bigtts', '通用场景'),
  AvatarVoice('温柔小雅 2.0', 'zh_female_wenrouxiaoya_uranus_bigtts', '通用场景'),
  AvatarVoice('天才童声 2.0', 'zh_male_tiancaitongsheng_uranus_bigtts', '通用场景'),
  AvatarVoice('武则天 2.0', 'zh_female_wuzetian_uranus_bigtts', '角色扮演'),
  AvatarVoice('顾姐 2.0', 'zh_female_gujie_uranus_bigtts', '角色扮演'),
  AvatarVoice('广告解说 2.0', 'zh_male_guanggaojieshuo_uranus_bigtts', '通用场景'),
  AvatarVoice('少儿故事 2.0', 'zh_female_shaoergushi_uranus_bigtts', '有声阅读'),
];

const String kDoubaoDefaultVoiceId = 'zh_female_vv_uranus_bigtts';

const List<AvatarVoice> kQwenOmniVoices = <AvatarVoice>[
  AvatarVoice('甜甜 Tina', 'Tina', '中文（普通话）'),
  AvatarVoice('林欣宜 Cindy', 'Cindy', '中文（台湾口音）'),
  AvatarVoice('清欢 Liora Mira', 'Liora Mira', '中文（普通话）'),
  AvatarVoice('知芝 Sunnybobi', 'Sunnybobi', '中文（普通话）'),
  AvatarVoice('林川野 Raymond', 'Raymond', '中文（普通话）'),
  AvatarVoice('晨煦 Ethan', 'Ethan', '中文（普通话）'),
  AvatarVoice('予安 Theo Calm', 'Theo Calm', '中文（普通话）'),
  AvatarVoice('苏瑶 Serena', 'Serena', '中文（普通话）'),
  AvatarVoice('厚 Harvey', 'Harvey', '中文（普通话）'),
  AvatarVoice('四月 Maia', 'Maia', '中文（普通话）'),
  AvatarVoice('江晨 Evan', 'Evan', '中文（普通话）'),
  AvatarVoice('小乔妹 Qiao', 'Qiao', '中文（台湾口音）'),
  AvatarVoice('茉兔 Momo', 'Momo', '中文（普通话）'),
  AvatarVoice('伟伦 Wil', 'Wil', '中文（普通话）'),
  AvatarVoice('安琪 Angel', 'Angel', '中文（普通话）'),
  AvatarVoice('李公公 Li Cassian', 'Li Cassian', '中文（普通话）'),
  AvatarVoice('舒然 Mia', 'Mia', '中文（普通话）'),
  AvatarVoice('阿逗 Joyner', 'Joyner', '中文（普通话）'),
  AvatarVoice('金爷 Gold', 'Gold', '中文（普通话）'),
  AvatarVoice('卡捷琳娜 Katerina', 'Katerina', '中文（普通话）'),
  AvatarVoice('甜茶 Ryan', 'Ryan', '中文（普通话）'),
  AvatarVoice('詹妮弗 Jennifer', 'Jennifer', '中文（普通话）'),
  AvatarVoice('艾登 Aiden', 'Aiden', '中文（普通话）'),
  AvatarVoice('敏儿 Mione', 'Mione', '中文（普通话）'),
  AvatarVoice('晴儿 Sunny', 'Sunny', '中文（四川话）'),
  AvatarVoice('晓东 Dylan', 'Dylan', '中文（北京话）'),
  AvatarVoice('程川 Eric', 'Eric', '中文（四川话）'),
  AvatarVoice('李彼得 Peter', 'Peter', '中文（天津话）'),
  AvatarVoice('阿樸伯 Joseph Chen', 'Joseph Chen', '中文（闽南话）'),
  AvatarVoice('秦川 Marcus', 'Marcus', '中文（陕西话）'),
  AvatarVoice('老李 Li', 'Li', '中文（南京话）'),
  AvatarVoice('阿清', 'Kiki', '中文（粤语）'),
  AvatarVoice('阿强 Rocky', 'Rocky', '中文（广东话）'),
  AvatarVoice('素熙 Sohee', 'Sohee', '中文（普通话）'),
  AvatarVoice('莱恩 Lenn', 'Lenn', '中文（普通话）'),
  AvatarVoice('小野杏 Ono Anna', 'Ono Anna', '中文（普通话）'),
  AvatarVoice('索尼莎 Sonrisa', 'Sonrisa', '中文（普通话）'),
  AvatarVoice('博德加 Bodega', 'Bodega', '中文（普通话）'),
  AvatarVoice('埃米尔安 Emilien', 'Emilien', '中文（普通话）'),
  AvatarVoice('安德雷 Andre', 'Andre', '中文（普通话）'),
  AvatarVoice('拉迪奥·戈尔 Radio Gol', 'Radio Gol', '中文（普通话）'),
  AvatarVoice('阿列克 Alek', 'Alek', '中文（普通话）'),
  AvatarVoice('阿力 Rizky', 'Rizky', '中文（普通话）'),
  AvatarVoice('萝雅 Roya', 'Roya', '中文（普通话）'),
  AvatarVoice('阿尔达 Arda', 'Arda', '中文（普通话）'),
  AvatarVoice('阿幸 Hana', 'Hana', '中文（普通话）'),
  AvatarVoice('多尔切 Dolce', 'Dolce', '中文（普通话）'),
  AvatarVoice('雅克 Jakub', 'Jakub', '中文（普通话）'),
  AvatarVoice('海娜 Griet', 'Griet', '中文（普通话）'),
  AvatarVoice('玛丽娜 Marina', 'Marina', '中文（普通话）'),
  AvatarVoice('西芮 Siiri', 'Siiri', '中文（普通话）'),
  AvatarVoice('林恩 Ingrid', 'Ingrid', '中文（普通话）'),
  AvatarVoice('海娜 Sigga', 'Sigga', '中文（普通话）'),
  AvatarVoice('雅娜 Bea', 'Bea', '中文（普通话）'),
  AvatarVoice('思怡 Chloe', 'Chloe', '中文（普通话）'),
];

const String kQwenOmniDefaultVoiceId = 'Tina';

const AvatarVoiceSet kDoubaoVoiceSet = AvatarVoiceSet(
  label: '豆包 doubao',
  voices: kDoubaoVoices,
  defaultVoiceId: kDoubaoDefaultVoiceId,
);

const AvatarVoiceSet kQwenOmniVoiceSet = AvatarVoiceSet(
  label: '千问 qwen_omni',
  voices: kQwenOmniVoices,
  defaultVoiceId: kQwenOmniDefaultVoiceId,
);
