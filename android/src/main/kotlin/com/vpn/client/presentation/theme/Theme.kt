package com.vpn.client.presentation.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

private val DarkColorScheme = darkColorScheme(
    primary = Color(0xFF6750A4),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFF4E342E),
    onPrimaryContainer = Color(0xFFEADDFF),
    secondary = Color(0xFF03DAC6),
    onSecondary = Color(0xFF000000),
    secondaryContainer = Color(0xFF003D63),
    onSecondaryContainer = Color(0xFFE1E5FF),
    tertiary = Color(0xFF3DDA84),
    onTertiary = Color(0xFF000000),
    tertiaryContainer = Color(0xFF004C3F),
    onTertiaryContainer = Color(0xFFA1ECD6),
    error = Color(0xFFBA1A1A),
    onError = Color(0xFFFFCDD),
    errorContainer = Color(0xFF410002),
    onErrorContainer = Color(0xFFFFDAD6),
    background = Color(0xFF1C1B1F),
    onBackground = Color(0xFFE6E1E5),
    surface = Color(0xFF1C1B1F),
    onSurface = Color(0xFFE6E1E5),
    surfaceVariant = Color(0xFF1C1B1F),
    onSurfaceVariant = Color(0xFFE6E1E5),
    outline = Color(0xFF2C3136),
    outlineVariant = Color(0xFF1C1B1F),
    scrim = Color(0xFF000000),
    inverseSurface = Color(0xFFE6E1E5),
    inverseOnSurface = Color(0xFF1C1B1F),
    inversePrimary = Color(0xFF6750A4)
)

private val LightColorScheme = lightColorScheme(
    primary = Color(0xFF6750A4),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFF9BDF6F),
    onPrimaryContainer = Color(0xFF002171),
    secondary = Color(0xFF03DAC6),
    onSecondary = Color(0xFF000000),
    secondaryContainer = Color(0xFFDCE4FF),
    onSecondaryContainer = Color(0xFF003063),
    tertiary = Color(0xFF3DDA84),
    onTertiary = Color(0xFF000000),
    tertiaryContainer = Color(0xFFA1ECD6),
    onTertiaryContainer = Color(0xFF002171),
    error = Color(0xFFBA1A1A),
    onError = Color(0xFFFFCDD),
    errorContainer = Color(0xFFFFDAD6),
    background = Color(0xFFFFFBFE),
    onBackground = Color(0xFF1C1B1F),
    surface = Color(0xFFFFFBFE),
    onSurface = Color(0xFF1C1B1F),
    surfaceVariant = Color(0xFFE4E3E8),
    onSurfaceVariant = Color(0xFF1C1B1F),
    outline = Color(0xFF747775),
    outlineVariant = Color(0xFFC4C7C5),
    scrim = Color(0xFF000000),
    inverseSurface = Color(0xFF1C1B1F),
    inverseOnSurface = Color(0xFFF4F4F5),
    inversePrimary = Color(0xFF6750A4)
)

@Composable
fun VPNClientTheme(
    darkTheme: Boolean = isSystemInDarkTheme(),
    content: @Composable () -> Unit
) {
    val colorScheme = if (darkTheme) DarkColorScheme else LightColorScheme

    MaterialTheme(
        colorScheme = colorScheme,
        content = content
    )
}
