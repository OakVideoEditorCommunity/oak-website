# Trim, retime and sync

Decide whether downstream shots may move and whether the selected clip must keep its position. Compare the tools in a practice copy, undoing each experiment before the next.

## Choose a trim tool

| Goal | Tool | What stays fixed |
|---|---|---|
| Adjust one edge | V Pointer | Other clips’ positions |
| Shorten speech and bring later material forward | B Ripple | Relative order of later shots |
| Shift a shared cut | N Rolling | Combined duration |
| Use another part of a take in a fixed slot | Y Slip | Timeline position and duration |
| Move a shot while adjusting neighboring edges | U Slide | Middle shot’s source range and length |

## Delay a reaction by six frames

On V1, shot A shows a speaker and adjacent shot B shows the listener. Delay the reaction while preserving overall timing.

1. Find the cut with Up or Down and note its position. Six frames at 30 fps equal 0.2 seconds.
2. Press **N** and drag the cut right. Zoom in to see individual frames. Toggle snapping with **S** if it interferes.
3. Check that A gains frames, B loses the same amount at its head and the end of B stays fixed. If the cut stops moving, check whether A has run out of source frames.
4. Restore the pointer with **V** and play through the join. Verify what happened to linked audio.

## Change speed

Select a clip with timeline focus and press **Ctrl+R** or choose **Edit → Speed**. Enter **2** or **200%** for double speed and **0.5** or **50%** for half speed. Include the percent sign when entering percentages. Check the tail, neighboring shots and sound after confirming.

## Diagnose sync errors

Locate a slate or a visible consonant. A constant offset suggests that one side was moved after unlinking with **Ctrl+L**. A growing offset suggests a rate or speed mismatch. Relinking alone cannot realign material that has already moved.

After picture edits, recheck [caption timing](./speech.md#sync).
