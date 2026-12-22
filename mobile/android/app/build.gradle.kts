plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

// CI passes -PversionName=0.1.9 -PversionCode=<run number>
val appVersionName = (findProperty("versionName") as String?) ?: "0.0.0-dev"
val appVersionCode = ((findProperty("versionCode") as String?) ?: "1").toInt()

android {
    namespace = "com.configmagic.app"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.configmagic.app"
        minSdk = 24
        targetSdk = 34
        versionCode = appVersionCode
        versionName = appVersionName
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            // Not signed with a store key: CI signs the APK with the debug key so it can be
            // installed by hand. A Play Store build needs your own keystore.
            signingConfig = signingConfigs.getByName("debug")
        }
    }

    // The server chooser page is shared with the iOS app.
    sourceSets["main"].assets.srcDirs("src/main/assets", "../../shared")

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
}

dependencies {
    implementation("androidx.webkit:webkit:1.11.0")
    implementation("androidx.swiperefreshlayout:swiperefreshlayout:1.1.0")
    testImplementation("junit:junit:4.13.2")
}
