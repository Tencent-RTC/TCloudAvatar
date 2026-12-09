import 'package:flutter/material.dart';
import 'package:permission_handler/permission_handler.dart';
import 'package:tcloud_avatar/tcloud_avatar.dart';

import 'control_plane_call_page.dart';
import 'demo_config.dart';
import 'live_page.dart';
import 'local_usersig.dart';
import 'voices.dart';

/// 首页：只负责收集参数 + 申请权限，然后跳到数字人页。
class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  /// 顶部常量有值就预填，没值就留空让人手填。
  final TextEditingController _appId = TextEditingController(
    text: kTestSdkAppId.isEmpty ? null : kTestSdkAppId,
  );
  final TextEditingController _userId = TextEditingController(text: kTestUserId);
  final TextEditingController _secretKey = TextEditingController(
    text: kTestSecretKey.isEmpty ? null : kTestSecretKey,
  );
  final TextEditingController _userSig = TextEditingController();
  final TextEditingController _persona =
      TextEditingController(text: kDemoPersona);
  final TextEditingController _imageUrl =
      TextEditingController(text: kDemoAvatarImageUrl);

  /// 语音模型：决定可用音色清单，**创建任务后不可改**。
  TCloudAvatarTtsModel _ttsModel = kDemoTtsModel == 'qwen_omni'
      ? TCloudAvatarTtsModel.qwenOmni
      : TCloudAvatarTtsModel.doubao;

  /// 当前音色：不填服务端会直接拒绝建任务（`MissingParameter`）。
  String _voiceIdValue = kDemoVoiceId.isNotEmpty
      ? kDemoVoiceId
      : (kDemoTtsModel == 'qwen_omni'
          ? kQwenOmniVoiceSet.defaultVoiceId
          : kDoubaoVoiceSet.defaultVoiceId);

  /// 服务区域：国内 cn / 海外 global。建任务时生效，**创建后不可改**。
  TCloudAvatarRegion _region = kDemoRegion == 'global'
      ? TCloudAvatarRegion.global
      : TCloudAvatarRegion.cn;

  AvatarVoiceSet get _voiceSet =>
      _ttsModel == TCloudAvatarTtsModel.qwenOmni ? kQwenOmniVoiceSet : kDoubaoVoiceSet;

  AvatarPermissions? _permissions;
  bool _requestingPermission = false;
  bool _permissionPermanentlyDenied = false;

  bool _submitting = false;
  bool _generating = false;

  @override
  void initState() {
    super.initState();
    // 只查不弹：真正的申请放到点「开始」时，避免一进页面就怼一个系统弹窗
    WidgetsBinding.instance.addPostFrameCallback(
      (_) => _ensurePermissions(request: false),
    );
  }

  @override
  void dispose() {
    _appId.dispose();
    _userId.dispose();
    _secretKey.dispose();
    _userSig.dispose();
    _persona.dispose();
    _imageUrl.dispose();
    super.dispose();
  }

  // ---------------------------------------------------------------- 权限

  /// 申请（或查询）麦克风 / 相机权限。用 permission_handler，属于业务层职责。
  Future<void> _ensurePermissions({bool request = true}) async {
    if (_requestingPermission) return;
    setState(() => _requestingPermission = true);
    try {
      PermissionStatus camera = await Permission.camera.status;
      PermissionStatus microphone = await Permission.microphone.status;
      if (request) {
        final Map<Permission, PermissionStatus> results =
            await <Permission>[Permission.camera, Permission.microphone].request();
        camera = results[Permission.camera] ?? camera;
        microphone = results[Permission.microphone] ?? microphone;
      }
      if (!mounted) return;
      setState(() {
        _permissions = (camera: camera.isGranted, microphone: microphone.isGranted);
        _permissionPermanentlyDenied =
            camera.isPermanentlyDenied || microphone.isPermanentlyDenied;
      });
    } catch (_) {
      // 权限查询失败不阻断流程：未授权时开麦/开摄像头会由原生报错
    } finally {
      if (mounted) setState(() => _requestingPermission = false);
    }
  }

  bool get _permissionsGranted =>
      _permissions != null && _permissions!.camera && _permissions!.microphone;

  // ---------------------------------------------------------------- 凭证

  /// 用 SdkAppId + SDKSecretKey 在本地按 TLS 签名 v2 生成 UserSig。
  ///
  /// ⚠️ 只为跑通 demo；生产必须由服务端签发。
  Future<bool> _generateUserSig() async {
    if (_generating) return false;
    final String userId = _userId.text.trim();
    if (userId.isEmpty) {
      _snack('UserId 不能为空');
      return false;
    }
    final String secret = _secretKey.text.trim();
    if (secret.isEmpty) {
      _snack('请先填写 SDKSecretKey（本地生成 UserSig 用）');
      return false;
    }
    final int? appId = int.tryParse(_appId.text.trim());
    if (appId == null) {
      _snack('SdkAppId 必须是纯数字');
      return false;
    }
    setState(() => _generating = true);
    try {
      final String sig = LocalUserSig.generate(
        sdkAppId: appId,
        userId: userId,
        secretKey: secret,
      );
      if (!mounted) return false;
      setState(() => _userSig.text = sig);
      return true;
    } catch (error) {
      _snack('UserSig 生成失败：$error');
      return false;
    } finally {
      if (mounted) setState(() => _generating = false);
    }
  }

  // ---------------------------------------------------------------- 校验

  String? _validate() {
    if (_userId.text.trim().isEmpty) return '请填写 UserId';
    if (int.tryParse(_appId.text.trim()) == null) return 'SdkAppId 必须是纯数字';
    if (_imageUrl.text.trim().isEmpty) {
      return '请填写形象图 URL（原生要求 resourceId / imageUrl 二选一）';
    }
    if (!_imageUrl.text.trim().startsWith('http')) {
      return '形象图必须是公网 http(s) 地址';
    }
    if (_voiceIdValue.trim().isEmpty) {
      return '请选择音色（服务端要求 voiceId 或 voiceResourceId）';
    }
    return null;
  }

  // ---------------------------------------------------------------- 开始

  /// 校验 + 权限 + UserSig，产出一次会话的启动参数。
  Future<AvatarLaunchConfig?> _prepareConfig() async {
    final String? error = _validate();
    if (error != null) {
      _snack(error);
      return null;
    }

    setState(() => _submitting = true);
    try {
      // 进房前把权限要下来：原生房间层只 check 不 request
      await _ensurePermissions();
      if (!mounted) return null;
      if (!_permissionsGranted) {
        final bool go = await _askContinueWithoutPermission();
        if (!go || !mounted) return null;
      }

      // UserSig 为空就先本地生成一份（等价「点开始自动取凭证」）
      if (_userSig.text.trim().isEmpty) {
        final bool ok = await _generateUserSig();
        if (!ok || !mounted) return null;
      }

      return AvatarLaunchConfig(
        appId: _appId.text.trim(),
        userId: _userId.text.trim(),
        userSig: _userSig.text.trim(),
        persona: _persona.text.trim(),
        imageUrl: _imageUrl.text.trim(),
        voiceId: _voiceIdValue.trim(),
        ttsModel: _ttsModel,
        region: _region,
      );
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  /// 一站式接入：SDK 内部完成建任务 + 进房 + 订阅远端画面。
  Future<void> _start() async {
    if (_submitting) return;
    final AvatarLaunchConfig? config = await _prepareConfig();
    if (config == null || !mounted) return;
    await Navigator.of(context).push(
      MaterialPageRoute<void>(builder: (_) => LivePage(config: config)),
    );
  }

  /// 控制面接入：SDK 只负责建任务 + 下发 JoinInfo，进房与订阅都自己用 TRTC 做。
  Future<void> _startControlPlane() async {
    if (_submitting) return;
    final AvatarLaunchConfig? config = await _prepareConfig();
    if (config == null || !mounted) return;
    final Duration? duration = await Navigator.of(context).push<Duration>(
      MaterialPageRoute<Duration>(
        builder: (_) => ControlPlaneCallPage(config: config),
      ),
    );
    if (duration == null || !mounted) return;
    final String mm = duration.inMinutes.toString().padLeft(2, '0');
    final String ss = (duration.inSeconds % 60).toString().padLeft(2, '0');
    _snack('通话结束，时长 $mm:$ss');
  }

  Future<bool> _askContinueWithoutPermission() async {
    final bool? result = await showDialog<bool>(
      context: context,
      builder: (BuildContext context) => AlertDialog(
        title: const Text('权限未全部授予'),
        content: const Text(
          '没有相机 / 麦克风权限也能看到数字人画面，但开麦和开摄像头会失败。\n'
          '建议先在系统设置里开启。',
        ),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('继续'),
          ),
          FilledButton(
            onPressed: () async {
              Navigator.of(context).pop(false);
              await openAppSettings();
            },
            child: const Text('去设置'),
          ),
        ],
      ),
    );
    return result ?? false;
  }

  void _snack(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(message)));
  }

  // ---------------------------------------------------------------- UI

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Column(
        children: <Widget>[
          _buildHeader(context),
          Expanded(
            child: ListView(
              padding: const EdgeInsets.fromLTRB(16, 16, 16, 24),
              children: <Widget>[
                _buildPermissionRow(),
                const SizedBox(height: 16),
                _buildCredentialSection(),
                const SizedBox(height: 16),
                _buildAvatarSection(),
                const SizedBox(height: 16),
                _buildVoiceSection(),
                const SizedBox(height: 16),
                _buildRegionSection(),
              ],
            ),
          ),
          _buildStartBar(context),
        ],
      ),
    );
  }

  Widget _buildHeader(BuildContext context) {
    return Container(
      width: double.infinity,
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: <Color>[Color(0xFF5B4BD6), Color(0xFF3A2F9B)],
        ),
        borderRadius: BorderRadius.only(
          bottomLeft: Radius.circular(24),
          bottomRight: Radius.circular(24),
        ),
      ),
      child: SafeArea(
        bottom: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(20, 10, 20, 16),
          child: Row(
            children: <Widget>[
              Container(
                width: 40,
                height: 40,
                decoration: BoxDecoration(
                  color: Colors.white.withValues(alpha: 0.16),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: const Icon(Icons.auto_awesome, color: Colors.white, size: 22),
              ),
              const SizedBox(width: 12),
              const Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      'AI 数字人',
                      style: TextStyle(
                        color: Colors.white,
                        fontSize: 20,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    SizedBox(height: 2),
                    Text(
                      'TCloud Avatar · Flutter Demo',
                      style: TextStyle(color: Colors.white70, fontSize: 12),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildPermissionRow() {
    final AvatarPermissions? permissions = _permissions;
    final bool granted = _permissionsGranted;
    final Color accent = permissions == null
        ? Colors.grey.shade600
        : (granted ? const Color(0xFF15803D) : const Color(0xFFB45309));
    final String text = permissions == null
        ? '相机 / 麦克风权限：未检查'
        : '相机${permissions.camera ? "已授权" : "未授权"} · '
            '麦克风${permissions.microphone ? "已授权" : "未授权"}';

    return Container(
      padding: const EdgeInsets.fromLTRB(14, 10, 8, 10),
      decoration: BoxDecoration(
        color: permissions == null
            ? Colors.white
            : (granted ? const Color(0xFFF0FDF4) : const Color(0xFFFFFBEB)),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: accent.withValues(alpha: 0.18)),
      ),
      child: Row(
        children: <Widget>[
          Icon(
            granted ? Icons.verified_user_outlined : Icons.privacy_tip_outlined,
            size: 18,
            color: accent,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              text,
              style: TextStyle(fontSize: 12, color: accent, height: 1.4),
            ),
          ),
          TextButton(
            onPressed: _requestingPermission
                ? null
                : () async {
                    if (_permissionPermanentlyDenied) {
                      // 永久拒绝后系统不再弹窗，只能引导去设置页
                      await openAppSettings();
                      await _ensurePermissions(request: false);
                    } else {
                      await _ensurePermissions();
                    }
                  },
            style: TextButton.styleFrom(
              foregroundColor: accent,
              padding: const EdgeInsets.symmetric(horizontal: 10),
              minimumSize: const Size(0, 32),
              tapTargetSize: MaterialTapTargetSize.shrinkWrap,
            ),
            child: Text(
              _requestingPermission
                  ? '申请中…'
                  : (_permissionPermanentlyDenied
                      ? '去设置'
                      : (granted ? '重新检查' : '申请权限')),
              style: const TextStyle(fontSize: 12),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildCredentialSection() {
    return _Section(
      icon: Icons.vpn_key_outlined,
      title: '凭证',
      subtitle: '本地生成 UserSig，等价 Android demo 的 GenerateTestUserSig',
      children: <Widget>[
        TextField(
          controller: _userId,
          textInputAction: TextInputAction.next,
          decoration: const InputDecoration(
            labelText: 'UserId',
            helperText: '1~32 位字母 / 数字 / 下划线 / 连字符，凭证按它签发',
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _appId,
          keyboardType: TextInputType.number,
          textInputAction: TextInputAction.next,
          decoration: const InputDecoration(
            labelText: 'SdkAppId',
            helperText: 'TRTC 应用的 SdkAppId，纯数字',
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _secretKey,
          obscureText: true,
          textInputAction: TextInputAction.next,
          decoration: const InputDecoration(
            labelText: 'SDKSecretKey',
            helperText: '⚠️ 仅 demo 用：密钥打进客户端等于公开，生产必须服务端签发',
          ),
        ),
        const SizedBox(height: 12),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Icon(
              Icons.bolt_outlined,
              size: 14,
              color: Colors.black.withValues(alpha: 0.4),
            ),
            const SizedBox(width: 6),
            Expanded(
              child: Text(
                _userSig.text.isEmpty
                    ? 'UserSig 不用手点：点下方按钮开始时会用上面三个值本地生成'
                    : 'UserSig 已就绪（${_userSig.text.length} 字符），开始时会直接复用',
                style: TextStyle(
                  fontSize: 11,
                  height: 1.4,
                  color: _userSig.text.isEmpty
                      ? const Color(0xFF6B7280)
                      : const Color(0xFF15803D),
                ),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildAvatarSection() {
    return _Section(
      icon: Icons.face_retouching_natural,
      title: '人设与形象',
      subtitle: '形象图由后端下载后生成数字人，必须是公网可直连的图片',
      children: <Widget>[
        TextField(
          controller: _persona,
          maxLines: 3,
          minLines: 2,
          decoration: const InputDecoration(
            labelText: '人设 Persona',
            helperText: '≤5000 字，影响语气与回答风格',
          ),
        ),
        const SizedBox(height: 12),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            _ImagePreview(url: _imageUrl.text.trim()),
            const SizedBox(width: 12),
            Expanded(
              child: TextField(
                controller: _imageUrl,
                maxLines: 2,
                minLines: 1,
                onChanged: (_) => setState(() {}),
                decoration: const InputDecoration(
                  labelText: '形象图 URL',
                  helperText: 'jpg / png，单人正脸或半身，建议 ≥ 512×512',
                ),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildVoiceSection() {
    return _Section(
      icon: Icons.graphic_eq,
      title: '语音',
      subtitle: '模型创建后不可修改，音色必须与模型匹配',
      children: <Widget>[
        DropdownButtonFormField<TCloudAvatarTtsModel>(
          value: _ttsModel,
          isExpanded: true,
          decoration: const InputDecoration(labelText: '语音模型'),
          items: <DropdownMenuItem<TCloudAvatarTtsModel>>[
            DropdownMenuItem<TCloudAvatarTtsModel>(
              value: TCloudAvatarTtsModel.doubao,
              child: Text(kDoubaoVoiceSet.label),
            ),
            DropdownMenuItem<TCloudAvatarTtsModel>(
              value: TCloudAvatarTtsModel.qwenOmni,
              child: Text(kQwenOmniVoiceSet.label),
            ),
          ],
          onChanged: (TCloudAvatarTtsModel? value) {
            if (value == null || value == _ttsModel) return;
            setState(() {
              _ttsModel = value;
              // 换模型必须换音色，否则服务端会拒（两套音色不通用）
              _voiceIdValue = _voiceSet.defaultVoiceId;
            });
          },
        ),
        const SizedBox(height: 12),
        DropdownButtonFormField<String>(
          // key 带上模型：换模型时重建下拉，避免旧的选中值残留
          key: ValueKey<TCloudAvatarTtsModel>(_ttsModel),
          value: _voiceIdValue,
          isExpanded: true,
          menuMaxHeight: 360,
          decoration: InputDecoration(
            labelText: '音色（${_voiceSet.voices.length} 个）',
            helperText: '仅列出 ${_voiceSet.label} 可用的音色',
          ),
          items: <DropdownMenuItem<String>>[
            for (final AvatarVoice voice in _voiceSet.voices)
              DropdownMenuItem<String>(
                value: voice.id,
                child: Text(voice.label, overflow: TextOverflow.ellipsis),
              ),
          ],
          onChanged: (String? value) {
            if (value == null) return;
            setState(() => _voiceIdValue = value);
          },
        ),
      ],
    );
  }

  Widget _buildRegionSection() {
    return _Section(
      icon: Icons.public,
      title: '服务区域',
      subtitle: '建任务时生效，创建后不可更改',
      children: <Widget>[
        DropdownButtonFormField<TCloudAvatarRegion>(
          value: _region,
          isExpanded: true,
          decoration: const InputDecoration(labelText: '区域 Region'),
          items: const <DropdownMenuItem<TCloudAvatarRegion>>[
            DropdownMenuItem<TCloudAvatarRegion>(
              value: TCloudAvatarRegion.cn,
              child: Text('中国站（cn）'),
            ),
            DropdownMenuItem<TCloudAvatarRegion>(
              value: TCloudAvatarRegion.global,
              child: Text('海外站（global）'),
            ),
          ],
          onChanged: (TCloudAvatarRegion? value) {
            if (value == null || value == _region) return;
            setState(() => _region = value);
          },
        ),
        const SizedBox(height: 8),
        Text(
          _region == TCloudAvatarRegion.global
              ? '海外业务必须使用该区域；同一个任务创建后不能再切回 cn。'
              : '国内业务默认区域；面向海外用户时请切到 global，海外业务用 cn 会连不上。',
          style: TextStyle(
            fontSize: 12,
            height: 1.4,
            color: Colors.black.withValues(alpha: 0.5),
          ),
        ),
      ],
    );
  }

  Widget _buildStartBar(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        color: Colors.white,
        border: Border(top: BorderSide(color: Colors.black.withValues(alpha: 0.06))),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              SizedBox(
                height: 52,
                width: double.infinity,
                child: FilledButton(
                  onPressed: _submitting ? null : _start,
                  style: FilledButton.styleFrom(
                    shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14)),
                    textStyle: const TextStyle(
                        fontSize: 16, fontWeight: FontWeight.w600),
                  ),
                  child: _submitting
                      ? const Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: <Widget>[
                            SizedBox(
                              width: 18,
                              height: 18,
                              child: CircularProgressIndicator(
                                  strokeWidth: 2, color: Colors.white),
                            ),
                            SizedBox(width: 10),
                            Text('准备中…'),
                          ],
                        )
                      : const Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: <Widget>[
                            Icon(Icons.play_circle_outline, size: 20),
                            SizedBox(width: 8),
                            Text('开始数字人（一站式）'),
                          ],
                        ),
                ),
              ),
              const SizedBox(height: 8),
              SizedBox(
                height: 46,
                width: double.infinity,
                child: OutlinedButton.icon(
                  onPressed: _submitting ? null : _startControlPlane,
                  icon: const Icon(Icons.video_call_outlined, size: 19),
                  label: const Text('1V1 视频通话（控制面接入）'),
                  style: OutlinedButton.styleFrom(
                    shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14)),
                    textStyle: const TextStyle(
                        fontSize: 14, fontWeight: FontWeight.w500),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// 带标题的白色卡片容器。
class _Section extends StatelessWidget {
  const _Section({
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.children,
  });

  final IconData icon;
  final String title;
  final String subtitle;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(16),
        boxShadow: <BoxShadow>[
          BoxShadow(
            color: const Color(0xFF1A1A2E).withValues(alpha: 0.05),
            blurRadius: 12,
            offset: const Offset(0, 4),
          ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Icon(icon, size: 18, color: const Color(0xFF534AB7)),
              const SizedBox(width: 8),
              Text(
                title,
                style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w600),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            subtitle,
            style: const TextStyle(fontSize: 11, color: Color(0xFF8A8A9E), height: 1.4),
          ),
          const SizedBox(height: 14),
          ...children,
        ],
      ),
    );
  }
}

/// 形象图缩略预览：加载失败就退化成占位图标，不阻塞表单。
class _ImagePreview extends StatelessWidget {
  const _ImagePreview({required this.url});

  final String url;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 64,
      height: 64,
      decoration: BoxDecoration(
        color: const Color(0xFFF1F1F6),
        borderRadius: BorderRadius.circular(12),
      ),
      clipBehavior: Clip.antiAlias,
      child: url.isEmpty
          ? const Icon(Icons.image_outlined, color: Color(0xFF9CA3AF), size: 22)
          : Image.network(
              url,
              fit: BoxFit.cover,
              errorBuilder: (_, __, ___) =>
                  const Icon(Icons.broken_image_outlined, color: Color(0xFF9CA3AF), size: 22),
              loadingBuilder: (BuildContext context, Widget child, ImageChunkEvent? progress) {
                if (progress == null) return child;
                return const Center(
                  child: SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                );
              },
            ),
    );
  }
}
