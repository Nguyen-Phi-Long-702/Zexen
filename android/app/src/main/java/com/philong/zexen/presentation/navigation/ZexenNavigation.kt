package com.philong.zexen.presentation.navigation

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.philong.zexen.R
import kotlinx.serialization.Serializable

@Serializable
private object Launch

@Serializable
private object Login

@Composable
fun ZexenNavigation() {
    val controller = rememberNavController()
    NavHost(controller, startDestination = Launch, modifier = Modifier.safeDrawingPadding()) {
        composable<Launch> {
            Column(
                modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically)
            ) {
                Image(painterResource(R.drawable.zexen), null, Modifier.size(82.dp))
                Text(
                    stringResource(R.string.app_name),
                    fontSize = 44.sp,
                    fontWeight = FontWeight.SemiBold,
                    letterSpacing = (-2).sp,
                    lineHeight = 57.sp
                )
                TextButton(onClick = { controller.navigate(Login) { launchSingleTop = true } }) {
                    Text(stringResource(R.string.start), fontSize = 15.sp, letterSpacing = (-0.26).sp)
                    Spacer(Modifier.width(8.dp))
                    Icon(painterResource(R.drawable.chevron_right), null, Modifier.size(17.dp))
                }
            }
        }
        composable<Login> {
            Text(
                stringResource(R.string.login),
                modifier = Modifier.padding(horizontal = 24.dp, vertical = 12.dp),
                fontSize = 34.sp,
                fontWeight = FontWeight.SemiBold
            )
        }
    }
}
