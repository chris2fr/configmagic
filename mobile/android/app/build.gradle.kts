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


    // the key every release is signed with, so that one installs over the last. It comes from the
    // environment (CI's secrets), never from the repository; without it, this machine's debug key
    val keystore = System.getenv("ANDROID_KEYSTORE").orEmpty()
    if (keystore.isNotEmpty()) signingConfigs.create("release") {
        storeFile = file(keystore)
        storePassword = System.getenv("ANDROID_KEYSTORE_PASSWORD")
        keyAlias = "configmagic"
        keyPassword = System.getenv("ANDROID_KEYSTORE_PASSWORD")
    }

    // the pages the animals open, written once for every application
    sourceSets.getByName("main").assets.srcDir("../../../internal/help/pages")

    buildTypes {
        release {
            isMinifyEnabled = false
            // Not signed for a store: it is installed by hand, or by the app's own update.
            signingConfig = signingConfigs.findByName("release") ?: signingConfigs.getByName("debug")
        }
    }

    packaging { resources.excludes += "META-INF/versions/9/OSGI-INF/MANIFEST.MF" }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
}

dependencies {
    // one version of the Kotlin library for everything
    implementation(platform("org.jetbrains.kotlin:kotlin-bom:1.9.24"))
    implementation("androidx.appcompat:appcompat:1.6.1")
    implementation("androidx.drawerlayout:drawerlayout:1.2.0")
    implementation("com.google.android.material:material:1.11.0")
    implementation("androidx.swiperefreshlayout:swiperefreshlayout:1.1.0")
    // CommonMark, as wiki pages and posts are written
    implementation("org.commonmark:commonmark:0.24.0")
    implementation("org.commonmark:commonmark-ext-gfm-tables:0.24.0")
    implementation("org.commonmark:commonmark-ext-gfm-strikethrough:0.24.0")
    implementation("org.commonmark:commonmark-ext-task-list-items:0.24.0")
    // KeePass files (MIT): the version built with this Kotlin
    implementation("app.keemobile:kotpass:0.10.0")
    implementation("com.squareup.okio:okio:3.9.0")
    testImplementation("junit:junit:4.13.2")
}
