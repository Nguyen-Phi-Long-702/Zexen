package com.philong.zexen.media

import com.philong.zexen.data.session.Owner
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackStateTest {
    @Test fun onlyVersionedCdn() {
        val url = "https://res.cloudinary.com/demo/video/upload/fl_original/v123/clip.mp4"
        assertTrue(assetVersion(url) == "/demo/video/upload/fl_original/v123/clip.mp4")
        assertTrue(assetVersion(url.replace("fl_original/", "")) == null)
        for (bad in listOf(url.replace("https", "http"), url.replace("v123/", ""),
            url.replace(".com", ".com.invalid"), url + "?token=bad")) {
            assertTrue(assetVersion(bad) == null)
        }
    }

    @Test fun handoffAndRestrictions() {
        val state = PlaybackState()
        val first = PlaybackKey("feed", Owner("a", 3), 1, "item")
        state.switch(first)
        assertFalse(state.ready(first))
        state.foreground = true
        assertTrue(state.ready(first))
        state.paused = true
        state.foreground = false
        state.foreground = true
        assertFalse(state.ready(first))
        state.paused = false
        state.dragging = true
        assertFalse(state.ready(first))
        repeat(20) { i ->
            val next = first.copy(route = "page$i", generation = i + 2L)
            state.switch(next)
            assertFalse(state.ready(first))
            assertFalse(state.ready(next.copy(owner = Owner("b", 4))))
            assertTrue(state.allowNext(next, true, true, true, false, false))
            assertFalse(state.allowNext(next, true, true, true, true, false))
            assertFalse(state.allowNext(next, true, true, true, false, true))
            assertFalse(state.allowNext(next, true, true, false, false, false))
            assertFalse(state.allowNext(next, true, false, true, false, false))
            assertFalse(state.allowNext(next, false, true, true, false, false))
        }
        state.switch(null)
        assertFalse(state.ready(first))
    }
}
