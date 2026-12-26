# Transitions and effect order

## Dissolve between shots

Place two video clips edge to edge on one track. Open **Effect Library → Transitions**. Drag **Cross dissolve** onto their cut or select both and double-click the transition. For a fade from black, drag **Fade** to the leading edge. Play across the edit. If the transition fails, check track locks, gaps and available source frames.

## Compare effect order

Select a shot and double-click two compatible effects in turn. Note the starting order and values in **Inspector**. Pause on a detailed frame. Use the arrows beside one effect to move it and compare the result. Order determines the picture passed to the next effect.

Disable one effect at a time to isolate an unexpected change. Disabling preserves values for comparison. Save a copy before removing an animated effect.

## When an effect is unavailable

Check whether a video, audio or caption clip is selected and choose the corresponding library category. For missing third-party effects, check [safe mode](./trouble.md#startup). For stuttering playback after adding effects, see [Render cache](./performance.md).

## Animate a parameter

1. Select a video clip, double-click a compatible effect in the library and expand it in **Inspector**. A single click selects the library entry.
2. Move inside the clip and pick a continuous parameter that supports animation, such as contrast. Note its starting value and click **Add key**.
3. Advance one second, add another key and change its value. Expand **Keyframes** to check both times and values, then play from the first key.
4. Toggle the effect off to compare the image. The arrows change processing order. Check the effect name before removing it.

See [Keyframes](./titles.md) and [Audio effects](./audio.md).
