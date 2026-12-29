package com.configmagic.app

import android.animation.Keyframe
import android.animation.ObjectAnimator
import android.animation.PropertyValuesHolder
import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.SystemClock
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView

/**
 * The dog with its paw on the mouse's device, the cat, the mouse and the ladybug. When the app
 * starts they play one little story, the same as on the desktop, and then stay still; a tap has
 * them play it again. The screen is drawn anew while the story runs (the Hub's answer arrives),
 * so the new picture takes it up where the old one was.
 * With animations turned off in the phone's settings they simply stand there.
 */
class Animals(context: Context) : ViewGroup(context) {
    // where each one stands in a picture of WIDE by HIGH
    private val places = listOf(
        R.drawable.animal_dog to intArrayOf(40, 65, 353, 327),
        R.drawable.animal_cat to intArrayOf(436, 112, 347, 279),
        R.drawable.animal_mouse to intArrayOf(822, 328, 119, 67),
        R.drawable.animal_bug to intArrayOf(974, 328, 60, 68),
    )
    private val animals = places.map { (picture, _) -> ImageView(context).apply { setImageResource(picture); scaleType = ImageView.ScaleType.FIT_CENTER } }
    private val woof = TextView(context).apply {
        setText(R.string.woof)
        setTextColor(INK)
        setTypeface(typeface, Typeface.BOLD)
        gravity = Gravity.CENTER
        val d = resources.displayMetrics.density
        setPadding((10 * d).toInt(), (2 * d).toInt(), (10 * d).toInt(), (2 * d).toInt())
        background = GradientDrawable().apply { setColor(0xffffffff.toInt()); cornerRadius = 100 * d; setStroke((2 * d).toInt(), INK) }
        alpha = 0f
    }

    init {
        importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS
        clipChildren = false
        animals.forEach { addView(it) }
        // the ladybug says how to begin
        animals.last().setOnClickListener { help(context, R.drawable.animal_bug) }
        addView(woof)
        setOnClickListener { started = 0; play() }
    }

    private fun scale() = minOf(measuredWidth.toFloat() / WIDE, 160 * resources.displayMetrics.density / HIGH)

    override fun onMeasure(widthSpec: Int, heightSpec: Int) {
        val width = MeasureSpec.getSize(widthSpec)
        setMeasuredDimension(width, 0)
        val s = scale()
        animals.forEachIndexed { i, v ->
            val (_, _, w, h) = places[i].second
            v.measure(MeasureSpec.makeMeasureSpec((w * s).toInt(), MeasureSpec.EXACTLY), MeasureSpec.makeMeasureSpec((h * s).toInt(), MeasureSpec.EXACTLY))
        }
        woof.measure(MeasureSpec.UNSPECIFIED, MeasureSpec.UNSPECIFIED)
        setMeasuredDimension(width, (HIGH * s).toInt())
    }

    override fun onLayout(changed: Boolean, l: Int, t: Int, r: Int, b: Int) {
        val s = scale()
        val left = (measuredWidth - WIDE * s) / 2
        animals.forEachIndexed { i, v ->
            val (x, y) = places[i].second
            val at = (left + x * s).toInt()
            v.layout(at, (y * s).toInt(), at + v.measuredWidth, (y * s).toInt() + v.measuredHeight)
        }
        val at = (left + 300 * s).toInt()
        woof.layout(at, 0, at + woof.measuredWidth, woof.measuredHeight)
        if (!playing) {
            playing = true
            post { play() }
        }
    }

    private var playing = false // this picture has taken up the story
    private val running = mutableListOf<ValueAnimator>()

    private fun play() {
        if (started == 0L) started = SystemClock.uptimeMillis()
        running.forEach { it.cancel() }
        running.clear()
        val (dog, cat, mouse, bug) = animals
        // moves are fractions of each one's own size: time, across, down
        move(mouse, 800, 2800, listOf(f(0f), f(.08f, -.05f), f(.3f, .38f), f(.4f, .33f), f(.58f, .33f), f(.66f, .36f), f(.9f, -.04f), f(1f)))
        move(bug, 2000, 4500, listOf(f(0f), f(.24f, -.32f, -.61f), f(.42f, -1.04f, -.86f), f(.56f, -1.18f, -.39f), f(.72f, -.54f, -.68f), f(.9f, .03f, .03f), f(1f)))
        move(cat, 5000, 2200, listOf(f(0f), f(.22f, -.03f, .02f), f(.42f, .06f, -.06f), f(.6f, .09f, .09f), f(.88f, -.01f, -.02f), f(1f)))
        move(dog, 6800, 1600, listOf(f(0f), f(.36f, 0f, -.03f), f(.58f), f(.78f, 0f, -.02f), f(1f)))
        from(ObjectAnimator.ofFloat(woof, View.ALPHA, 0f, 1f, 1f, 1f, 1f, 0f), 7000, 3000)
    }

    private fun f(time: Float, x: Float = 0f, y: Float = 0f) = Triple(time, x, y)

    private fun move(v: View, after: Long, lasting: Long, steps: List<Triple<Float, Float, Float>>) {
        val x = steps.map { Keyframe.ofFloat(it.first, it.second * v.width) }.toTypedArray()
        val y = steps.map { Keyframe.ofFloat(it.first, it.third * v.height) }.toTypedArray()
        ObjectAnimator.ofPropertyValuesHolder(v, PropertyValuesHolder.ofKeyframe(View.TRANSLATION_X, *x), PropertyValuesHolder.ofKeyframe(View.TRANSLATION_Y, *y))
            .let { from(it, after, lasting) }
    }

    /** Starts one move at its time in the story, which may already be under way or over. */
    private fun from(move: ValueAnimator, after: Long, lasting: Long) {
        val gone = SystemClock.uptimeMillis() - started
        if (gone >= after + lasting) return
        move.duration = lasting
        move.startDelay = maxOf(0, after - gone)
        move.start()
        if (gone > after) move.currentPlayTime = gone - after
        running += move
    }

    private companion object {
        const val WIDE = 1040
        const val HIGH = 400
        const val INK = 0xff0d2b1a.toInt()
        var started = 0L // when the story began, once each time the app is started
    }
}
