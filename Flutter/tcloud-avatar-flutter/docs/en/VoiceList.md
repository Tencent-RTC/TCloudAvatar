# Voice List

Shared by all platforms: the same voice ID works on Flutter, Web, Android, and iOS.

Pass the `voice_type` value below as `voiceId` when creating a task; you can also switch it while the task is running.

| Platform | At creation | At runtime |
|---|---|---|
| Flutter | `TCloudAvatarOptions(voiceId: "...")` | `client.updateVoice(voiceId)` |
| Web | `options.voiceId` | `updateVoice(voiceId)` |
| Android | `TCloudAvatarOptions.setVoiceId("...")` | `updateVoice(String)` |
| iOS | `options.voiceId = @"..."` | `updateVoice:@"..."` |

**Notes:**

1. The voice must match the speech model (`ttsModel`) used to create the task: `qwen_omni` and `doubao` voices are not interchangeable.
2. Provide `voiceId` or a cloned voice — one is required; if unsure, use the recommended voice for the model (doubao: Vivi 2.0 / qwen_omni: Tina).
3. `voice_type` is case-sensitive. Copy it exactly as shown.
4. The speech model cannot be changed after creation; at runtime you can only switch to another voice of the **same model**.

## Real-Time Avatar (provider=qwen_omni)

Except for the Chinese accent/dialect column, all voices below support the same set of languages:

English, French, German, Russian, Italian, Spanish, Portuguese, Japanese, Korean, Thai, Indonesian, Arabic, Vietnamese, Turkish, Finnish, Polish, Hindi, Dutch, Czech, Urdu, Tagalog, Swedish, Danish, Hebrew, Icelandic, Malay, Norwegian, Persian.

| Voice name | voice_type | Scenario description | Chinese accent/dialect |
|---|---|---|---|
| 甜甜 Tina | Tina | A milk-tea girl — sweet and warm | Chinese |
| 林欣宜 Cindy | Cindy | A girl with a soft, coquettish Taiwanese way of speaking | Chinese (Taiwanese accent) |
| 清欢 Liora Mira | Liora Mira | Weaves the warmth of everyday life with her voice | Chinese |
| 知芝 Sunnybobi | Sunnybobi | An easy-going, socially awkward girl next door | Chinese |
| 林川野 Raymond | Raymond | A clear-voiced homebody who lives on takeout | Chinese |
| 晨煦 Ethan | Ethan | Standard Mandarin with a slight northern accent. Sunny, warm, energetic, youthful | Chinese |
| 予安 Theo Calm | Theo Calm | Conveys understanding in silence and heals in speech | Chinese |
| 苏瑶 Serena | Serena | A gentle young woman | Chinese |
| 厚 Harvey | Harvey | My voice comes from the passage of time — low, gentle, with a hint of coffee and old books | Chinese |
| 四月 Maia | Maia | Where intellect meets gentleness | Chinese |
| 江晨 Evan | Evan | A male university student — the younger, devoted type | Chinese |
| 小乔妹 Qiao | Qiao | Crucial point! She is not merely cute — sweet on the surface, full of personality underneath | Chinese (Taiwanese accent) |
| 茉兔 Momo | Momo | Playful and silly, here to make you laugh | Chinese |
| 伟伦 Wil | Wil | A young man who grew up in Shenzhen with a Hong Kong/Taiwan accent | Chinese |
| 安琪 Angel | Angel | A slightly Taiwanese accent — and she is super sweet! | Chinese |
| 李公公 Li Cassian | Li Cassian | Three parts silence, seven parts reading the room | Chinese |
| 舒然 Mia | Mia | A lifestyle artist who conveys slow-living aesthetics and everyday healing through a delicate voice | Chinese |
| 阿逗 Joyner | Joyner | Funny, over the top, down to earth | Chinese |
| 金爷 Gold | Gold | A West Coast Black rapper | Chinese |
| 卡捷琳娜 Katerina | Katerina | A mature, commanding female voice with a lingering cadence | Chinese |
| 甜茶 Ryan | Ryan | Full of rhythm and drama — authenticity and tension in dance | Chinese |
| 詹妮弗 Jennifer | Jennifer | A brand-grade, cinematic American English female voice | Chinese |
| 艾登 Aiden | Aiden | An American English big boy who is a master in the kitchen | Chinese |
| 敏儿 Mione | Mione | A mature, intellectual British girl next door | Chinese |
| 晴儿 Sunny | Sunny | A Sichuan girl who is sweet to your core | Chinese (Sichuan dialect) |
| 晓东 Dylan | Dylan | A youth who grew up in a Beijing hutong | Chinese (Beijing dialect) |
| 程川 Eric | Eric | A Chengdu, Sichuan man who stands out from the everyday | Chinese (Sichuan dialect) |
| 李彼得 Peter | Peter | Tianjin crosstalk — a professional supporting comic | Chinese (Tianjin dialect) |
| 阿樸伯 Joseph Chen | Joseph Chen | I am Uncle Pu, real name Chen Zhipu, an old Nanyang overseas Chinese. | Chinese (Minnan dialect) |
| 秦川 Marcus | Marcus | Broad-faced and sparing with words, honest-hearted with a deep voice — the flavour of old Shaanxi. | Chinese (Shaanxi dialect) |
| 老李 Li | Li | A grumbling old uncle | Chinese (Nanjing dialect) |
| 阿清 | Kiki | A sweet Hong Kong girl — your bestie | Chinese (Cantonese) |
| 阿强 Rocky | Rocky | A Qiang who is witty and humorous, here to keep you company online | Chinese (Cantonese) |
| 素熙 Sohee | Sohee | A gentle, cheerful, emotionally rich Korean noona | Chinese |
| 莱恩 Lenn | Lenn | Rationality underneath, rebellion in the details — a German youth who listens to post-punk even in a suit. | Chinese |
| 小野杏 Ono Anna | Ono Anna | A mischievous childhood sweetheart | Chinese |
| 索尼莎 Sonrisa | Sonrisa | A warm, cheerful Latina big sister | Chinese |
| 博德加 Bodega | Bodega | A warm Spanish uncle | Chinese |
| 埃米尔安 Emilien | Emilien | A romantic French big brother | Chinese |
| 安德雷 Andre | Andre | A magnetic-voiced, naturally comfortable, steady young man | Chinese |
| 拉迪奥·戈尔 Radio Gol | Radio Gol | Football poet Rádio Gol! Today I will commentate the match with nothing but names. | Chinese |
| 阿列克 Alek | Alek | The moment he speaks, you hear the cold of the fighting nation — and the warmth under the woollen coat | Chinese |
| 阿力 Rizky | Rizky | A young Indonesian man with a distinctive voice | Chinese |
| 萝雅 Roya | Roya | A sporty girl with a free heart. | Chinese |
| 阿尔达 Arda | Arda | Neither high nor low — crisp and clean with a warm, gentle bearing | Chinese |
| 阿幸 Hana | Hana | A mature Vietnamese sister who loves dogs | Chinese |
| 多尔切 Dolce | Dolce | A languid Italian uncle | Chinese |
| 雅克 Jakub | Jakub | An artsy youth from a small Polish town with a magnetic, sensual voice | Chinese |
| 海娜 Griet | Griet | A mature, artistic Dutch woman | Chinese |
| 艾莉卡 Eliška | Eliška | Every word carries the craftsmanship and warmth of Central Europe | Chinese |
| 玛丽娜 Marina | Marina | A girl who grew up in a multicultural city. | Chinese |
| 西芮 Siiri | Siiri | Reserved and gentle, speaking slowly like ripples on a lake | Chinese |
| 林恩 Ingrid | Ingrid | A Norwegian country girl | Chinese |
| 海娜 Sigga | Sigga | An intellectual young woman from an Icelandic small town | Chinese |
| 雅娜 Bea | Bea | A sweet Filipina girl who loves coffee | Chinese |
| 思怡 Chloe | Chloe | A Malaysian white-collar woman | Chinese |

## Real-Time Avatar (provider=doubao, China mainland environment)

| Voice name | voice_type | Scenario | Supported languages or dialects |
|---|---|---|---|
| Vivi 2.0 | zh_female_vv_uranus_bigtts | General | Languages: Chinese、Japanese、Indonesian、Mexican Spanish / Dialects: Cantonese、Shanghainese、Henan dialect、Beijing dialect、Tianjin dialect、Sichuan dialect、Shaanxi dialect、Northeastern dialect |
| 小何 2.0 | zh_female_xiaohe_uranus_bigtts | General | Languages: Chinese / Dialects: Cantonese、Shanghainese、Henan dialect、Beijing dialect、Tianjin dialect、Sichuan dialect、Shaanxi dialect、Northeastern dialect |
| 云舟 2.0 | zh_male_m191_uranus_bigtts | General | Languages: Chinese / Dialects: Cantonese、Shanghainese、Henan dialect、Beijing dialect、Tianjin dialect、Sichuan dialect、Shaanxi dialect、Northeastern dialect |
| 小天 2.0 | zh_male_taocheng_uranus_bigtts | General | Languages: Chinese / Dialects: Cantonese、Shanghainese、Henan dialect、Beijing dialect、Tianjin dialect、Sichuan dialect、Shaanxi dialect、Northeastern dialect |
| 刘飞 2.0 | zh_male_liufei_uranus_bigtts | General | Chinese |
| 魅力苏菲 2.0 | zh_female_sophie_uranus_bigtts | General | Chinese |
| 清新女声 2.0 | zh_female_qingxinnvsheng_uranus_bigtts | General | Chinese |
| 知性灿灿 2.0 | zh_female_cancan_uranus_bigtts | Role-play | Chinese |
| 撒娇学妹 2.0 | zh_female_sajiaoxuemei_uranus_bigtts | Role-play | Chinese |
| 甜美小源 2.0 | zh_female_tianmeixiaoyuan_uranus_bigtts | General | Chinese |
| 甜美桃子 2.0 | zh_female_tianmeitaozi_uranus_bigtts | General | Chinese |
| 爽快思思 2.0 | zh_female_shuangkuaisisi_uranus_bigtts | General | Chinese |
| 佩奇猪 2.0 | zh_female_peiqi_uranus_bigtts | Video dubbing | Chinese |
| 邻家女孩 2.0 | zh_female_linjianvhai_uranus_bigtts | General | Chinese |
| 少年梓辛 2.0 | zh_male_shaonianzixin_uranus_bigtts | General | Chinese |
| 猴哥 2.0 | zh_male_sunwukong_uranus_bigtts | Video dubbing | Chinese |
| Tina老师 2.0 | zh_female_yingyujiaoxue_uranus_bigtts | Education | Chinese、British English |
| 暖阳女声 2.0 | zh_female_kefunvsheng_uranus_bigtts | Customer service | Chinese |
| 儿童绘本 2.0 | zh_female_xiaoxue_uranus_bigtts | Audiobook | Chinese |
| 大壹 2.0 | zh_male_dayi_uranus_bigtts | Video dubbing | Chinese |
| 黑猫侦探社咪仔 2.0 | zh_female_mizai_uranus_bigtts | Video dubbing | Chinese |
| 鸡汤女 2.0 | zh_female_jitangnv_uranus_bigtts | Video dubbing | Chinese |
| 魅力女友 2.0 | zh_female_meilinvyou_uranus_bigtts | General | Chinese |
| 流畅女声 2.0 | zh_female_liuchangnv_uranus_bigtts | Video dubbing | Chinese |
| 儒雅逸辰 2.0 | zh_male_ruyayichen_uranus_bigtts | Video dubbing | Chinese |
| Tim | en_male_tim_uranus_bigtts | Foreign-language voice | American English |
| Dacey | en_female_dacey_uranus_bigtts | Foreign-language voice | American English |
| Stokie | en_female_stokie_uranus_bigtts | Foreign-language voice | American English |
| 温柔妈妈 2.0 | zh_female_wenroumama_uranus_bigtts | General | Chinese |
| 解说小明 2.0 | zh_male_jieshuoxiaoming_uranus_bigtts | General | Chinese |
| TVB女声 2.0 | zh_female_tvbnv_uranus_bigtts | General | Chinese |
| 译制片男 2.0 | zh_male_yizhipiannan_uranus_bigtts | General | Chinese |
| 俏皮女声 2.0 | zh_female_qiaopinv_uranus_bigtts | General | Chinese |
| 直率英子 2.0 | zh_female_zhishuaiyingzi_uranus_bigtts | Role-play | Chinese |
| 邻家男孩 2.0 | zh_male_linjiananhai_uranus_bigtts | General | Chinese |
| 四郎 2.0 | zh_male_silang_uranus_bigtts | Role-play | Chinese |
| 儒雅青年 2.0 | zh_male_ruyaqingnian_uranus_bigtts | General | Chinese |
| 擎苍 2.0 | zh_male_qingcang_uranus_bigtts | Role-play | Chinese |
| 熊二 2.0 | zh_male_xionger_uranus_bigtts | Role-play | Chinese |
| 樱桃丸子 2.0 | zh_female_yingtaowanzi_uranus_bigtts | Role-play | Chinese |
| 温暖阿虎 2.0 | zh_male_wennuanahu_uranus_bigtts | General | Chinese |
| 奶气萌娃 2.0 | zh_male_naiqimengwa_uranus_bigtts | General | Chinese |
| 婆婆 2.0 | zh_female_popo_uranus_bigtts | General | Chinese |
| 高冷御姐 2.0 | zh_female_gaolengyujie_uranus_bigtts | General | Chinese |
| 傲娇霸总 2.0 | zh_male_aojiaobazong_uranus_bigtts | General | Chinese |
| 懒音绵宝 2.0 | zh_male_lanyinmianbao_uranus_bigtts | Role-play | Chinese |
| 反卷青年 2.0 | zh_male_fanjuanqingnian_uranus_bigtts | General | Chinese |
| 温柔淑女 2.0 | zh_female_wenroushunv_uranus_bigtts | General | Chinese |
| 古风少御 2.0 | zh_female_gufengshaoyu_uranus_bigtts | Role-play | Chinese |
| 活力小哥 2.0 | zh_male_huolixiaoge_uranus_bigtts | General | Chinese |
| 霸气青叔 2.0 | zh_male_baqiqingshu_uranus_bigtts | Audiobook | Chinese |
| 悬疑解说 2.0 | zh_male_xuanyijieshuo_uranus_bigtts | Audiobook | Chinese |
| 萌丫头 2.0 | zh_female_mengyatou_uranus_bigtts | General | Chinese |
| 贴心女声 2.0 | zh_female_tiexinnvsheng_uranus_bigtts | General | Chinese |
| 鸡汤妹妹 2.0 | zh_female_jitangmei_uranus_bigtts | General | Chinese |
| 磁性解说男声 2.0 | zh_male_cixingjieshuonan_uranus_bigtts | General | Chinese |
| 亮嗓萌仔 2.0 | zh_male_liangsangmengzai_uranus_bigtts | General | Chinese |
| 开朗姐姐 2.0 | zh_female_kailangjiejie_uranus_bigtts | General | Chinese |
| 高冷沉稳 2.0 | zh_male_gaolengchenwen_uranus_bigtts | General | Chinese |
| 深夜播客 2.0 | zh_male_shenyeboke_uranus_bigtts | General | Chinese |
| 鲁班七号 2.0 | zh_male_lubanqihao_uranus_bigtts | Role-play | Chinese |
| 娇喘女声 2.0 | zh_female_jiaochuannv_uranus_bigtts | General | Chinese |
| 林潇 2.0 | zh_female_linxiao_uranus_bigtts | Role-play | Chinese |
| 玲玲姐姐 2.0 | zh_female_lingling_uranus_bigtts | Role-play | Chinese |
| 春日部姐姐 2.0 | zh_female_chunribu_uranus_bigtts | Role-play | Chinese |
| 唐僧 2.0 | zh_male_tangseng_uranus_bigtts | Role-play | Chinese |
| 庄周 2.0 | zh_male_zhuangzhou_uranus_bigtts | Role-play | Chinese |
| 开朗弟弟 2.0 | zh_male_kailangdidi_uranus_bigtts | General | Chinese |
| 猪八戒 2.0 | zh_male_zhubajie_uranus_bigtts | Role-play | Chinese |
| 感冒电音姐姐 2.0 | zh_female_ganmaodianyin_uranus_bigtts | Role-play | Chinese |
| 谄媚女声 2.0 | zh_female_chanmeinv_uranus_bigtts | General | Chinese |
| 女雷神 2.0 | zh_female_nvleishen_uranus_bigtts | Role-play | Chinese |
| 亲切女声 2.0 | zh_female_qinqienv_uranus_bigtts | General | Chinese |
| 快乐小东 2.0 | zh_male_kuailexiaodong_uranus_bigtts | General | Chinese |
| 开朗学长 2.0 | zh_male_kailangxuezhang_uranus_bigtts | General | Chinese |
| 悠悠君子 2.0 | zh_male_youyoujunzi_uranus_bigtts | General | Chinese |
| 文静毛毛 2.0 | zh_female_wenjingmaomao_uranus_bigtts | General | Chinese |
| 知性女声 2.0 | zh_female_zhixingnv_uranus_bigtts | General | Chinese |
| 清爽男大 2.0 | zh_male_qingshuangnanda_uranus_bigtts | General | Chinese |
| 渊博小叔 2.0 | zh_male_yuanboxiaoshu_uranus_bigtts | General | Chinese |
| 阳光青年 2.0 | zh_male_yangguangqingnian_uranus_bigtts | General | Chinese |
| 清澈梓梓 2.0 | zh_female_qingchezizi_uranus_bigtts | General | Chinese |
| 甜美悦悦 2.0 | zh_female_tianmeiyueyue_uranus_bigtts | General | Chinese |
| 心灵鸡汤 2.0 | zh_female_xinlingjitang_uranus_bigtts | General | Chinese |
| 温柔小哥 2.0 | zh_male_wenrouxiaoge_uranus_bigtts | General | Chinese |
| 柔美女友 2.0 | zh_female_roumeinvyou_uranus_bigtts | General | Chinese |
| 东方浩然 2.0 | zh_male_dongfanghaoran_uranus_bigtts | General | Chinese |
| 温柔小雅 2.0 | zh_female_wenrouxiaoya_uranus_bigtts | General | Chinese |
| 天才童声 2.0 | zh_male_tiancaitongsheng_uranus_bigtts | General | Chinese |
| 武则天 2.0 | zh_female_wuzetian_uranus_bigtts | Role-play | Chinese |
| 顾姐 2.0 | zh_female_gujie_uranus_bigtts | Role-play | Chinese |
| 广告解说 2.0 | zh_male_guanggaojieshuo_uranus_bigtts | General | Chinese |
| 少儿故事 2.0 | zh_female_shaoergushi_uranus_bigtts | Audiobook | Chinese |
| Charlie 2.0 | ICL_uranus_en_female_charlie_tob | Foreign-language voice | American English |
| Ethan 2.0 | ICL_uranus_en_male_ethan_tob | Foreign-language voice | Australian English |
| Alastor 2.0 | ICL_uranus_en_male_alastor_tob | Foreign-language voice | British English |
| Chucky 2.0 | ICL_uranus_en_male_chucky_tob | Foreign-language voice | American English |
| Noah 2.0 | ICL_uranus_en_male_noah_tob | Foreign-language voice | American English |
| Jigsaw 2.0 | ICL_uranus_en_male_jigsaw_tob | Foreign-language voice | American English |
| Clown Man 2.0 | ICL_uranus_en_male_clown_man_tob | Foreign-language voice | American English |
| Cartoon Chef 2.0 | ICL_uranus_en_male_cartoon_chef_tob | Foreign-language voice | American English |
| Frosty Man 2.0 | ICL_uranus_en_male_frosty_man_tob | Foreign-language voice | American English |
| The Grinch 2.0 | ICL_uranus_en_male_the_grinch_tob | Foreign-language voice | American English |
| Kevin McCallister 2.0 | ICL_uranus_en_male_kevin_mccallister_tob | Foreign-language voice | American English |
| Michael 2.0 | ICL_uranus_en_male_michael_tob | Foreign-language voice | American English |
| Big Boogie 2.0 | ICL_uranus_en_male_big_boogie_tob | Foreign-language voice | American English |
| Xavier 2.0 | ICL_uranus_en_male_xavier_tob | Foreign-language voice | American English |
| Zayne 2.0 | ICL_uranus_en_male_zayne_tob | Foreign-language voice | American English |
| 客服婉君 2.0 | ICL_uranus_zh_female_kefuwanjun_tob | Customer service | Chinese |
| 营销小楠 2.0 | ICL_uranus_zh_female_yingxiaokefu_v2_tob | Customer service | Chinese |
| 傲娇女友 2.0 | ICL_uranus_zh_female_aojiaonvyou_tob | Role-play, S2S-SC | Chinese |
| 傲慢娇声 2.0 | ICL_uranus_zh_female_aomanjiaosheng_tob | Role-play | Chinese |
| 邪魅女王 2.0 | ICL_uranus_zh_female_xiemeinvwang_tob | Role-play | Chinese |
| 病娇姐姐 2.0 | ICL_uranus_zh_female_bingjiaojiejie_tob | Role-play, S2S-SC | Chinese |
| 病娇萌妹 2.0 | ICL_uranus_zh_female_bingjiaomengmei_tob | Role-play | Chinese |
| 病弱少女 2.0 | ICL_uranus_zh_female_bingruoshaonv_tob | Role-play | Chinese |
| 成熟温柔 2.0 | ICL_uranus_zh_female_chengshuwenrou_tob | Role-play | Chinese |
| 成熟姐姐 2.0 | ICL_uranus_zh_female_chengshujiejie_tob | Role-play, S2S-SC | Chinese |
| 纯真少女 2.0 | ICL_uranus_zh_female_chunzhenshaonv_tob | Role-play | Chinese |
| 纯澈女生 2.0 | ICL_uranus_zh_female_chunchenvsheng_tob | General | Chinese |
| 妩媚可人 2.0 | ICL_uranus_zh_female_wumeikeren_tob | Role-play | Chinese |
| 乖巧可儿 2.0 | ICL_uranus_zh_female_guaiqiaokeer_tob | Customer service | Chinese |
| 和蔼奶奶 2.0 | ICL_uranus_zh_female_heainainai_tob | Video dubbing | Chinese |
| 活泼刁蛮 2.0 | ICL_uranus_zh_female_huopodiaoman_tob | Role-play | Chinese |
| 活泼女孩 2.0 | ICL_uranus_zh_female_huoponvhai_tob | Role-play | Chinese |
| 娇憨女王 2.0 | ICL_uranus_zh_female_jiaohannvwang_tob | Role-play | Chinese |
| 娇弱萝莉 2.0 | ICL_uranus_zh_female_jiaoruoluoli_tob | Role-play | Chinese |
| 假小子 2.0 | ICL_uranus_zh_female_jiaxiaozi_tob | Role-play | Chinese |
| 精灵向导 2.0 | ICL_uranus_zh_female_jinglingxiangdao_tob | Role-play | Chinese |
| 开朗婷婷 2.0 | ICL_uranus_zh_female_kailangtingting_tob | Customer service | Chinese |
| 开心小鸿 2.0 | ICL_uranus_zh_female_kaixinxiaohong_tob | Customer service | Chinese |
| 可爱女生 2.0 | ICL_uranus_zh_female_keainvsheng_tob | Role-play, S2S-SC | Chinese |
| 灵动欣欣 2.0 | ICL_uranus_zh_female_lingdongxinxin_tob | Customer service | Chinese |
| 邻居阿姨 2.0 | ICL_uranus_zh_female_linjuayi_tob | Video dubbing | Chinese |
| 甜美娇俏 2.0 | ICL_uranus_zh_female_tianmeijiaoqiao_tob | Role-play | Chinese |
| 清冷高雅 2.0 | ICL_uranus_zh_female_qinglenggaoya_tob | Role-play | Chinese |
| 理性圆子 2.0 | ICL_uranus_zh_female_lixingyuanzi_tob | Customer service | Chinese |
| 性感魅惑 2.0 | ICL_uranus_zh_female_xingganmeihuo_tob | Role-play | Chinese |
| 暖心茜茜 2.0 | ICL_uranus_zh_female_nuanxinqianqian_tob | Customer service | Chinese |
| 暖心学姐 2.0 | ICL_uranus_zh_female_nuanxinxuejie_tob | Role-play, S2S-SC | Chinese |
| 清甜莓莓 2.0 | ICL_uranus_zh_female_qingtianmeimei_tob | Customer service | Chinese |
| 清甜桃桃 2.0 | ICL_uranus_zh_female_qingtiantaotao_tob | Customer service | Chinese |
| 清晰小雪 2.0 | ICL_uranus_zh_female_qingxixiaoxue_tob | Customer service | Chinese |
| 倾心少女 2.0 | ICL_uranus_zh_female_qingxinshaonv_tob | Video dubbing | Chinese |
| 柔骨魂师 2.0 | ICL_uranus_zh_female_rouguhunshi_tob | Role-play | Chinese |
| 软萌糖糖 2.0 | ICL_uranus_zh_female_ruanmengtangtang_tob | Customer service | Chinese |
| 软萌团子 2.0 | ICL_uranus_zh_female_ruanmengtuanzi_tob | Customer service | Chinese |
| 甜美活泼 2.0 | ICL_uranus_zh_female_tianmeihuopo_tob | Role-play | Chinese |
| 甜美小橘 2.0 | ICL_uranus_zh_female_tianmeixiaoju_tob | Customer service | Chinese |
| 甜美小雨 2.0 | ICL_uranus_zh_female_tianmeixiaoyu_tob | Customer service | Chinese |
| 调皮公主 2.0 | ICL_uranus_zh_female_tiaopigongzhu_tob | Role-play | Chinese |
| 贴心女友 2.0 | ICL_uranus_zh_female_tiexinnvyou_tob | Role-play, S2S-SC | Chinese |
| 温柔女神 2.0 | ICL_uranus_zh_female_wenrounvshen_tob | General | Chinese |
| 温柔文雅 2.0 | ICL_uranus_zh_female_wenrouwenya_tob | General, S2S-SC | Chinese |
| 知心姐姐 2.0 | ICL_uranus_zh_female_zhixinjiejie_tob | General | Chinese |
| 妩媚御姐 2.0 | ICL_uranus_zh_female_wumeiyujie_tob | Role-play, S2S-SC | Chinese |
| 元气甜妹 2.0 | ICL_uranus_zh_female_yuanqitianmei_tob | General | Chinese |
| 邪魅御姐 2.0 | ICL_uranus_zh_female_xiemeiyujie_tob | Role-play | Chinese |
| 性感御姐 2.0 | ICL_uranus_zh_female_xingganyujie_tob | Role-play, S2S-SC | Chinese |
| 秀丽倩倩 2.0 | ICL_uranus_zh_female_xiuliqianqian_tob | Customer service | Chinese |
| 贴心闺蜜 2.0 | ICL_uranus_zh_female_tiexinguimi_tob | General | Chinese |
| 贴心妹妹 2.0 | ICL_uranus_zh_female_tiexinmeimei_tob | General | Chinese |
| 温柔白月光 2.0 | ICL_uranus_zh_female_wenroubaiyueguang_tob | General | Chinese |
| 初恋女友 2.0 | ICL_uranus_zh_female_chuliannvyou_tob | General | Chinese |
| 知性温婉 2.0 | ICL_uranus_zh_female_zhixingwenwan_tob | General | Chinese |
| 傲气凌人 2.0 | ICL_uranus_zh_male_aoqilingren_tob | Role-play, S2S-SC | Chinese |
| 黯刃秦主 2.0 | ICL_uranus_zh_male_anrenqinzhu_tob | Role-play | Chinese |
| 傲娇公子 2.0 | ICL_uranus_zh_male_aojiaogongzi_tob | Role-play, S2S-SC | Chinese |
| 傲娇精英 2.0 | ICL_uranus_zh_male_aojiaojingying_tob | Role-play, S2S-SC | Chinese |
| 傲慢青年 2.0 | ICL_uranus_zh_male_aomanqingnian_tob | Role-play | Chinese |
| 傲慢少爷 2.0 | ICL_uranus_zh_male_aomanshaoye_tob | Role-play, S2S-SC | Chinese |
| 枕边低语 2.0 | ICL_uranus_zh_male_zhenbiandiyu_tob | Role-play | Chinese |
| 霸道少爷 2.0 | ICL_uranus_zh_male_badaoshaoye_tob | Role-play, S2S-SC | Chinese |
| 霸道总裁 2.0 | ICL_uranus_zh_male_badaozongcai_tob | Role-play | Chinese |
| 病娇白莲 2.0 | ICL_uranus_zh_male_bingjiaobailian_tob | Role-play, S2S-SC | Chinese |
| 病娇弟弟 2.0 | ICL_uranus_zh_male_bingjiaodidi_tob | Role-play, S2S-SC | Chinese |
| 病娇哥哥 2.0 | ICL_uranus_zh_male_bingjiaogege_tob | Role-play | Chinese |
| 病娇男友 2.0 | ICL_uranus_zh_male_bingjiaonanyou_tob | Role-play | Chinese |
| 病娇少年 2.0 | ICL_uranus_zh_male_bingjiaoshaonian_tob | Role-play | Chinese |
| 病弱公子 2.0 | ICL_uranus_zh_male_bingruogongzi_tob | Role-play | Chinese |
| 病弱少年 2.0 | ICL_uranus_zh_male_bingruoshaonian_tob | Role-play | Chinese |
| 不羁青年 2.0 | ICL_uranus_zh_male_bujiqingnian_tob | Role-play | Chinese |
| 醇厚低音 2.0 | ICL_uranus_zh_male_chunhoudiyin_tob | Video dubbing | Chinese |
| 咆哮小哥 2.0 | ICL_uranus_zh_male_paoxiaoxiaoge_tob | Video dubbing | Chinese |
| 炀炀 2.0 | ICL_uranus_zh_male_yangyang_tob | General | Chinese |
| 孱弱少爷 2.0 | ICL_uranus_zh_male_chanruoshaoye_tob | Role-play | Chinese |
| 成熟总裁 2.0 | ICL_uranus_zh_male_chengshuzongcai_tob | Role-play, S2S-SC | Chinese |
| 沉稳明仔 2.0 | ICL_uranus_zh_male_chenwenmingzai_tob | Customer service | Chinese |
| 清逸苏感 2.0 | ICL_uranus_zh_male_qingyisugan_tob | Role-play | Chinese |
| 纯真学弟 2.0 | ICL_uranus_zh_male_chunzhenxuedi_tob | Role-play | Chinese |
| 磁性男嗓 2.0 | ICL_uranus_zh_male_cixingnansang_tob | Role-play, S2S-SC | Chinese |
| 醋精男生 2.0 | ICL_uranus_zh_male_cujingnansheng_tob | Role-play | Chinese |
| 醋精男友 2.0 | ICL_uranus_zh_male_cujingnanyou_tob | Role-play, S2S-SC | Chinese |
| 低音沉郁 2.0 | ICL_uranus_zh_male_diyinchenyu_tob | Role-play | Chinese |
| 风发少年 2.0 | ICL_uranus_zh_male_fengfashaonian_tob | Role-play, S2S-SC | Chinese |
| 儒雅公子 2.0 | ICL_uranus_zh_male_ruyagongzi_tob | Audiobook | Chinese |
| 腹黑公子 2.0 | ICL_uranus_zh_male_fuheigongzi_tob | Role-play, S2S-SC | Chinese |
| 干净少年 2.0 | ICL_uranus_zh_male_ganjingshaonian_tob | Role-play | Chinese |
| 高冷总裁 2.0 | ICL_uranus_zh_male_gaolengzongcai_tob | Role-play | Chinese |
| 孤傲公子 2.0 | ICL_uranus_zh_male_guaogongzi_tob | Role-play | Chinese |
| 孤高公子 2.0 | ICL_uranus_zh_male_gugaogongzi_tob | Role-play | Chinese |
| 诡异神秘 2.0 | ICL_uranus_zh_male_guiyishenmi_tob | Role-play | Chinese |
| 固执病娇 2.0 | ICL_uranus_zh_male_guzhibingjiao_tob | Role-play | Chinese |
| 憨厚敦实 2.0 | ICL_uranus_zh_male_hanhoudunshi_tob | Role-play | Chinese |
| 活力青年 2.0 | ICL_uranus_zh_male_huoliqingnian_tob | Role-play | Chinese |
| 活泼男友 2.0 | ICL_uranus_zh_male_huoponanyou_tob | Role-play | Chinese |
| 活泼爽朗 2.0 | ICL_uranus_zh_male_huoposhuanglang_tob | General | Chinese |
| 胡子叔叔 2.0 | ICL_uranus_zh_male_huzishushu_tob | Role-play | Chinese |
| 机甲智能 2.0 | ICL_uranus_zh_male_jijiazhineng_tob | Role-play | Chinese |
| 精英青年 2.0 | ICL_uranus_zh_male_jingyingqingnian_tob | Role-play | Chinese |
| 俊逸公子 2.0 | ICL_uranus_zh_male_junyigongzi_tob | Role-play | Chinese |
| 开朗轻快 2.0 | ICL_uranus_zh_male_kailangqingkuai_tob | General | Chinese |
| 开朗青年 2.0 | ICL_uranus_zh_male_kailangqingnian_tob | Role-play | Chinese |
| 蓝银草魂师 2.0 | ICL_uranus_zh_male_lanyincaohunshi_tob | Role-play | Chinese |
| 冷傲总裁 2.0 | ICL_uranus_zh_male_lengaozongcai_tob | Role-play | Chinese |
| 冷淡疏离 2.0 | ICL_uranus_zh_male_lengdanshuli_tob | Role-play | Chinese |
| 冷峻高智 2.0 | ICL_uranus_zh_male_lengjungaozhi_tob | Role-play | Chinese |
| 冷峻上司 2.0 | ICL_uranus_zh_male_lengjunshangsi_tob | Role-play | Chinese |
| 冷酷哥哥 2.0 | ICL_uranus_zh_male_lengkugege_tob | General | Chinese |
| 冷脸兄长 2.0 | ICL_uranus_zh_male_lenglianxiongzhang_tob | Role-play | Chinese |
| 冷脸学霸 2.0 | ICL_uranus_zh_male_lenglianxueba_tob | Role-play | Chinese |
| 冷漠男友 2.0 | ICL_uranus_zh_male_lengmonanyou_tob | Role-play | Chinese |
| 冷漠兄长 2.0 | ICL_uranus_zh_male_lengmoxiongzhang_tob | Role-play | Chinese |
| 凌云青年 2.0 | ICL_uranus_zh_male_lingyunqingnian_tob | Role-play | Chinese |
| 清冷矜贵 2.0 | ICL_uranus_zh_male_qinglengjingui_tob | Role-play | Chinese |
| 绿茶小哥 2.0 | ICL_uranus_zh_male_lvchaxiaoge_tob | Role-play | Chinese |
| 懵懂青年 2.0 | ICL_uranus_zh_male_mengdongqingnian_tob | Role-play | Chinese |
| 闷油瓶小哥 2.0 | ICL_uranus_zh_male_menyoupingxiaoge_tob | Role-play | Chinese |
| 嚣张小哥 2.0 | ICL_uranus_zh_male_xiaozhangxiaoge_tob | Role-play | Chinese |
| 粘人男友 2.0 | ICL_uranus_zh_male_nianrennanyou_tob | Role-play | Chinese |
| 内敛才俊 2.0 | ICL_uranus_zh_male_neiliancaijun_tob | Audiobook | Chinese |
| 暖心体贴 2.0 | ICL_uranus_zh_male_nuanxintitie_tob | General | Chinese |
| 翩翩公子 2.0 | ICL_uranus_zh_male_pianpiangongzi_tob | Role-play | Chinese |
| 沉稳优雅 2.0 | ICL_uranus_zh_male_chenwenyouya_tob | Role-play | Chinese |
| 青涩小生 2.0 | ICL_uranus_zh_male_qingsexiaosheng_tob | Role-play | Chinese |
| 青涩青年 2.0 | ICL_uranus_zh_male_qingseqingnian_tob | Role-play | Chinese |
| 清爽少年 2.0 | ICL_uranus_zh_male_qingshuangshaonian_tob | Role-play | Chinese |
| 清新波波 2.0 | ICL_uranus_zh_male_qingxinbobo_tob | Customer service | Chinese |
| 亲切青年 2.0 | ICL_uranus_zh_male_qinqieqingnian_tob | Role-play | Chinese |
| 亲切小卓 2.0 | ICL_uranus_zh_male_qinqiexiaozhuo_tob | Customer service | Chinese |
| 清朗温润 2.0 | ICL_uranus_zh_male_qinglangwenrun_tob | Role-play | Chinese |
| 热血少年 2.0 | ICL_uranus_zh_male_rexueshaonian_tob | Role-play | Chinese |
| 儒雅才俊 2.0 | ICL_uranus_zh_male_ruyacaijun_tob | Role-play | Chinese |
| 儒雅君子 2.0 | ICL_uranus_zh_male_ruyajunzi_tob | Role-play | Chinese |
| 儒雅总裁 2.0 | ICL_uranus_zh_male_ruyazongcai_tob | Role-play | Chinese |
| 撒娇男生 2.0 | ICL_uranus_zh_male_sajiaonansheng_tob | Role-play | Chinese |
| 撒娇男友 2.0 | ICL_uranus_zh_male_sajiaonanyou_tob | Role-play | Chinese |
| 撒娇粘人 2.0 | ICL_uranus_zh_male_sajiaonianren_tob | Role-play | Chinese |
| 洒脱青年 2.0 | ICL_uranus_zh_male_satuoqingnian_tob | Role-play | Chinese |
| 少年将军 2.0 | ICL_uranus_zh_male_shaonianjiangjun_tob | Role-play | Chinese |
| 深沉总裁 2.0 | ICL_uranus_zh_male_shenchenzongcai_tob | Role-play | Chinese |
| 机灵小伙 2.0 | ICL_uranus_zh_male_jilingxiaohuo_tob | General | Chinese |
| 神秘法师 2.0 | ICL_uranus_zh_male_shenmifashi_tob | Role-play | Chinese |
| 率真小伙 2.0 | ICL_uranus_zh_male_shuaizhenxiaohuo_tob | General | Chinese |
| 爽朗小阳 2.0 | ICL_uranus_zh_male_shuanglangxiaoyang_tob | Customer service | Chinese |
| 低沉缱绻 2.0 | ICL_uranus_zh_male_dichenqianquan_tob | Role-play | Chinese |
| 斯文青年 2.0 | ICL_uranus_zh_male_siwenqingnian_tob | Role-play | Chinese |
| 甜系男友 2.0 | ICL_uranus_zh_male_tianxinanyou_tob | Role-play | Chinese |
| 贴心男友 2.0 | ICL_uranus_zh_male_tiexinnanyou_tob | Role-play | Chinese |
| 温柔男同桌 2.0 | ICL_uranus_zh_male_wenrounantongzhuo_tob | Role-play | Chinese |
| 温柔男友 2.0 | ICL_uranus_zh_male_wenrounanyou_tob | Role-play | Chinese |
| 温柔学长 2.0 | ICL_uranus_zh_male_wenrouxuezhang_tob | Role-play | Chinese |
| 温润学者 2.0 | ICL_uranus_zh_male_wenrunxuezhe_tob | Role-play | Chinese |
| 温顺少年 2.0 | ICL_uranus_zh_male_wenshunshaonian_tob | Role-play | Chinese |
| 寡言小哥 2.0 | ICL_uranus_zh_male_guayanxiaoge_tob | Role-play | Chinese |
| 小侯爷 2.0 | ICL_uranus_zh_male_xiaohouye_tob | Role-play | Chinese |
| 奶气小生 2.0 | ICL_uranus_zh_male_naiqixiaosheng_tob | Role-play | Chinese |
| 潇洒随性 2.0 | ICL_uranus_zh_male_xiaosasuixing_tob | Role-play | Chinese |
| 温柔内敛 2.0 | ICL_uranus_zh_male_wenrouneilian_tob | Role-play | Chinese |
| 学霸男同桌 2.0 | ICL_uranus_zh_male_xuebanantongzhuo_tob | Role-play | Chinese |
| 学霸同桌 2.0 | ICL_uranus_zh_male_xuebatongzhuo_tob | Role-play | Chinese |
| 阳光洋洋 2.0 | ICL_uranus_zh_male_yangguangyangyang_tob | Customer service | Chinese |
| 温暖少年 2.0 | ICL_uranus_zh_male_wennuanshaonian_tob | Audiobook | Chinese |
| 意气少年 2.0 | ICL_uranus_zh_male_yiqishaonian_tob | Role-play | Chinese |
| 油腻大叔 2.0 | ICL_uranus_zh_male_younidashu_tob | Role-play | Chinese |
| 幽默大爷 2.0 | ICL_uranus_zh_male_youmodaye_tob | Role-play | Chinese |
| 幽默叔叔 2.0 | ICL_uranus_zh_male_youmoshushu_tob | Role-play | Chinese |
| 优柔帮主 2.0 | ICL_uranus_zh_male_youroubangzhu_tob | Role-play | Chinese |
| 优柔公子 2.0 | ICL_uranus_zh_male_yourougongzi_tob | Role-play | Chinese |
| 元气少年 2.0 | ICL_uranus_zh_male_yuanqishaonian_tob | Role-play | Chinese |
| 仗剑君子 2.0 | ICL_uranus_zh_male_zhangjianjunzi_tob | Role-play | Chinese |
| 仗剑侠客 2.0 | ICL_uranus_zh_male_zhangjianxiake_tob | Role-play | Chinese |
| 正直青年 2.0 | ICL_uranus_zh_male_zhengzhiqingnian_tob | Role-play | Chinese |
| 直率青年 2.0 | ICL_uranus_zh_male_zhishuaiqingnian_tob | Role-play | Chinese |
| 中二青年 2.0 | ICL_uranus_zh_male_zhongerqingnian_tob | Role-play | Chinese |
| 自负青年 2.0 | ICL_uranus_zh_male_zifuqingnian_tob | Role-play | Chinese |
| 自信青年 2.0 | ICL_uranus_zh_male_zixinqingnian_tob | Role-play | Chinese |
| 天才同桌 2.0 | ICL_uranus_zh_male_tiancaitongzhuo_tob | Role-play | Chinese |
| 清新沐沐 2.0 | ICL_uranus_zh_male_qingxinmumu_tob | Customer service | Chinese |
| 温婉珊珊 2.0 | ICL_uranus_zh_female_wenwanshanshan_tob | Customer service | Chinese |
| 热情艾娜 2.0 | ICL_uranus_zh_female_reqingaina_tob | Customer service | Chinese |
| 爽朗少年 2.0 | ICL_uranus_zh_male_shuanglangshaonian_tob | Role-play | Chinese |
| 轻盈朵朵 2.0 | ICL_uranus_zh_female_qingyingduoduo_tob | Customer service | Chinese |
