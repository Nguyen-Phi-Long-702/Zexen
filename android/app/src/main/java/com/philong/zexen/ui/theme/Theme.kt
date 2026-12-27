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
    primary = Color(0xFF0066CC)
)

private val DarkColors = darkColorScheme(
    surface = Color(0xFF171719),
    onSurface = Color(0xFFF5F5F7),
    primary = Color(0xFF66B6FF)
)

@Composable
fun ZexenTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = if (isSystemInDarkTheme()) DarkColors else LightColors,
        content = content
    )
}
