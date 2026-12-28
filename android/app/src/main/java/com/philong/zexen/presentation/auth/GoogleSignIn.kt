package com.philong.zexen.presentation.auth

import android.app.Activity
import androidx.credentials.CredentialManager
import androidx.credentials.CustomCredential
import androidx.credentials.GetCredentialRequest
import com.google.android.libraries.identity.googleid.GetSignInWithGoogleOption
import com.google.android.libraries.identity.googleid.GoogleIdTokenCredential
import com.philong.zexen.R
import java.security.MessageDigest

internal class GoogleChoice(val id: String, val displayName: String?, val idToken: String)

internal fun nonceDigest(raw: String): String =
    MessageDigest.getInstance("SHA-256").digest(raw.toByteArray()).joinToString("") { "%02x".format(it) }

internal suspend fun selectLiveAccount(activity: Activity, digest: String): GoogleChoice {
    val option = GetSignInWithGoogleOption.Builder(activity.getString(R.string.google_web_client_id))
        .setNonce(digest)
        .build()
    val request = GetCredentialRequest.Builder().addCredentialOption(option).build()
    val result = CredentialManager.create(activity).getCredential(activity, request).credential
    require(result is CustomCredential && result.type == GoogleIdTokenCredential.TYPE_GOOGLE_ID_TOKEN_CREDENTIAL)
    return GoogleIdTokenCredential.createFrom(result.data).let { GoogleChoice(it.id, it.displayName, it.idToken) }
}
