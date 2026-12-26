# Caption the second shot

**Lesson 3 of 5**　Show “Take two” from three seconds through the end. The V2 title is part of the picture. An independent S1 caption track lets you decide whether to burn text into the output. Choose one method below.

## Type at the playhead

1. Park at **00:00:03:00** and press **Ctrl+Shift+C**.
2. Check **Target caption track**. If empty, use **Add caption track** above the timeline and select **S1**.
3. Type “Take two” in **Captions**. Select **Start at playhead**. Under Duration enter **0 / 02 / 000** for **Min / Sec / Ms**. The last field uses milliseconds.
4. Click **Insert caption**. Click the timeline to leave the text box and play the last three seconds.

![Target track, text, duration and Insert caption controls](/captions-guide.png)

## Alternatively, import a practice file

Undo any manually entered cue first to avoid overlaps. Download the <a :href="withBase('/first-cut.en.srt')" download>English caption</a> or <a :href="withBase('/first-cut.zh.srt')" download>Chinese caption</a>.

1. Choose **File → Import subtitles** and open one file.
2. Choose a destination track. Leave the playhead offset unchecked. The file already includes the three-second start.
3. Check for one cue at **[90, 150)**. This includes frame 90 and excludes frame 150. Confirm the import.

**Checkpoint**　At **00:00:02:29** the caption should still be hidden. Step forward one frame to see it. A six-second start suggests an extra three-second playhead offset. Undo and import again.

Next: [Export and check](./first-export.md). For two languages, see [caption tracks](./captions.md).

<script setup>
import {withBase} from 'vitepress'
</script>
