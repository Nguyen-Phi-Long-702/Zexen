package com.philong.zexen.media

import org.junit.Assert.*
import org.junit.Test

class WatchQueueTest {
    @Test fun clockStopsWhilePaused() {
        val clock = WatchClock("clip", 5000)
        clock.playing(true, 0)
        clock.playing(false, 1000)
        clock.playing(true, 30000)
        assertEquals(2999, clock.finish(31999)?.ms)
        assertNull(clock.finish(32000))
        val replay = WatchClock("clip", 3000)
        replay.playing(true, 0)
        val event = requireNotNull(replay.finish(7000))
        assertEquals("watch", event.kind)
        assertEquals(3000, event.ms)
    }

    @Test fun inFlightCountsTowardLimitAndSurvivesTtl() {
        val queue = WatchQueue()
        fun item(i: Int) = Watch(i.toString(), "clip", "skip", 0)
        repeat(100) { queue.offer(item(it), 0) }
        val batch = queue.begin(1, false)
        assertEquals(20, batch.size)
        queue.offer(item(100), 2)
        assertEquals(1, queue.droppedFull)
        assertTrue(queue.begin(3, true).isEmpty())
        queue.complete(4, false, 1000)
        repeat(10) { assertTrue(queue.begin(10000L + it, false).isEmpty()) }
        assertEquals(batch, queue.begin(20000, true))
        queue.offer(item(101), WatchQueue.TTL)
        assertTrue(queue.begin(WatchQueue.TTL, true).isEmpty())
        queue.complete(WatchQueue.TTL, false)
        assertEquals(listOf(item(101)), queue.begin(WatchQueue.TTL, true))
        queue.complete(WatchQueue.TTL, true)
        assertTrue(queue.begin(WatchQueue.TTL, false).isEmpty())
    }

    @Test fun partialAck() {
        val batch = listOf("a","b","c").map { Watch(it, "clip", "skip", 0) }
        val ack = """{"accepted":1,"duplicates":1,"rejected":[{"event_id":"c","code":"INVALID_DURATION"}],"counted_views":0}"""
        assertTrue(WatchQueue.confirmed(ack, batch))
        assertFalse(WatchQueue.confirmed(ack, batch.take(2)))
        assertFalse(WatchQueue.confirmed(null, batch))
    }
}
