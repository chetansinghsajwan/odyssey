# The Android SDK, NDK and JDK for the Tauri Android build. Google ships the build tools for x86-64 Linux
# and macOS only, so this is built only on x86-64 Linux, and is empty elsewhere.
{
    pkgs,
    system,
}: let
    supported = system == "x86_64-linux";
    sdk = pkgs.androidenv.composeAndroidPackages {
        platformVersions = ["36" "37.0"];
        buildToolsVersions = ["36.0.0"];
        includeNDK = true;
        ndkVersions = ["29.0.14206865"];
    };
    home = "${sdk.androidsdk}/libexec/android-sdk";
in {
    inherit supported;

    packages = pkgs.lib.optional supported pkgs.jdk17;

    # Where the build finds the SDK and NDK, and the JDK for Gradle. Gradle reads aapt2 from the nix build
    # tools, since the SDK folder is read-only.
    env = pkgs.lib.optionalAttrs supported {
        ANDROID_HOME = home;
        # Gradle fails when the two differ, and some CI runners preset this one.
        ANDROID_SDK_ROOT = home;
        NDK_HOME = "${home}/ndk-bundle";
        JAVA_HOME = "${pkgs.jdk17}";
        GRADLE_OPTS = "-Dorg.gradle.project.android.aapt2FromMavenOverride=${home}/build-tools/36.0.0/aapt2";
    };
}
