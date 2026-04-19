# Add project specific ProGuard rules here.
# You can control the set of applied configuration files using the
# proguardFiles setting in build.gradle.

# Keep VPN related classes
-keep class com.vpn.client.** { *; }
-keep class com.vpn.client.service.** { *; }
-keep class com.vpn.client.data.** { *; }

# Keep Retrofit and OkHttp classes
-keep class retrofit2.** { *; }
-keep class okhttp3.** { *; }
-dontwarn retrofit2.**
-dontwarn okhttp3.**

# Keep Hilt classes
-keep class dagger.hilt.** { *; }
-keep class * extends dagger.hilt.android.HiltAndroidApp
-dontwarn dagger.hilt.**

# Keep Kotlin serialization
-keepattributes *Annotation, *EnclosingClass
-keepclassnames class kotlinx.serialization.** { *; }
-dontwarn kotlinx.serialization.**

# Keep Room database classes
-keep class * extends androidx.room.RoomDatabase
-keep @androidx.room.Entity class *
-dontwarn androidx.room.**

# Keep Compose classes
-keep class androidx.compose.** { *; }
-dontwarn androidx.compose.**

# Keep data classes used with Compose
-keep class * implements androidx.compose.ui.tooling.PreviewParameterProvider

# Keep native methods
-keepclasseswithmembernames class * {
    native <methods>;
}

# Keep WebView classes (if used)
-keep class android.webkit.** { *; }

# Remove logging in release
-assumenosideeffects class android.util.Log {
    public static *** v(...);
    public static *** d(...);
    public static *** i(...);
}
