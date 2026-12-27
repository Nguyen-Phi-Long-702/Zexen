package com.philong.zexen

import android.app.Application
import dagger.hilt.android.HiltAndroidApp

@HiltAndroidApp
class ZexenApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        val leftovers = cacheDir.listFiles { file -> file.name.startsWith("export-") && file.isDirectory }
        if (!leftovers.isNullOrEmpty()) {
            kotlin.concurrent.thread { leftovers.forEach { it.deleteRecursively() } }
        }
    }
}
