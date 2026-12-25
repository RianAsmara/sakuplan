package com.sakuplan.motionsplash

import android.content.Context
import android.provider.Settings
import android.view.LayoutInflater
import androidx.constraintlayout.motion.widget.MotionLayout
import androidx.constraintlayout.motion.widget.TransitionAdapter
import expo.modules.kotlin.AppContext
import expo.modules.kotlin.viewevent.EventDispatcher
import expo.modules.kotlin.views.ExpoView

/** Begins as the picture of the system splash; the motion itself is in res/xml/motion_splash_scene.xml. */
class MotionSplashView(context: Context, appContext: AppContext) : ExpoView(context, appContext) {
  override val shouldUseAndroidLayout: Boolean get() = true

  private val onFinish by EventDispatcher<Map<String, Any>>()
  private val motion = LayoutInflater.from(context).inflate(R.layout.motion_splash, this, false) as MotionLayout
  private var played = false

  init {
    addView(motion)
    motion.setTransitionListener(object : TransitionAdapter() {
      override fun onTransitionCompleted(layout: MotionLayout, currentId: Int) {
        if (currentId == R.id.named) onFinish(emptyMap())
      }
    })
  }

  fun play() {
    if (played) return
    played = true
    val scale = Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f)
    // MotionLayout ignores the system setting that removes animations.
    if (scale == 0f) {
      motion.jumpToState(R.id.named)
      onFinish(emptyMap())
    } else {
      motion.transitionToState(R.id.landed)
    }
  }
}
