package com.philong.zexen.media

import java.util.UUID
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.*

@Serializable
internal data class Watch(
    @SerialName("event_id") val id: String,
    @SerialName("video_id") val clip: String,
    @SerialName("event_type") val kind: String,
    @SerialName("watch_duration_ms") val ms: Int
)

internal class WatchClock(private val video: String, private val duration: Int) {
    private var start: Long? = null
    private var elapsed = 0L
    private var ended = false

    fun playing(value: Boolean, now: Long) {
        if (ended) return
        if (!value) {
            start?.let { elapsed += (now - it).coerceAtLeast(0) }
            start = null
        } else if (start == null) start = now
    }

    fun finish(now: Long): Watch? {
        if (ended) return null
        playing(false, now)
        ended = true
        val ms = elapsed.coerceAtMost(duration.toLong()).toInt()
        return Watch(UUID.randomUUID().toString(), video, if (ms >= 3000) "watch" else "skip", ms)
    }
}

internal class WatchQueue {
    private data class Entry(val watch: Watch, val at: Long)
    private val all = ArrayDeque<Entry>()
    private var held = 0
    private var parked = false
    private var after = 0L
    var droppedFull = 0
        private set

    private fun purge(now: Long) {
        while (all.size > held && now - all[held].at >= TTL) all.removeAt(held)
    }

    fun offer(event: Watch, now: Long) {
        purge(now)
        if (all.isEmpty()) parked = false
        if (all.size == 100) droppedFull++ else all.addLast(Entry(event, now))
    }

    fun begin(now: Long, wake: Boolean): List<Watch> {
        purge(now)
        if (held > 0) return emptyList()
        if (wake || all.isEmpty()) parked = false
        if (parked || now < after) return emptyList()
        held = minOf(20, all.size)
        return all.take(held).map { it.watch }
    }

    fun expiry() = all.first().at + TTL

    fun complete(now: Long, terminal: Boolean, wait: Long = 0) {
        if (terminal) repeat(held) { all.removeFirst() }
        held = 0
        parked = !terminal
        after = now + wait.coerceIn(0, Long.MAX_VALUE - now)
        purge(now)
        if (all.isEmpty()) parked = false
    }

    companion object {
        const val TTL = 86400000L

        fun confirmed(body: String?, batch: List<Watch>): Boolean = runCatching {
            val data = Json.parseToJsonElement(requireNotNull(body)).jsonObject
            val accepted = data.getValue("accepted").jsonPrimitive.int
            val duplicate = data.getValue("duplicates").jsonPrimitive.int
            val counted = data.getValue("counted_views").jsonPrimitive.int
            val rejected = data.getValue("rejected").jsonArray
            val ids = rejected.map { it.jsonObject.getValue("event_id").jsonPrimitive.content }
            accepted in 0..batch.size && duplicate in 0..batch.size && counted in 0..accepted &&
                ids.distinct().size == ids.size && ids.all { id -> batch.any { it.id == id } } &&
                accepted + duplicate + ids.size == batch.size
        }.getOrDefault(false)
    }
}
