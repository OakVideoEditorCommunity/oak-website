# Color and scopes

Two shots can look natural separately and still show a distracting jump in brightness or color at the cut. Learn the displays with a known test pattern before comparing camera angles.

## Read a test pattern

Add color bars as in [lesson one](./start.md). Pause halfway through. Open **Picture** at the lower right of **Program Viewer** and try each view. Return to **Picture** to judge the image itself.

| View | What to look for | Question to ask |
| --- | --- | --- |
| Histogram | Values clustered toward either end | Is most of the picture dark or bright? |
| Waveform | Signal height by horizontal position. Bars form plateaus. | Did the window on the left change more than the face on the right? |
| Vectorscope | Direction and distance from the center | Did saturation jump? Is a neutral area tinted? |

A test pattern deliberately includes bright whites and deep blacks. Check real footage for lost detail in a white shirt or texture in shadows.

## Match two interview shots

1. Find a frame on each side of the edit with the same face and neutral background in similar light. Hide titles temporarily so their lettering does not affect the scopes.
2. Leave the reference shot alone. Select the second clip and expand **OCIO Color Grading (Linear)** in **Inspector**. Note the starting values. Try a small **Offset → Master** adjustment for brightness, then compare tonal separation with **Contrast → Master**.
3. If the neutral background still has a cast, adjust one color channel slightly. Change one value at a time and revisit skin tones. Check both ends of the shot.
4. Toggle the effect to compare, restore titles and play across the cut. Keep the display transform consistent throughout the comparison.

[Open the full workspace to see the grading controls on the right](/editor.png). For changing light within a shot, see [Keyframes](./titles.md).
