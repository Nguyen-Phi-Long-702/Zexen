package com.philong.zexen.presentation.auth

import android.app.Activity

internal val packagedNotice: String? = null

internal suspend fun selectGoogleAccount(activity: Activity, digest: String) = selectLiveAccount(activity, digest)

internal val noticeParagraphs = emptyList<String>()
