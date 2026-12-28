package com.philong.zexen.presentation

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.yield
import org.junit.Assert.*
import org.junit.Test

class RelationStateTest {
    @Test fun rapidTap() = runBlocking {
        val relation = RelationState(false, 0)
        val first = CompletableDeferred<Int>()
        val calls = mutableListOf<Boolean>()
        val send: suspend (Boolean) -> Int = {
            calls.add(it)
            if (it) first.await() else 0
        }
        relation.request(this, true, send)
        yield()
        assertTrue(relation.selected)
        assertEquals(1, relation.number)
        relation.request(this, false, send)
        assertFalse(relation.selected)
        first.complete(1)
        yield()
        assertEquals(listOf(true,false), calls)
        assertFalse(relation.selected)
        assertEquals(0, relation.number)
        relation.request(this, true) { error("lost acknowledgement") }
        yield()
        assertFalse(relation.selected)
        assertEquals(true, relation.uncertain)
        relation.request(this, true) { 1 }
        yield()
        assertTrue(relation.selected)
        assertNull(relation.uncertain)
    }
}
