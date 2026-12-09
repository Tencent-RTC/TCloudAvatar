#import "ViewController.h"
#import "GenerateTestUserSig.h"
#import "DemoConfig.h"
#import <TCloudAvatar/TCloudAvatar.h>

/**
 * 数字人 Avatar iOS Demo。
 *
 * 顺序：创建任务 → 等 `Active` → 用创建响应下发的进房信息加入房间、订阅远端画面、
 * 开本地麦克风 → 用指令驱动数字人 → `stop` 结束计费。
 *
 * ⚠️ 控制面凭证（SDKAppID + userId + userSig）和进房凭证（JoinInfo）是**两把钥匙**：
 *    前者由本机根据 SecretKey 签出来，只用于控制面请求；后者由服务端下发，只用于进房。
 *
 * ⚠️ **SecretKey 只在本机用于签名，不会上传。** 生产环境请放到业务服务器上算。
 */
@interface ViewController () <UITextFieldDelegate>

@property (nonatomic, strong) UIScrollView *scroll;
@property (nonatomic, strong) UIStackView *contentStack;
@property (nonatomic, strong) UIView *remoteView;
@property (nonatomic, strong) UIView *cameraPreview;
@property (nonatomic, strong) UILabel *videoPlaceholder;
@property (nonatomic, strong) UILabel *statePill;
@property (nonatomic, strong) UILabel *roomLabel;
@property (nonatomic, strong) UITextField *appIdField;
@property (nonatomic, strong) UITextField *secretField;
@property (nonatomic, strong) UITextField *personaField;
@property (nonatomic, strong) UITextField *imageField;
@property (nonatomic, strong) UITextField *voiceField;
@property (nonatomic, strong) UISegmentedControl *providerSegment;
@property (nonatomic, strong) UIStackView *configFieldsStack;
@property (nonatomic, strong) UIButton *configToggleBtn;
@property (nonatomic) BOOL configExpanded;
@property (nonatomic, strong) UITextField *commandField;
@property (nonatomic, strong) UIButton *startBtn;
@property (nonatomic, strong) UIButton *stopBtn;
@property (nonatomic, strong) UIButton *speakBtn;
@property (nonatomic, strong) UIButton *chatBtn;
@property (nonatomic, strong) UIButton *actionBtn;
@property (nonatomic, strong) UIButton *interruptBtn;
@property (nonatomic, strong) UIButton *micBtn;
@property (nonatomic, strong) UIButton *cameraBtn;

@property (nonatomic, strong) TCloudAvatarClient *client;
/** The remote user currently subscribed (the avatar's user id is not guaranteed upstream). */
@property (nonatomic, copy) NSString *remoteUserId;

@end

/* ============================ Localization ============================ */

static NSString *L(NSString *key) {
    static NSDictionary<NSString *, NSString *> *enTable;
    static BOOL prefersChinese;
    static dispatch_once_t onceToken;
    dispatch_once(&onceToken, ^{
        prefersChinese = [[[NSLocale preferredLanguages].firstObject lowercaseString] hasPrefix:@"zh"];
        enTable = @{
            @"数字人 Demo": @"Avatar Demo",
            @"SecretKey（仅本地签名用）": @"SecretKey (local signing only)",
            @"人设（性格与说话方式）": @"Persona (character and speaking style)",
            @"形象图公网 URL": @"Avatar image public URL",
            @"音色 ID（留空 = 推荐音色）": @"Voice ID (blank = recommended voice)",
            @"要播报 / 对话 / 动作的文本": @"Text to speak / chat about / act out",
            @"开始": @"Start",
            @"结束": @"End",
            @"播报": @"Speak",
            @"对话": @"Chat",
            @"动作": @"Action",
            @"打断": @"Interrupt",
            @"打开摄像头": @"Turn camera on",
            @"关闭摄像头": @"Turn camera off",
            @"静音": @"Mute",
            @"取消静音": @"Unmute",
            @"摄像头已开启": @"Camera on",
            @"摄像头已关闭": @"Camera off",
            @"展开": @"Expand",
            @"收起": @"Collapse",
            @"实时数字人 · 控制面与 RTC 演示": @"Real-time avatar · control plane and RTC demo",
            @"连接配置": @"Connection",
            @"对话控制": @"Conversation",
            @"语音模型": @"Voice model",
            @"播报仅 doubao · 对话仅 qwen_omni":
                @"Speak only with doubao · Chat only with qwen_omni",
            @"等待数字人画面…": @"Waiting for the avatar…",
            @"正在连接数字人…": @"Connecting to the avatar…",
            @"大家好，欢迎来到直播间": @"Hello everyone, welcome to the live room",

            @"先填 SDKAppID、SecretKey、人设与形象图 URL":
                @"Enter SDKAppID, SecretKey, persona and image URL first",
            @"先输入一段文本": @"Enter some text first",
            @"需要麦克风权限才能和数字人对话": @"Microphone permission is required to talk to the avatar",
            @"创建失败：参数非法": @"Creation failed: invalid parameters",
            @"提示：播报需要 doubao；对话需要 qwen_omni。":
                @"Note: Speak requires doubao; Chat requires qwen_omni.",
            @"状态：%@%@": @"State: %@%@",
            @"任务已开播；进房 room=%@ user=%@": @"Task is live; joining room=%@ user=%@",
            @"创建响应里没有可用的进房信息": @"Create returned no usable join information",
            @"进房成功": @"Joined room",
            @"进房失败 result=%ld": @"Failed to join room result=%ld",
            @"远端视频可用：%@": @"Remote video available: %@",
            @"远端视频已消失：%@": @"Remote video gone: %@",
            @"TRTC 错误 %ld %@": @"TRTC error %ld %@",
            @"已发出结束请求": @"Stop requested",
            @"已结束（原因=%@）": @"Ended (reason=%@)",
            @"%@ → %@": @"%@ → %@",
            @"onError: %@（code=%ld retryable=%d）": @"onError: %@ (code=%ld retryable=%d)",
        };
    });
    if (prefersChinese) return key;
    return enTable[key] ?: key;
}

@implementation ViewController

- (void)viewDidLoad {
    [super viewDidLoad];
    self.title = L(@"数字人 Demo");
    [self buildUI];
    UITapGestureRecognizer *dismissTap =
        [[UITapGestureRecognizer alloc] initWithTarget:self action:@selector(dismissKeyboard)];
    dismissTap.cancelsTouchesInView = NO;
    [self.view addGestureRecognizer:dismissTap];
    [[NSNotificationCenter defaultCenter] addObserver:self
                                             selector:@selector(keyboardWillChangeFrame:)
                                                 name:UIKeyboardWillChangeFrameNotification
                                               object:nil];
    [[NSNotificationCenter defaultCenter] addObserver:self
                                             selector:@selector(keyboardWillChangeFrame:)
                                                 name:UIKeyboardDidShowNotification
                                               object:nil];
    [[NSNotificationCenter defaultCenter] addObserver:self
                                             selector:@selector(keyboardWillHide:)
                                                 name:UIKeyboardWillHideNotification
                                               object:nil];

}

- (void)dealloc {
    [[NSNotificationCenter defaultCenter] removeObserver:self];
    [self.client stop];
}

/* ============================ UI ============================ */

static UIColor *TCAColor(uint32_t hex) {
    return [UIColor colorWithRed:((hex >> 16) & 0xFF) / 255.0
                           green:((hex >> 8) & 0xFF) / 255.0
                            blue:(hex & 0xFF) / 255.0
                           alpha:1.0];
}

- (void)buildUI {
    self.view.backgroundColor = TCAColor(0x0E1014);

    self.scroll = [[UIScrollView alloc] init];
    self.scroll.translatesAutoresizingMaskIntoConstraints = NO;
    self.scroll.keyboardDismissMode = UIScrollViewKeyboardDismissModeOnDrag;
    self.scroll.alwaysBounceVertical = YES;
    self.scroll.showsVerticalScrollIndicator = NO;
    [self.view addSubview:self.scroll];

    [NSLayoutConstraint activateConstraints:@[
        [self.scroll.topAnchor constraintEqualToAnchor:self.view.safeAreaLayoutGuide.topAnchor],
        [self.scroll.leadingAnchor constraintEqualToAnchor:self.view.leadingAnchor],
        [self.scroll.trailingAnchor constraintEqualToAnchor:self.view.trailingAnchor],
        [self.scroll.bottomAnchor constraintEqualToAnchor:self.view.bottomAnchor],
    ]];

    self.contentStack = [[UIStackView alloc] init];
    self.contentStack.axis = UILayoutConstraintAxisVertical;
    self.contentStack.spacing = 16;
    self.contentStack.translatesAutoresizingMaskIntoConstraints = NO;
    [self.scroll addSubview:self.contentStack];

    [NSLayoutConstraint activateConstraints:@[
        [self.contentStack.topAnchor constraintEqualToAnchor:self.scroll.contentLayoutGuide.topAnchor
                                                    constant:12],
        [self.contentStack.leadingAnchor constraintEqualToAnchor:self.scroll.frameLayoutGuide.leadingAnchor
                                                        constant:20],
        [self.contentStack.trailingAnchor constraintEqualToAnchor:self.scroll.frameLayoutGuide.trailingAnchor
                                                         constant:-20],
        [self.contentStack.bottomAnchor constraintEqualToAnchor:self.scroll.contentLayoutGuide.bottomAnchor
                                                       constant:-28],
    ]];

    UILabel *title = [self label:L(@"数字人 Demo")
                            font:[UIFont systemFontOfSize:26 weight:UIFontWeightBold]
                           color:TCAColor(0xF5F7FA)];
    UILabel *subtitle = [self label:L(@"实时数字人 · 控制面与 RTC 演示")
                               font:[UIFont systemFontOfSize:13]
                              color:TCAColor(0x8A93A3)];
    [self.contentStack addArrangedSubview:[self verticalStack:@[title, subtitle] spacing:4]];

    [self.contentStack addArrangedSubview:[self buildVideoCard]];
    [self.contentStack addArrangedSubview:[self buildConfigCard]];
    [self.contentStack addArrangedSubview:[self buildActionCard]];

    [self setCommandButtonsEnabled:NO];
    [self setButton:self.stopBtn enabled:NO];
    [self updateOverlay:@"idle"];
}

- (UILabel *)label:(NSString *)text font:(UIFont *)font color:(UIColor *)color {
    UILabel *l = [[UILabel alloc] init];
    l.text = text;
    l.font = font;
    l.textColor = color;
    l.numberOfLines = 0;
    return l;
}

- (UIStackView *)verticalStack:(NSArray<UIView *> *)views spacing:(CGFloat)spacing {
    UIStackView *s = [[UIStackView alloc] initWithArrangedSubviews:views];
    s.axis = UILayoutConstraintAxisVertical;
    s.spacing = spacing;
    return s;
}

- (UIView *)cardView {
    UIView *v = [[UIView alloc] init];
    v.backgroundColor = TCAColor(0x171A21);
    v.layer.cornerRadius = 16;
    v.layoutMargins = UIEdgeInsetsMake(16, 16, 16, 16);
    return v;
}

- (UILabel *)sectionLabel:(NSString *)text {
    return [self label:text
                 font:[UIFont systemFontOfSize:12 weight:UIFontWeightSemibold]
                color:TCAColor(0x8A93A3)];
}

- (UITextField *)textField:(NSString *)placeholder {
    UITextField *f = [[UITextField alloc] init];
    f.translatesAutoresizingMaskIntoConstraints = NO;
    f.backgroundColor = TCAColor(0x22262F);
    f.layer.cornerRadius = 10;
    f.textColor = TCAColor(0xF5F7FA);
    f.font = [UIFont systemFontOfSize:15];
    f.tintColor = TCAColor(0x3DDC97);
    f.delegate = self;
    f.returnKeyType = UIReturnKeyDone;
    f.autocorrectionType = UITextAutocorrectionTypeNo;
    f.autocapitalizationType = UITextAutocapitalizationTypeNone;
    f.clearButtonMode = UITextFieldViewModeWhileEditing;
    f.attributedPlaceholder = [[NSAttributedString alloc]
        initWithString:placeholder
            attributes:@{NSForegroundColorAttributeName: TCAColor(0x6E7787)}];
    UIView *pad = [[UIView alloc] initWithFrame:CGRectMake(0, 0, 14, 1)];
    f.leftView = pad;
    f.leftViewMode = UITextFieldViewModeAlways;
    [f.heightAnchor constraintEqualToConstant:46].active = YES;
    return f;
}

- (UIButton *)primaryButton:(NSString *)title {
    UIButton *b = [UIButton buttonWithType:UIButtonTypeSystem];
    [b setTitle:title forState:UIControlStateNormal];
    [b setTitleColor:TCAColor(0x0B0F0C) forState:UIControlStateNormal];
    b.titleLabel.font = [UIFont systemFontOfSize:16 weight:UIFontWeightSemibold];
    b.backgroundColor = TCAColor(0x3DDC97);
    b.layer.cornerRadius = 12;
    [b.heightAnchor constraintEqualToConstant:48].active = YES;
    return b;
}

- (UIButton *)dangerButton:(NSString *)title {
    UIButton *b = [UIButton buttonWithType:UIButtonTypeSystem];
    [b setTitle:title forState:UIControlStateNormal];
    [b setTitleColor:TCAColor(0xFF7A85) forState:UIControlStateNormal];
    b.titleLabel.font = [UIFont systemFontOfSize:16 weight:UIFontWeightSemibold];
    b.backgroundColor = TCAColor(0x241A1D);
    b.layer.cornerRadius = 12;
    b.layer.borderWidth = 1;
    b.layer.borderColor = TCAColor(0x4A2A31).CGColor;
    [b.heightAnchor constraintEqualToConstant:48].active = YES;
    return b;
}

- (UIButton *)compactButton:(NSString *)title {
    UIButton *b = [UIButton buttonWithType:UIButtonTypeSystem];
    [b setTitle:title forState:UIControlStateNormal];
    [b setTitleColor:TCAColor(0xD7DEE8) forState:UIControlStateNormal];
    b.titleLabel.font = [UIFont systemFontOfSize:15 weight:UIFontWeightMedium];
    b.backgroundColor = TCAColor(0x22262F);
    b.layer.cornerRadius = 10;
    [b.heightAnchor constraintEqualToConstant:42].active = YES;
    return b;
}

- (void)setButton:(UIButton *)button enabled:(BOOL)enabled {
    button.enabled = enabled;
    button.alpha = enabled ? 1.0 : 0.42;
}

- (UIStackView *)headerRow:(NSArray<UIView *> *)views {
    UIStackView *row = [[UIStackView alloc] initWithArrangedSubviews:views];
    row.axis = UILayoutConstraintAxisHorizontal;
    row.alignment = UIStackViewAlignmentCenter;
    row.spacing = 8;
    if (views.count > 0) {
        UIView *last = views.lastObject;
        [last setContentHuggingPriority:UILayoutPriorityRequired
                                forAxis:UILayoutConstraintAxisHorizontal];
    }
    return row;
}

- (void)toggleConfig {
    self.configExpanded = !self.configExpanded;
    self.configFieldsStack.hidden = !self.configExpanded;
    [self.configToggleBtn setTitle:(self.configExpanded ? L(@"收起") : L(@"展开"))
                          forState:UIControlStateNormal];
}

- (UIView *)buildVideoCard {
    UIView *card = [[UIView alloc] init];
    card.backgroundColor = TCAColor(0x0A0C10);
    card.layer.cornerRadius = 18;
    card.clipsToBounds = YES;
    [card.heightAnchor constraintEqualToConstant:240].active = YES;

    self.remoteView = [[UIView alloc] init];
    self.remoteView.translatesAutoresizingMaskIntoConstraints = NO;
    self.remoteView.backgroundColor = TCAColor(0x11151B);
    [card addSubview:self.remoteView];
    [NSLayoutConstraint activateConstraints:@[
        [self.remoteView.topAnchor constraintEqualToAnchor:card.topAnchor],
        [self.remoteView.leadingAnchor constraintEqualToAnchor:card.leadingAnchor],
        [self.remoteView.trailingAnchor constraintEqualToAnchor:card.trailingAnchor],
        [self.remoteView.bottomAnchor constraintEqualToAnchor:card.bottomAnchor],
    ]];

    // 本地摄像头预览（SDK 会把预览挂到这个容器里）
    self.cameraPreview = [[UIView alloc] init];
    self.cameraPreview.translatesAutoresizingMaskIntoConstraints = NO;
    self.cameraPreview.backgroundColor = TCAColor(0x11151B);
    self.cameraPreview.layer.cornerRadius = 10;
    self.cameraPreview.clipsToBounds = YES;
    self.cameraPreview.hidden = YES;
    [card addSubview:self.cameraPreview];
    [NSLayoutConstraint activateConstraints:@[
        [self.cameraPreview.topAnchor constraintEqualToAnchor:card.topAnchor constant:12],
        [self.cameraPreview.trailingAnchor constraintEqualToAnchor:card.trailingAnchor constant:-12],
        [self.cameraPreview.widthAnchor constraintEqualToConstant:96],
        [self.cameraPreview.heightAnchor constraintEqualToConstant:128],
    ]];

    self.videoPlaceholder = [self label:L(@"等待数字人画面…")
                                   font:[UIFont systemFontOfSize:14]
                                  color:TCAColor(0x6E7787)];
    self.videoPlaceholder.textAlignment = NSTextAlignmentCenter;
    self.videoPlaceholder.translatesAutoresizingMaskIntoConstraints = NO;
    [card addSubview:self.videoPlaceholder];
    [NSLayoutConstraint activateConstraints:@[
        [self.videoPlaceholder.centerXAnchor constraintEqualToAnchor:card.centerXAnchor],
        [self.videoPlaceholder.centerYAnchor constraintEqualToAnchor:card.centerYAnchor],
    ]];

    self.statePill = [self label:@" idle "
                            font:[UIFont systemFontOfSize:11 weight:UIFontWeightSemibold]
                           color:TCAColor(0x3DDC97)];
    self.statePill.textAlignment = NSTextAlignmentCenter;
    self.statePill.backgroundColor = [UIColor colorWithWhite:0 alpha:0.55];
    self.statePill.layer.cornerRadius = 13;
    self.statePill.clipsToBounds = YES;
    self.statePill.translatesAutoresizingMaskIntoConstraints = NO;
    [card addSubview:self.statePill];
    [NSLayoutConstraint activateConstraints:@[
        [self.statePill.leadingAnchor constraintEqualToAnchor:card.leadingAnchor constant:12],
        [self.statePill.topAnchor constraintEqualToAnchor:card.topAnchor constant:12],
        [self.statePill.heightAnchor constraintEqualToConstant:26],
        [self.statePill.widthAnchor constraintGreaterThanOrEqualToConstant:64],
    ]];

    self.roomLabel = [self label:@"room: -"
                            font:[UIFont systemFontOfSize:11]
                           color:TCAColor(0x8A93A3)];
    self.roomLabel.translatesAutoresizingMaskIntoConstraints = NO;
    [card addSubview:self.roomLabel];
    [NSLayoutConstraint activateConstraints:@[
        [self.roomLabel.leadingAnchor constraintEqualToAnchor:card.leadingAnchor constant:12],
        [self.roomLabel.bottomAnchor constraintEqualToAnchor:card.bottomAnchor constant:-12],
        [self.roomLabel.trailingAnchor constraintLessThanOrEqualToAnchor:card.trailingAnchor constant:-12],
    ]];

    return card;
}

- (UIView *)buildConfigCard {
    UIView *card = [self cardView];
    UIStackView *stack = [[UIStackView alloc] init];
    stack.axis = UILayoutConstraintAxisVertical;
    stack.spacing = 10;
    stack.translatesAutoresizingMaskIntoConstraints = NO;
    [card addSubview:stack];
    [NSLayoutConstraint activateConstraints:@[
        [stack.topAnchor constraintEqualToAnchor:card.layoutMarginsGuide.topAnchor],
        [stack.leadingAnchor constraintEqualToAnchor:card.layoutMarginsGuide.leadingAnchor],
        [stack.trailingAnchor constraintEqualToAnchor:card.layoutMarginsGuide.trailingAnchor],
        [stack.bottomAnchor constraintEqualToAnchor:card.layoutMarginsGuide.bottomAnchor],
    ]];

    UILabel *section = [self sectionLabel:@"连接配置"];
    self.configToggleBtn = [UIButton buttonWithType:UIButtonTypeSystem];
    self.configToggleBtn.titleLabel.font = [UIFont systemFontOfSize:12 weight:UIFontWeightMedium];
    [self.configToggleBtn setTitleColor:TCAColor(0x3DDC97) forState:UIControlStateNormal];
    [self.configToggleBtn addTarget:self action:@selector(toggleConfig)
                  forControlEvents:UIControlEventTouchUpInside];
    [stack addArrangedSubview:[self headerRow:@[section, self.configToggleBtn]]];

    self.configFieldsStack = [[UIStackView alloc] init];
    self.configFieldsStack.axis = UILayoutConstraintAxisVertical;
    self.configFieldsStack.spacing = 10;
    [stack addArrangedSubview:self.configFieldsStack];
    UIStackView *fields = self.configFieldsStack;

    self.appIdField = [self textField:@"SDKAppID"];
    self.appIdField.keyboardType = UIKeyboardTypeNumberPad;
    [fields addArrangedSubview:self.appIdField];

    self.secretField = [self textField:L(@"SecretKey（仅本地签名用）")];
    self.secretField.secureTextEntry = YES;
    [fields addArrangedSubview:self.secretField];

    self.personaField = [self textField:L(@"人设（性格与说话方式）")];
    self.personaField.text = DEMO_PERSONA.length > 0 ? DEMO_PERSONA
        : @"你是甜甜 Tina，声音温暖亲切，回答问题简洁有条理。";
    [fields addArrangedSubview:self.personaField];

    self.imageField = [self textField:L(@"形象图公网 URL")];
    [fields addArrangedSubview:self.imageField];

    self.voiceField = [self textField:L(@"音色 ID（留空 = 推荐音色）")];
    [fields addArrangedSubview:self.voiceField];

    UILabel *providerCaption = [self label:L(@"语音模型")
                                      font:[UIFont systemFontOfSize:12]
                                     color:TCAColor(0x8A93A3)];
    [fields addArrangedSubview:providerCaption];

    self.providerSegment = [[UISegmentedControl alloc] initWithItems:@[@"doubao", @"qwen_omni"]];
    self.providerSegment.selectedSegmentIndex = [DEMO_TTS_PROVIDER isEqualToString:@"qwen_omni"] ? 1 : 0;
    self.providerSegment.backgroundColor = TCAColor(0x22262F);
    if (@available(iOS 13.0, *)) {
        self.providerSegment.selectedSegmentTintColor = TCAColor(0x3DDC97);
    } else {
        self.providerSegment.tintColor = TCAColor(0x3DDC97);
    }
    [self.providerSegment setTitleTextAttributes:@{
        NSForegroundColorAttributeName: TCAColor(0xD7DEE8),
        NSFontAttributeName: [UIFont systemFontOfSize:13 weight:UIFontWeightMedium],
    } forState:UIControlStateNormal];
    [self.providerSegment setTitleTextAttributes:@{
        NSForegroundColorAttributeName: TCAColor(0x0B0F0C),
        NSFontAttributeName: [UIFont systemFontOfSize:13 weight:UIFontWeightSemibold],
    } forState:UIControlStateSelected];
    [self.providerSegment.heightAnchor constraintEqualToConstant:36].active = YES;
    [fields addArrangedSubview:self.providerSegment];

    // 测试配置预填：值来自不入库的 DemoConfig.local.h，编译期注入
    if (DEMO_APP_ID.length > 0) self.appIdField.text = DEMO_APP_ID;
    if (DEMO_SECRET_KEY.length > 0) self.secretField.text = DEMO_SECRET_KEY;
    if (DEMO_IMAGE_URI.length > 0) self.imageField.text = DEMO_IMAGE_URI;
    if (DEMO_VOICE_ID.length > 0) self.voiceField.text = DEMO_VOICE_ID;

    // 配置已经编进包时默认折叠，避免首屏被表单占满；需要改值时点“展开”
    self.configExpanded = DEMO_APP_ID.length == 0;
    self.configFieldsStack.hidden = !self.configExpanded;
    [self.configToggleBtn setTitle:(self.configExpanded ? L(@"收起") : L(@"展开"))
                          forState:UIControlStateNormal];

    return card;
}

- (UIView *)buildActionCard {
    UIView *card = [self cardView];
    UIStackView *stack = [[UIStackView alloc] init];
    stack.axis = UILayoutConstraintAxisVertical;
    stack.spacing = 12;
    stack.translatesAutoresizingMaskIntoConstraints = NO;
    [card addSubview:stack];
    [NSLayoutConstraint activateConstraints:@[
        [stack.topAnchor constraintEqualToAnchor:card.layoutMarginsGuide.topAnchor],
        [stack.leadingAnchor constraintEqualToAnchor:card.layoutMarginsGuide.leadingAnchor],
        [stack.trailingAnchor constraintEqualToAnchor:card.layoutMarginsGuide.trailingAnchor],
        [stack.bottomAnchor constraintEqualToAnchor:card.layoutMarginsGuide.bottomAnchor],
    ]];

    [stack addArrangedSubview:[self sectionLabel:L(@"对话控制")]];

    self.startBtn = [self primaryButton:L(@"开始")];
    self.stopBtn = [self dangerButton:L(@"结束")];
    UIStackView *primaryRow = [[UIStackView alloc] initWithArrangedSubviews:@[self.startBtn, self.stopBtn]];
    primaryRow.axis = UILayoutConstraintAxisHorizontal;
    primaryRow.spacing = 12;
    primaryRow.distribution = UIStackViewDistributionFillEqually;
    [stack addArrangedSubview:primaryRow];

    self.micBtn = [self compactButton:L(@"静音")];
    self.cameraBtn = [self compactButton:L(@"打开摄像头")];
    UIStackView *roomRow = [[UIStackView alloc] initWithArrangedSubviews:
        @[self.micBtn, self.cameraBtn]];
    roomRow.axis = UILayoutConstraintAxisHorizontal;
    roomRow.spacing = 8;
    roomRow.distribution = UIStackViewDistributionFillEqually;
    [stack addArrangedSubview:roomRow];
    [self.micBtn addTarget:self action:@selector(doToggleMic) forControlEvents:UIControlEventTouchUpInside];
    [self.cameraBtn addTarget:self action:@selector(doToggleCamera) forControlEvents:UIControlEventTouchUpInside];

    UILabel *hint = [self label:L(@"播报仅 doubao · 对话仅 qwen_omni")
                           font:[UIFont systemFontOfSize:11]
                          color:TCAColor(0x6E7787)];
    [stack addArrangedSubview:hint];

    self.commandField = [self textField:L(@"要播报 / 对话 / 动作的文本")];
    self.commandField.text = L(@"大家好，欢迎来到直播间");
    [stack addArrangedSubview:self.commandField];

    self.speakBtn = [self compactButton:L(@"播报")];
    self.chatBtn = [self compactButton:L(@"对话")];
    self.actionBtn = [self compactButton:L(@"动作")];
    self.interruptBtn = [self compactButton:L(@"打断")];
    UIStackView *commandRow = [[UIStackView alloc] initWithArrangedSubviews:
        @[self.speakBtn, self.chatBtn, self.actionBtn, self.interruptBtn]];
    commandRow.axis = UILayoutConstraintAxisHorizontal;
    commandRow.spacing = 8;
    commandRow.distribution = UIStackViewDistributionFillEqually;
    [stack addArrangedSubview:commandRow];

    [self.startBtn addTarget:self action:@selector(start) forControlEvents:UIControlEventTouchUpInside];
    [self.stopBtn addTarget:self action:@selector(stopDemo) forControlEvents:UIControlEventTouchUpInside];
    [self.speakBtn addTarget:self action:@selector(doSpeak) forControlEvents:UIControlEventTouchUpInside];
    [self.chatBtn addTarget:self action:@selector(doChat) forControlEvents:UIControlEventTouchUpInside];
    [self.actionBtn addTarget:self action:@selector(doAction) forControlEvents:UIControlEventTouchUpInside];
    [self.interruptBtn addTarget:self action:@selector(doInterrupt) forControlEvents:UIControlEventTouchUpInside];

    return card;
}

- (void)setCommandButtonsEnabled:(BOOL)enabled {
    [self setButton:self.speakBtn enabled:enabled];
    [self setButton:self.chatBtn enabled:enabled];
    [self setButton:self.actionBtn enabled:enabled];
    [self setButton:self.interruptBtn enabled:enabled];
    [self setButton:self.micBtn enabled:enabled];
    [self setButton:self.cameraBtn enabled:enabled];
}

/* ============================ Start ============================ */

- (void)start {
    NSString *appIdText = [self.appIdField.text stringByTrimmingCharactersInSet:
                           [NSCharacterSet whitespaceAndNewlineCharacterSet]];
    NSString *secret = [self.secretField.text stringByTrimmingCharactersInSet:
                        [NSCharacterSet whitespaceAndNewlineCharacterSet]];
    NSString *persona = [self.personaField.text stringByTrimmingCharactersInSet:
                         [NSCharacterSet whitespaceAndNewlineCharacterSet]];
    NSString *imageUri = [self.imageField.text stringByTrimmingCharactersInSet:
                          [NSCharacterSet whitespaceAndNewlineCharacterSet]];
    NSString *avatarId = DEMO_AVATAR_ID;
    // Image URL typed on screen wins; otherwise fall back to the configured avatar id.
    BOOL hasImage = imageUri.length > 0;
    BOOL hasAvatarId = avatarId.length > 0;
    if (appIdText.length == 0 || secret.length == 0 || persona.length == 0
        || (!hasImage && !hasAvatarId)) {
        [self showToast:L(@"先填 SDKAppID、SecretKey、人设与形象图 URL")];
        return;
    }

    int sdkAppId = appIdText.intValue;
    // Control-plane identity: signed locally, used for control-plane requests only.
    NSString *controlUserId = [NSString stringWithFormat:@"user_%ld",
                               (long)([[NSDate date] timeIntervalSince1970] * 1000) % 1000000];
    NSString *userSig = [GenerateTestUserSig genTestUserSigWithSdkAppId:sdkAppId
                                                                userId:controlUserId
                                                             secretKey:secret];

    TCloudAvatarRtcInfo *rtc = [[TCloudAvatarRtcInfo alloc] initWithAppId:appIdText
                                                                   userId:controlUserId
                                                                  userSig:userSig];
    TCloudAvatarTtsModel model = self.providerSegment.selectedSegmentIndex == 0
        ? TCloudAvatarTtsModelDoubao : TCloudAvatarTtsModelQwenOmni;
    TCloudAvatarOptions *options = [[TCloudAvatarOptions alloc] initWithRtcInfo:rtc
                                                                        persona:persona
                                                                       ttsModel:model];
    if (hasImage) {
        options.imageUrl = imageUri;
    } else {
        options.resourceId = avatarId;
    }
    options.welcomeMessage = @"热情打招呼";
    NSString *voiceId = [self.voiceField.text stringByTrimmingCharactersInSet:
                         [NSCharacterSet whitespaceAndNewlineCharacterSet]];
    // 服务端要求 TTSConfig 至少提供 VoiceId 或 ResourceId，留空时补该模型的推荐音色
    if (voiceId.length == 0) {
        voiceId = model == TCloudAvatarTtsModelQwenOmni ? @"Tina" : @"zh_female_vv_uranus_bigtts";
    }
    options.voiceId = voiceId;
    // 设置容器后由 SDK 自动进房、订阅并渲染
    options.videoContainer = self.remoteView;
    options.cameraContainer = self.cameraPreview;

    self.client = [TCloudAvatar createAvatarClient:options];
    if (!self.client) {
        [self showToast:L(@"创建失败：参数非法")];
        return;
    }

    __weak typeof(self) weakSelf = self;
    self.client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
        __strong typeof(weakSelf) self = weakSelf;
        if (!self) return;
        dispatch_async(dispatch_get_main_queue(), ^{
            NSString *suffix = endReason.length > 0
                ? [NSString stringWithFormat:@" (%@)", endReason] : @"";
            [self log:[NSString stringWithFormat:L(@"状态：%@%@"),
                       TCloudAvatarTaskStateName(state), suffix]];
            [self updateOverlay:TCloudAvatarTaskStateName(state)];
            if (state == TCloudAvatarTaskStateActive) {
                [self setCommandButtonsEnabled:YES];
                [self setButton:self.stopBtn enabled:YES];
                self.videoPlaceholder.hidden = YES;
            } else if (state == TCloudAvatarTaskStateEnded
                       || state == TCloudAvatarTaskStateFailed) {
                [self setCommandButtonsEnabled:NO];
                [self setButton:self.stopBtn enabled:NO];
                [self setButton:self.startBtn enabled:YES];
                self.cameraPreview.hidden = YES;
                [self.cameraBtn setTitle:L(@"打开摄像头") forState:UIControlStateNormal];
                self.videoPlaceholder.hidden = NO;
                self.videoPlaceholder.text = L(@"等待数字人画面…");
                if (state == TCloudAvatarTaskStateEnded) {
                    [self log:[NSString stringWithFormat:L(@"已结束（原因=%@）"),
                               endReason ?: @""]];
                }
            }
        });
    };
    self.client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) {
        __strong typeof(weakSelf) self = weakSelf;
        if (!self) return;
        [self log:[NSString stringWithFormat:L(@"onError: %@（code=%ld retryable=%d）"),
                   message, (long)error.code, (int)error.isRetryable]];
        [self showToast:message];
    };
    self.client.logger = ^(NSString *message) {
        __strong typeof(weakSelf) self = weakSelf;
        if (!self) return;
        [self log:[NSString stringWithFormat:@"[sdk] %@", message]];
    };

    [self setButton:self.startBtn enabled:NO];
    [self setButton:self.stopBtn enabled:YES];
    [self setCommandButtonsEnabled:NO];
    [self.client start];
}

/* ============================ Room controls ============================ */

- (void)doToggleMic {
    if (!self.client) return;
    BOOL muted = !self.client.isMicrophoneMuted;
    __weak typeof(self) weakSelf = self;
    [self.client setMicrophoneMuted:muted completion:^(TCloudAvatarError *error) {
        __strong typeof(weakSelf) self = weakSelf;
        if (!self) return;
        dispatch_async(dispatch_get_main_queue(), ^{
            if (error) {
                [self showToast:error.message];
            } else {
                [self.micBtn setTitle:(muted ? L(@"取消静音") : L(@"静音"))
                             forState:UIControlStateNormal];
            }
        });
    }];
}

- (void)doToggleCamera {
    if (!self.client) return;
    BOOL enabled = !self.client.isCameraEnabled;
    __weak typeof(self) weakSelf = self;
    [self.client setCameraEnabled:enabled completion:^(TCloudAvatarError *error) {
        __strong typeof(weakSelf) self = weakSelf;
        if (!self) return;
        dispatch_async(dispatch_get_main_queue(), ^{
            if (error) {
                [self showToast:error.message];
            } else {
                self.cameraPreview.hidden = !enabled;
                [self.cameraBtn setTitle:(enabled ? L(@"关闭摄像头") : L(@"打开摄像头"))
                                forState:UIControlStateNormal];
                [self showToast:(enabled ? @"摄像头已开启" : @"摄像头已关闭")];
            }
        });
    }];
}

/* ============================ Commands ============================ */

- (NSString *)commandText {
    NSString *text = [self.commandField.text stringByTrimmingCharactersInSet:
                      [NSCharacterSet whitespaceAndNewlineCharacterSet]];
    if (text.length == 0) {
        [self showToast:L(@"先输入一段文本")];
        return nil;
    }
    return text;
}

- (void)doSpeak {
    NSString *text = [self commandText];
    if (!text || !self.client) return;
    TCloudAvatarUpdateResult r = [self.client speak:text];
    [self log:[NSString stringWithFormat:L(@"%@ → %@"), @"speak",
               TCloudAvatarUpdateResultName(r)]];
    if (r == TCloudAvatarUpdateResultRejected) [self showToast:L(@"提示：播报需要 doubao；对话需要 qwen_omni。")];
}

- (void)doChat {
    NSString *text = [self commandText];
    if (!text || !self.client) return;
    TCloudAvatarUpdateResult r = [self.client sendText:text action:nil];
    [self log:[NSString stringWithFormat:L(@"%@ → %@"), @"sendText",
               TCloudAvatarUpdateResultName(r)]];
    if (r == TCloudAvatarUpdateResultRejected) [self showToast:L(@"提示：播报需要 doubao；对话需要 qwen_omni。")];
}

- (void)doAction {
    NSString *text = [self commandText];
    if (!text || !self.client) return;
    TCloudAvatarUpdateResult r = [self.client action:text];
    [self log:[NSString stringWithFormat:L(@"%@ → %@"), @"action",
               TCloudAvatarUpdateResultName(r)]];
}

- (void)doInterrupt {
    if (!self.client) return;
    TCloudAvatarUpdateResult r = [self.client interrupt];
    [self log:[NSString stringWithFormat:L(@"%@ → %@"), @"interrupt",
               TCloudAvatarUpdateResultName(r)]];
}

/* ============================ Stop ============================ */

- (void)stopDemo {
    if (self.client) {
        [self.client stop];
        [self log:L(@"已发出结束请求")];
    }
    [self setButton:self.stopBtn enabled:NO];
    [self setCommandButtonsEnabled:NO];
    // ⚠️ Do not leave the room here: the ENDED callback is the single teardown path,
    //    so a server-side end (timeout / credits) takes the same route.
}

/* ============================ Keyboard ============================ */

- (void)dismissKeyboard {
    [self.view endEditing:YES];
}

- (BOOL)textFieldShouldReturn:(UITextField *)textField {
    [textField resignFirstResponder];
    return YES;
}


- (void)keyboardWillChangeFrame:(NSNotification *)note {
    NSDictionary *info = note.userInfo;
    CGRect end = [info[UIKeyboardFrameEndUserInfoKey] CGRectValue];
    CGRect endInView = [self.view convertRect:end fromView:nil];
    CGFloat overlap = MAX(0, CGRectGetMaxY(self.view.bounds) - CGRectGetMinY(endInView));
    [self applyKeyboardInset:overlap];
    NSTimeInterval duration = [info[UIKeyboardAnimationDurationUserInfoKey] doubleValue];
    [UIView animateWithDuration:duration animations:^{
        [self.view layoutIfNeeded];
    }];
    // ⚠️ 等这一拍结束、inset 生效后再滚动；和键盘动画同一拍会算错可滚动距离
    dispatch_async(dispatch_get_main_queue(), ^{
        [self scrollActiveFieldIntoView];
    });
}

- (void)keyboardWillHide:(NSNotification *)note {
    [self applyKeyboardInset:0];
}

- (void)applyKeyboardInset:(CGFloat)bottom {
    // ⚠️ 没有这一步时，键盘弹出后输入框会留在键盘下面，输入的字符看不见
    UIEdgeInsets inset = self.scroll.contentInset;
    inset.bottom = bottom;
    self.scroll.contentInset = inset;
    self.scroll.scrollIndicatorInsets = inset;
}

- (UIView *)firstResponderInView:(UIView *)view {
    if (view.isFirstResponder) return view;
    for (UIView *sub in view.subviews) {
        UIView *found = [self firstResponderInView:sub];
        if (found) return found;
    }
    return nil;
}

- (void)scrollActiveFieldIntoView {
    UIView *first = [self firstResponderInView:self.view];
    if (!first) return;
    [self.scroll layoutIfNeeded];

    CGRect rect = [first convertRect:first.bounds toView:self.scroll];
    CGFloat visibleBottom = self.scroll.bounds.size.height - self.scroll.contentInset.bottom;
    CGFloat delta = CGRectGetMaxY(rect) - visibleBottom + 32;
    if (delta <= 0) return;

    CGFloat maxOffset = MAX(0, self.scroll.contentSize.height
                               + self.scroll.contentInset.bottom
                               - self.scroll.bounds.size.height);
    CGFloat target = MIN(maxOffset, self.scroll.contentOffset.y + delta);
    [self.scroll setContentOffset:CGPointMake(0, target) animated:YES];
}

/* ============================ Helpers ============================ */

- (void)updateOverlay:(NSString *)state {
    NSString *room = self.client.joinInfo.channelId ?: @"-";
    self.statePill.text = [NSString stringWithFormat:@" %@ ", state];
    self.roomLabel.text = [NSString stringWithFormat:@"room: %@", room];

    UIColor *pillBackground = [UIColor colorWithWhite:0 alpha:0.55];
    UIColor *pillText = TCAColor(0x3DDC97);
    if ([state isEqualToString:@"active"]) {
        pillBackground = TCAColor(0x3DDC97);
        pillText = TCAColor(0x0B0F0C);
    } else if ([state isEqualToString:@"failed"] || [state isEqualToString:@"ended"]) {
        pillBackground = TCAColor(0x2A1E22);
        pillText = TCAColor(0xFF7A85);
    }
    self.statePill.backgroundColor = pillBackground;
    self.statePill.textColor = pillText;
}

/** 界面上的轻量提示：不再把日志铺在页面上。 */
- (void)showToast:(NSString *)message {
    dispatch_async(dispatch_get_main_queue(), ^{
        UILabel *toast = [[UILabel alloc] init];
        toast.text = [NSString stringWithFormat:@"  %@  ", message];
        toast.numberOfLines = 0;
        toast.textAlignment = NSTextAlignmentCenter;
        toast.font = [UIFont systemFontOfSize:13 weight:UIFontWeightMedium];
        toast.textColor = TCAColor(0xF5F7FA);
        toast.backgroundColor = TCAColor(0x2A2F3A);
        toast.layer.cornerRadius = 12;
        toast.clipsToBounds = YES;
        toast.alpha = 0;
        toast.translatesAutoresizingMaskIntoConstraints = NO;
        [self.view addSubview:toast];
        [NSLayoutConstraint activateConstraints:@[
            [toast.leadingAnchor constraintGreaterThanOrEqualToAnchor:self.view.leadingAnchor constant:24],
            [toast.trailingAnchor constraintLessThanOrEqualToAnchor:self.view.trailingAnchor constant:-24],
            [toast.centerXAnchor constraintEqualToAnchor:self.view.centerXAnchor],
            [toast.bottomAnchor constraintEqualToAnchor:self.view.safeAreaLayoutGuide.bottomAnchor constant:-24],
        ]];
        [UIView animateWithDuration:0.18 animations:^{ toast.alpha = 1.0; } completion:^(BOOL finished) {
            [UIView animateWithDuration:0.25 delay:2.2 options:0 animations:^{
                toast.alpha = 0.0;
            } completion:^(BOOL finished) {
                [toast removeFromSuperview];
            }];
        }];
    });
}

/** 诊断日志只进 Xcode 控制台，不再显示在界面上。 */
- (void)log:(NSString *)line {
    NSLog(@"[AvatarDemo] %@", line);
}

@end
