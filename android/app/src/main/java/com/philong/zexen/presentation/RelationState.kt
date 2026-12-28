package com.philong.zexen.presentation

import android.os.SystemClock
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.philong.zexen.data.remote.api.Policy
import com.philong.zexen.data.session.Owner
import com.philong.zexen.data.session.SessionManager
import com.philong.zexen.di.origin
import com.philong.zexen.media.Posting.Companion.awaitBody
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch
import kotlinx.serialization.json.*
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody

internal class RelationState(initial: Boolean, count: Int?) {
    private var confirmed = initial
    private var confirmedCount = count
    private var revision = 0L
    private var running = false
    var selected by mutableStateOf(initial)
        private set
    var number by mutableStateOf(count)
        private set
    var uncertain by mutableStateOf<Boolean?>(null)
        private set

    fun request(scope: CoroutineScope, value: Boolean, send: suspend (Boolean) -> Int?) {
        revision++
        selected = value
        uncertain = null
        number = confirmedCount?.let { (it + if (value == confirmed) 0 else if (value) 1 else -1).coerceAtLeast(0) }
        if (running) return
        running = true
        scope.launch {
            try {
                do {
                    val stamp = revision
                    val desired = selected
                    try {
                        confirmedCount = send(desired)
                        confirmed = desired
                    } catch (cancel: CancellationException) {
                        throw cancel
                    } catch (_: Exception) {
                        if (stamp == revision) {
                            uncertain = desired
                            selected = confirmed
                        }
                    }
                    if (stamp == revision) number = confirmedCount
                } while (stamp != revision)
            } finally {
                running = false
            }
        }
    }
}

internal suspend fun changeRelation(
    sessions: SessionManager, owner: Owner, client: OkHttpClient,
    feed: Long, target: String, follow: Boolean, desired: Boolean
): Int? {
    require(java.util.UUID.fromString(target).toString() == target)
    val route = if (follow) "users/$target/follow" else "videos/$target/like"
    val builder = Request.Builder().url(requireNotNull(origin.resolve(route)))
    val request = if (desired) builder.put(ByteArray(0).toRequestBody()).build() else builder.delete().build()
    val response = sessions.request(owner, request, Policy.Desired, SystemClock.elapsedRealtime() + 30000,
        valid = { sessions.feedGeneration == feed }, send = { client.awaitBody(it) })
    require(response.status == 200)
    val data = Json.parseToJsonElement(requireNotNull(response.body)).jsonObject
    require(data.getValue(if (follow) "following" else "liked").jsonPrimitive.boolean == desired)
    val count = data.getValue(if (follow) "follower_count" else "like_count")
    if (count is JsonNull && !desired) return null
    return count.jsonPrimitive.int.also { require(it >= 0) }
}
