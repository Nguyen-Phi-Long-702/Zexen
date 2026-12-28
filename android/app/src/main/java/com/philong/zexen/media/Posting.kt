package com.philong.zexen.media

import android.os.SystemClock
import com.philong.zexen.data.remote.api.Policy
import com.philong.zexen.data.remote.api.WarmUp
import com.philong.zexen.data.session.Owner
import com.philong.zexen.data.session.SessionManager
import com.philong.zexen.di.NetworkModule
import com.philong.zexen.di.origin
import java.io.IOException
import java.util.UUID
import java.util.concurrent.TimeUnit
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.delay
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.serialization.json.*
import okhttp3.Call
import okhttp3.Callback
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import retrofit2.Response as Reply

internal enum class Outcome { Saved, Sending, Checking, Processing, Published, Failed, Unknown, Cancelling, Removed, Missing, Paused }

internal class Posting(
    private val sessions: SessionManager, private val owner: Owner, private val store: DraftStore, base: OkHttpClient
) {
    private val client = base.newBuilder().connectTimeout(20, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS).writeTimeout(30, TimeUnit.SECONDS).callTimeout(180, TimeUnit.SECONDS).build()
    private val warm = WarmUp(NetworkModule.healthApi(NetworkModule.retrofit(base)))

    private suspend fun call(request: Request): Reply<String> = client.awaitBody(request)

    companion object {
        internal suspend fun OkHttpClient.awaitBody(request: Request): Reply<String> = suspendCancellableCoroutine { cont ->
        val call = newCall(request)
        cont.invokeOnCancellation { call.cancel() }
        call.enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) { cont.resumeWithException(e) }
            override fun onResponse(call: Call, response: Response) {
                try {
                    response.use {
                        val raw = it.newBuilder().body(null).build()
                        if (!it.isSuccessful) {
                            val body = requireNotNull(it.body)
                            val bytes = body.bytes()
                            cont.resume(Reply.error(bytes.toResponseBody(body.contentType()), raw))
                        } else cont.resume(Reply.success(it.body?.string().orEmpty(), raw))
                    }
                } catch (e: IOException) { cont.resumeWithException(e) }
            }
        })
    }
    }

    private fun request(path: String) = Request.Builder().url(requireNotNull(origin.resolve(path)))
    private suspend fun execute(req: Request, policy: Policy, end: Long) =
        sessions.request(owner, req, policy, end, send = ::call)

    suspend fun send(d: Draft): Outcome {
        require(d.owner == owner.userId && d.session == sessions.sessionFor(owner) && !d.cancel)
        if (d.submitted) {
            val state = checkStatus(d)
            if (state != Outcome.Failed) return state
        }
        if (!store.valid(d)) return Outcome.Missing
        if (warm.connect() != 200 || warm.policy()?.upload != true) return Outcome.Paused
        val body = MultipartBody.Builder().setType(MultipartBody.FORM)
            .addFormDataPart("caption", d.caption)
            .addFormDataPart("hashtags", Json.encodeToString(d.tags))
            .addFormDataPart("video", "video.mp4", store.video.asRequestBody("video/mp4".toMediaType()))
            .addFormDataPart("thumbnail", "cover.jpg", store.cover.asRequestBody("image/jpeg".toMediaType()))
            .build()
        val req = request("videos/upload").post(body)
            .header("Idempotency-Key", d.id).header("X-Video-Bytes", d.bytes.toString())
            .header("X-Video-SHA256", d.digest).header("X-Thumbnail-Bytes", d.coverBytes.toString())
            .header("X-Thumbnail-SHA256", d.coverDigest).build()
        store.save(d.copy(submitted = true))
        val result = execute(req, Policy.Once, SystemClock.elapsedRealtime() + 180000)
        if (result.status == 202) return Outcome.Processing
        if (result.status in 200..201) {
            val video = Json.parseToJsonElement(result.body.orEmpty()).jsonObject["video"]?.jsonObject
            if (video != null && video["upload_request_id"]?.jsonPrimitive?.content == d.id &&
                video["status"]?.jsonPrimitive?.content == "PUBLISHED") return Outcome.Published
        }
        return Outcome.Unknown
    }

    suspend fun checkStatus(d: Draft): Outcome {
        require(d.owner == owner.userId && d.session == sessions.sessionFor(owner))
        val end = SystemClock.elapsedRealtime() + 30000
        repeat(if (d.cancel) 4 else 1) { i ->
            if (i > 0) delay(1000L shl (i - 1))
            val result = execute(request("uploads/"+d.id).get().build(), Policy.Get, end)
            if (result.status == 404) return@repeat
            if (result.status != 200) return Outcome.Unknown
            val data = Json.parseToJsonElement(result.body.orEmpty()).jsonObject
            fun field(k: String) = data[k]?.jsonPrimitive?.contentOrNull
            val id = field("video_id") ?: return Outcome.Unknown
            val resource = data["resource"]?.jsonObject ?: return Outcome.Unknown
            if (field("upload_request_id") != d.id || UUID.fromString(id).toString() != id ||
                resource["kind"]?.jsonPrimitive?.content != "VIDEO" || resource["id"]?.jsonPrimitive?.content != id
            ) return Outcome.Unknown
            if (field("status") == "DELETED" || field("state") == "CANCELLED") return Outcome.Removed
            if (d.cancel) {
                val removal = execute(request("videos/"+id).delete().build(), Policy.Desired, end)
                if (removal.status == 204) return Outcome.Removed
                if (removal.status == 202) {
                    val ack = Json.parseToJsonElement(removal.body.orEmpty()).jsonObject
                    if (ack["video_id"]?.jsonPrimitive?.content == id &&
                        ack["status"]?.jsonPrimitive?.content == "DELETED") return Outcome.Removed
                }
                return Outcome.Unknown
            }
            return when (field("state")) {
                "SUCCEEDED" -> Outcome.Published
                "FAILED" -> if (data["cleanup_pending"]?.jsonPrimitive?.booleanOrNull == false) Outcome.Failed else Outcome.Processing
                "UPLOADING", "PROCESSING", "RESERVED" -> Outcome.Processing
                else -> Outcome.Unknown
            }
        }
        return Outcome.Unknown
    }
}
