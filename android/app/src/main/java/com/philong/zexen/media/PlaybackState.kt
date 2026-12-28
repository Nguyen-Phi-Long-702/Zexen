package com.philong.zexen.media

import com.philong.zexen.data.session.Owner

internal data class PlaybackKey(val route: String, val owner: Owner, val generation: Long, val video: String)

internal class PlaybackState {
    @Volatile var current: PlaybackKey? = null
        private set
    @Volatile var foreground = false
    @Volatile var paused = false
    @Volatile var dragging = false

    fun switch(key: PlaybackKey?) {
        current = key
        paused = false
        dragging = false
    }

    fun ready(key: PlaybackKey) = key == current && foreground && !paused && !dragging

    fun allowNext(key: PlaybackKey, stable: Boolean, leased: Boolean, online: Boolean,
                  metered: Boolean, restricted: Boolean) =
        ready(key) && stable && leased && online && !metered && !restricted
}
