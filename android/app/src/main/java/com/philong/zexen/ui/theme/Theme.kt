package com.philong.zexen.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

private val LightColors = lightColorScheme(
    surface = Color.White,
    onSurface = Color(0xFF1D1D1F),
    surfaceVariant = Color(0xFFFAFAFC),
    onSurfaceVariant = Color(0xFF65656A),
    outlineVariant = Color(0xFFD6D6D6),
    error = Color(0xFFBB3028),
    primary = Color(0xFF0066CC)
)

private val DarkColors = darkColorScheme(
    surface = Color(0xFF171719),
    onSurface = Color(0xFFF5F5F7),
    surfaceVariant = Color(0xFF242426),
    onSurfaceVariant = Color(0xFFB0B0B7),
    outlineVariant = Color(0xFF49494E),
    error = Color(0xFFFF8B84),
    primary = Color(0xFF66B6FF)
)

@Composable
fun ZexenTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = if (isSystemInDarkTheme()) DarkColors else LightColors,
        content = content
    )
}
