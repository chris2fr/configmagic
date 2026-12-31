package com.configmagic.app

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.ColorFilter
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PixelFormat
import android.graphics.RectF
import android.graphics.Typeface
import android.graphics.drawable.Drawable
import androidx.core.graphics.ColorUtils

/**
 * A project's mark, as the web pages draw it: a repository in the project's own colour, with its
 * first letter or, when it has one, its logo. [color] is the one the project chose, "#rrggbb",
 * else its name gives one; [logo] is a data: address.
 */
class ProjectIcon(name: String, color: String, logo: String, private val width: Int, private val height: Int, private val night: Boolean = false) : Drawable() {
    private val fill: Int
    private val ink: Int
    private val letter = if (name.isEmpty()) "?" else String(Character.toChars(name.codePointAt(0))).uppercase()
    private val picture: Bitmap? = picture(logo) // Android reads no SVG: such a logo leaves the letter
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)

    init {
        if (color.matches(Regex("#[0-9a-f]{6}"))) {
            fill = Color.parseColor(color)
            ink = if (Color.red(fill) * 299 + Color.green(fill) * 587 + Color.blue(fill) * 114 > 150000) 0xFF1C1C1C.toInt() else Color.WHITE
        } else {
            fill = ColorUtils.HSLToColor(floatArrayOf(hue(name).toFloat(), 0.5f, 0.42f))
            ink = Color.WHITE
        }
    }

    override fun draw(canvas: Canvas) {
        val w = bounds.width().toFloat()
        val h = bounds.height().toFloat()
        val line = w / 20
        val lid = h / 4
        canvas.save()
        canvas.translate(bounds.left.toFloat(), bounds.top.toFloat())
        val body = Path().apply {
            arcTo(RectF(line, line, w - line, lid), 180f, 180f, true)
            lineTo(w - line, h - lid)
            arcTo(RectF(line, h - lid, w - line, h - line), 0f, 180f)
            close()
        }
        paint.style = Paint.Style.FILL
        paint.color = fill
        canvas.drawPath(body, paint)
        // the whole top face, a little lighter, so that it reads as a solid
        paint.color = 0x4DFFFFFF
        canvas.drawOval(RectF(line, line, w - line, lid), paint)
        paint.style = Paint.Style.STROKE
        paint.strokeWidth = line
        paint.color = if (night) 0xFFD3D7DF.toInt() else 0xFF4B515C.toInt()
        canvas.drawPath(body, paint)
        paint.color = 0x99FFFFFF.toInt()
        canvas.drawArc(RectF(line, line, w - line, lid), 0f, 180f, false, paint)
        paint.style = Paint.Style.FILL
        if (picture != null) {
            val plate = RectF(w * 0.16f, h * 0.32f, w * 0.84f, h * 0.86f)
            paint.color = Color.WHITE
            canvas.drawRoundRect(plate, line * 2, line * 2, paint)
            plate.inset(line, line)
            val scale = minOf(plate.width() / picture.width, plate.height() / picture.height)
            val x = plate.centerX() - picture.width * scale / 2
            val y = plate.centerY() - picture.height * scale / 2
            paint.isFilterBitmap = true
            canvas.drawBitmap(picture, null, RectF(x, y, x + picture.width * scale, y + picture.height * scale), paint)
        } else {
            paint.color = ink
            paint.textSize = h * 0.46f
            paint.textAlign = Paint.Align.CENTER
            paint.typeface = Typeface.DEFAULT_BOLD
            canvas.drawText(letter, w / 2, h * 0.76f, paint)
        }
        canvas.restore()
    }

    override fun getIntrinsicWidth() = width
    override fun getIntrinsicHeight() = height
    override fun setAlpha(alpha: Int) { paint.alpha = alpha }
    override fun setColorFilter(filter: ColorFilter?) { paint.colorFilter = filter }
    @Deprecated("Deprecated in Java")
    override fun getOpacity() = PixelFormat.TRANSLUCENT

    companion object {
        /** The hue a name always gets, the same as the web pages give it. */
        fun hue(name: String): Int {
            var hue = 0
            var i = 0
            while (i < name.length) {
                val c = name.codePointAt(i)
                hue = (hue * 31 + c) % 360
                i += Character.charCount(c)
            }
            return hue
        }

        private fun picture(address: String): Bitmap? {
            if (!address.startsWith("data:image/")) return null
            return try {
                val bytes = android.util.Base64.decode(address.substringAfter("base64,", ""), android.util.Base64.DEFAULT)
                BitmapFactory.decodeByteArray(bytes, 0, bytes.size)
            } catch (e: IllegalArgumentException) {
                null
            }
        }
    }
}
