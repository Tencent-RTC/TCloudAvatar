Pod::Spec.new do |s|
  s.name             = 'tcloud_avatar'
  s.version          = '1.4.1'
  s.summary          = 'Tencent Cloud Avatar SDK for Flutter (control plane).'
  s.description      = <<-DESC
Flutter bridge for the Tencent Cloud Avatar (数字人) control plane:
task lifecycle, state, JoinInfo and commands. The realtime call layer is
included in the same package as a Dart entry point.
                       DESC
  s.homepage         = 'https://cloud.tencent.com/'
  s.license          = { :type => 'Proprietary' }
  s.author           = { 'Tencent Cloud' => 'https://cloud.tencent.com/' }
  s.source           = { :path => '.' }
  s.source_files     = 'Classes/**/*'
  s.vendored_frameworks = 'Frameworks/TCloudAvatar.xcframework'
  s.dependency 'Flutter'
  s.platform         = :ios, '12.0'
  s.static_framework = true
  s.swift_version    = '5.0'

  s.pod_target_xcconfig = {
    'DEFINES_MODULE' => 'YES',
    'EXCLUDED_ARCHS[sdk=iphonesimulator*]' => 'i386',
  }
end
