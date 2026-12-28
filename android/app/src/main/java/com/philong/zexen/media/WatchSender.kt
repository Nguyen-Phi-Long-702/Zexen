package com.philong.zexen.media

import android.os.SystemClock
import android.util.Log
import com.philong.zexen.data.remote.api.Policy
import com.philong.zexen.data.session.Owner
import com.philong.zexen.data.session.SessionManager
import com.philong.zexen.di.origin
import com.philong.zexen.media.Posting.Companion.awaitBody
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody

internal class WatchSender(
    private val scope: CoroutineScope, private val sessions: SessionManager,
    private val client: () -> OkHttpClient
) {
    private var owner: Owner? = null
    private var queue = WatchQueue()
    private fun now() = SystemClock.elapsedRealtime()

    init {
        scope.launch {
            sessions.signedIn.collectLatest { account ->
                owner = account?.owner
                queue = WatchQueue()
                if (account != null) while (true) {
                    delay(10000)
                    flush(account.owner)
                }
            }
        }
    }

    fun offer(actor: Owner, watch: Watch) {
        if (actor == owner && sessions.active(actor)) queue.offer(watch, now())
    }

    fun flush(actor: Owner, wake: Boolean = false) {
        if (actor != owner || !sessions.active(actor)) return
        val pending = queue
        val batch = pending.begin(now(), wake)
        if (batch.isEmpty()) return
        val expiry = pending.expiry()
        scope.launch {
            var terminal = false
            var wait = 0L
            try {
                val payload = Json.encodeToString(mapOf("events" to batch))
                val request = Request.Builder().url(requireNotNull(origin.resolve("events")))
                    .post(payload.toRequestBody("application/json".toMediaType())).build()
                val reply = sessions.request(actor, request, Policy.Events, now() + 30000,
                    valid = { now() < expiry }, send = { client().awaitBody(it) })
                wait = reply.waitMs
                if (reply.status == 422) Log.w("Events", "422: ${batch.size}")
                terminal = reply.status == 422 || reply.status == 200 && WatchQueue.confirmed(reply.body, batch)
            } finally {
                pending.complete(now(), terminal, wait)
            }
        }
    }
}
