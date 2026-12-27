package com.philong.zexen

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.ui.Modifier
import com.philong.zexen.presentation.auth.EmailViewModel
import com.philong.zexen.presentation.navigation.ZexenNavigation
import com.philong.zexen.ui.theme.ZexenTheme
import dagger.hilt.android.AndroidEntryPoint

@AndroidEntryPoint
class MainActivity : ComponentActivity() {
    private val email by viewModels<EmailViewModel>()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            ZexenTheme {
                Surface(modifier = Modifier.fillMaxSize()) { ZexenNavigation(email) }
            }
        }
    }
}
