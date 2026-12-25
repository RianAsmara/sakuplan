package com.sakuplan.motionsplash

import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition

class MotionSplashModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("MotionSplash")

    View(MotionSplashView::class) {
      Events("onFinish")
      Prop("playing") { view, playing: Boolean -> if (playing) view.play() }
    }
  }
}
