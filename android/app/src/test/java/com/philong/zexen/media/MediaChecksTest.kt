package com.philong.zexen.media

import java.nio.ByteBuffer
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class MediaChecksTest {
    @Test fun orderedTagsAndFingerprint() {
        val tags = requireNotNull(parseTags("#A #e\u0301 #A"))
        assertEquals(listOf("A","é","A"), tags)
        assertNull(parseTags("#a-b"))
        assertNull(parseTags("a ".repeat(11)))
        assertNull(parseTags("#" + "x".repeat(31)))
        val d = Draft("owner", 1, "session", "id", "uri", true, "é", tags,
            100, "a".repeat(64), 42, "b".repeat(64))
        assertEquals(64, d.hash().length)
        assertNotEquals(d.hash(), d.copy(tags = tags.sorted()).hash())
        assertNotEquals(d.hash(), d.copy(coverBytes = 41).hash())
        assertEquals(d.hash(), d.copy(submitted = true, cancel = true).hash())
    }

    @get:Rule val folder = TemporaryFolder()

    @Test fun limitsAreInclusive() {
        for (output in listOf(false, true)) {
            val limit = if (output) 52_428_800L else 104_857_600L
            verifyLength(limit, 60_000_000, output)
            for ((bytes, duration) in listOf(0L to 1L, 1L to 0L, limit + 1 to 1L, 1L to 60_000_001L)) {
                assertThrows(MediaFailure::class.java) { verifyLength(bytes, duration, output) }
            }
        }
    }

    @Test fun dimensionsFollowDisplayOrientation() {
        assertEquals(Size(720, 1280), Size(1080, 1920).fitted())
        assertEquals(Size(1280, 720), Size(1920, 1080).fitted())
        assertEquals(Size(640, 360), Size(640, 360).fitted())
        assertTrue(Size(720, 720).fits(Size(900, 900)))
        assertFalse(Size(722, 722).fits(Size(900, 900)))
        assertFalse(Size(720, 1280).fits(Size(1280, 720)))
        assertFalse(Size(640, 360).fits(Size(320, 180)))
        assertFalse(Size(640, 300).fits(Size(640, 360)))
    }

    private fun box(name: String, size: Int = 12): ByteArray =
        ByteBuffer.allocate(12).putInt(size).put(name.toByteArray()).putInt(0).array()

    @Test fun fastStartRequiresACompleteBoundedBoxBeforeMedia() {
        val file = folder.newFile()
        val moov = box("moov")
        val mdat = box("mdat")
        file.writeBytes(box("ftyp") + moov + mdat)
        assertEquals(24L, moovEnd(file))
        val extended = ByteBuffer.allocate(20).putInt(1).put("moov".toByteArray()).putLong(20).putInt(0).array()
        file.writeBytes(extended + mdat)
        assertEquals(20L, moovEnd(file))
        for (bad in listOf(mdat + moov, moov, moov + moov + mdat, box("moov", 4) + mdat,
            box("moov", 1), box("moov", -1), box("moov", 0) + mdat,
            box("moov", 1_048_577) + ByteArray(1_048_565) + mdat, moov + box("mdat", 99))) {
            file.writeBytes(bad)
            assertThrows(MediaFailure::class.java) { moovEnd(file) }
        }
    }

    @Test fun hashCountsTheExactSealedBytes() {
        val original = folder.newFile().apply { writeText("abc") }
        val changed = folder.newFile().apply { writeText("abd") }
        val digest = seal(original, 3)
        assertEquals(3L, digest.bytes)
        assertEquals("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", digest.sha256)
        assertNotEquals(digest.sha256, seal(changed, 3).sha256)
        assertThrows(MediaFailure::class.java) { seal(folder.newFile(), COVER_LIMIT) }
        assertThrows(MediaFailure::class.java) { seal(folder.newFile().apply { writeBytes(ByteArray(524289)) }, COVER_LIMIT) }
    }
}
