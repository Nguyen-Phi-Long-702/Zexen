from pathlib import Path
from shutil import copy
src = Path("app/src/main/java/com/philong/zexen")

def change(path, match, replacement):
    source = path.read_text()
    assert source.count(match) == 1, match
    path.write_text(source.replace(match, replacement))

change(Path("app/build.gradle.kts"), 'applicationId = "com.philong.zexen"', 'applicationId = "com.philong.zexen.boundary"')
manifest = Path("app/src/main/AndroidManifest.xml")
change(manifest, '<uses-permission android:name="android.permission.INTERNET" />', '')
change(manifest, '<activity', '''<provider android:name="com.philong.zexen.media.SampleProvider"
            android:authorities="com.philong.zexen.boundary.files" android:exported="false"
            android:grantUriPermissions="true">
            <meta-data android:name="android.support.FILE_PROVIDER_PATHS" android:resource="@xml/samples" />
        </provider>
        <activity''')
paths = Path("app/src/main/res/xml/samples.xml")
paths.parent.mkdir(exist_ok=True)
paths.write_text('<paths><files-path name="samples" path="data/"/></paths>')
copy("../.github/media/Probe.kt", src / "media")
main = src / "MainActivity.kt"
change(main, 'enableEdgeToEdge()', 'enableEdgeToEdge()\n        com.philong.zexen.media.Probe.initialize(this)')
change(main, 'import androidx.compose.foundation.layout.fillMaxSize', 'import androidx.compose.foundation.layout.fillMaxSize\nimport androidx.compose.foundation.layout.safeDrawingPadding')
change(main, 'ZexenNavigation(email)', 'androidx.compose.foundation.layout.Box(Modifier.safeDrawingPadding()) { com.philong.zexen.presentation.VideoScreen { finish() } }')
screen = src / "presentation/VideoScreen.kt"
change(screen, 'val picker = rememberLauncherForActivityResult', '''LaunchedEffect(Unit) {
        Probe.fixture(context)?.let { select(it) }
    }
    val document = rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.OpenDocument()
    ) { uri ->
        if (uri != null) {
            val grant = context.checkUriPermission(uri, android.os.Process.myPid(), android.os.Process.myUid(), 1)
            Probe.record("document grant=$grant")
            if (Probe.mode == "document") File(context.filesDir, "selection").writeText(uri.toString())
            select(uri)
        }
    }
    val picker = rememberLauncherForActivityResult''')
change(screen, 'picker.launch(PickVisualMediaRequest(PickVisualMedia.VideoOnly))', '''if (Probe.mode == "document" || Probe.mode == "lost") document.launch(arrayOf("video/*"))
            else picker.launch(PickVisualMediaRequest(PickVisualMedia.VideoOnly))''')
change(screen, 'phase = Phase.Ready(result)', '''Probe.record("ready info=${result.info} moov=${result.moovEnd} bytes=${result.video.bytes} jpg=${result.cover.bytes} sha=${result.video.sha256}")
                phase = Phase.Ready(result)''')
change(screen, 'phase = Phase.Failed(failure.problem)', '''Probe.record("rejected=${failure.problem}")
                phase = Phase.Failed(failure.problem)''')
change(screen, 'directory.deleteRecursively()', 'directory.deleteRecursively(); Probe.record("removed=${!directory.exists()}")')
export = src / "media/VideoExport.kt"
change(export, 'val jpeg = File(directory, "cover.jpg")', 'val jpeg = if (Probe.mode == "jpegFull") File("/dev/full") else File(directory, "cover.jpg")')
change(export, 'val fallback = transcode(context, input, output,', '''val target = if (Probe.mode == "exportFull") File("/dev/full") else output
        val fallback = transcode(context, input, target,''')
change(export, 'val info = inspect(output, source)', 'Probe.output(output)\n        val info = inspect(output, source)')
change(export, 'if (error is MediaFailure)', 'Probe.record("stage=$stage")\n        Probe.trace(error)\n        if (error is MediaFailure)')
files = src / "media/VideoFiles.kt"
change(export, '.setMuxerFactory(InAppMp4Muxer.Factory())', '.setMuxerFactory(Probe.muxer(context))')
change(export, 'val image = thumbnail(output, info, jpeg)', 'val image = thumbnail(output, info, jpeg, context)')
change(files, 'info: VideoInfo, jpeg: File): Bitmap', 'info: VideoInfo, jpeg: File, context: android.content.Context): Bitmap')
change(files, 'jpeg.outputStream().use { bytes.writeTo(it) }', '(if (Probe.mode == "proxyJpeg") Probe.limited(context) else jpeg.outputStream()).use { bytes.writeTo(it) }')
change(files, 'if (bytes.size() in', 'Probe.record("quality=$quality bytes=${bytes.size()}")\n                if (bytes.size() in')
change(files, 'retriever.getFrameAtTime(minOf', 'Probe.record("coverUs=${minOf(1_000_000L, info.durationUs / 2)}")\n        retriever.getFrameAtTime(minOf')
change(files, 'verify(declared <= SOURCE_LIMIT', 'Probe.record("declared=$declared")\n        verify(declared <= SOURCE_LIMIT')
change(files, 'verify(codecs.findDecoderForFormat(video) != null)', '''val decoder = codecs.findDecoderForFormat(video)
            Probe.record("mime=$codec size=$size transfer=${video.intOrNull(MediaFormat.KEY_COLOR_TRANSFER)} decoder=$decoder")
            verify(decoder != null)''')
change(files, 'val tracks =', 'Probe.record("tracks=${extractor.trackCount} output=$output")\n        val tracks =')
change(files, 'verify(codec != MediaFormat.MIMETYPE_VIDEO_DOLBY_VISION', 'Probe.record("track=$codec color=${video.intOrNull(MediaFormat.KEY_COLOR_TRANSFER)}")\n        verify(codec != MediaFormat.MIMETYPE_VIDEO_DOLBY_VISION')
change(export, 'val source = inspect(input)', 'val source = inspect(input)\n        Probe.count(input, false)')
change(export, 'val end = moovEnd(output)', 'Probe.count(output, true)\n        val end = moovEnd(output)')
change(export, 'val fallback = transcode(context, input, target,', '''val fallback = if (Probe.mode == "coverOnly") {
            input.copyTo(target)
            false
        } else transcode(context, input, target,''')
change(export, '.setEncoderFactory(encoder)', '''.setEncoderFactory(encoder)
        .apply {
            if (Probe.mode == "software") {
                val decoder = androidx.media3.transformer.DefaultDecoderFactory.Builder(context)
                    .setMediaCodecSelector(androidx.media3.exoplayer.mediacodec.MediaCodecSelector.PREFER_SOFTWARE)
                    .build()
                setAssetLoaderFactory(androidx.media3.transformer.DefaultAssetLoaderFactory(
                    context, decoder, androidx.media3.common.util.Clock.DEFAULT, null,
                    androidx.media3.datasource.DataSourceBitmapLoader(context)))
            }
        }''')
