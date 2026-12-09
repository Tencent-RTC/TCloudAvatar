plugins {
    id("com.android.application")
    id("kotlin-android")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_11)
    }
}

android {
    namespace = "com.tencent.tcloud_avatar_example"
    compileSdk = flutter.compileSdkVersion
    // Flutter 3.32.0 默认 26.3.11579264；permission_handler_android / super_player /
    // tcloud_avatar 等插件要求 27.0.12077973，NDK 向后兼容，统一到最高版本。
    ndkVersion = "27.0.12077973"

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }

    defaultConfig {
        // TODO: Specify your own unique Application ID (https://developer.android.com/studio/build/application-id.html).
        applicationId = "com.tencent.tcloud_avatar_example"
        // You can update the following values to match your application needs.
        // For more information, see: https://flutter.dev/to/review-gradle-config.
        minSdk = flutter.minSdkVersion
        targetSdk = flutter.targetSdkVersion
        versionCode = flutter.versionCode
        versionName = flutter.versionName
    }

    buildTypes {
        release {
            // TODO: Add your own signing config for the release build.
            // Signing with the debug keys for now, so `flutter run --release` works.
            signingConfig = signingConfigs.getByName("debug")
        }
    }
}

flutter {
    source = "../.."
}

// AGP 9 起严格校验 namespace 唯一性：上游依赖链里的 vectordrawable 1.0.0
// 与 vectordrawable-animated 1.0.0 用了同一个 namespace，会直接判构建失败。
// 1.1.0 已修复，这里强制统一到它。
configurations.all {
    resolutionStrategy {
        force(
            "androidx.vectordrawable:vectordrawable:1.1.0",
            "androidx.vectordrawable:vectordrawable-animated:1.1.0",
        )
    }
}
