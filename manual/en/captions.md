# Caption tracks and styles

## Enter two languages

1. Use **Sequence → Caption tracks** or **Add caption track** on the timeline. Create one track for Chinese and one for English, with language tags such as zh-CN and en.
2. Open **Window → Captions** and choose the target track. Park at the first spoken word, press **Ctrl+Shift+C**, enter text and duration, then confirm.
3. Select the cue to revise it. Apply the update before selecting another row. Drag the body to move it or the edges to trim. The end frame is exclusive.
4. Preview each language using the visibility controls. Lock finished tracks. For a bilingual picture, position one at the top and the other at the bottom in Inspector, then check long lines for collisions.

## Style a track and revise one cue

Set the common style on the track, then select an individual cue for an exception. Test the longest two-line passage against safe margins. If a lower third collides with a cue, reposition just that cue. Check that the next line retains the track style.

Step through cues with **Alt+Up / Down**. When copying to a translation track, use **Ctrl+Alt+V** to keep original times. Check that the destination is unlocked and clear before replacing the text. See [Transcription and import](./speech.md) to create tracks from recordings or files.

## Import and deliver

For a UTF-8 SRT timed to the whole program, import from sequence origin. For one timed to an individual clip, park at its start and use the playhead offset. Check the proposed tracks for overlapping cues before confirming.

- **Sidecar files** — Choose **File → Export → Subtitles…**. Try SRT for broad compatibility or WebVTT for web playback. Check characters, first cue timing and line breaks.
- **Permanent captions** — Hide unwanted languages and select **Burn visible captions** in sequence export. Clear it for a clean master.

::: warning After ripple edits
Captions keep absolute sequence times. If you cut two seconds from the head, select the affected cues and move them two seconds earlier. Check the first and last lines again.
:::
