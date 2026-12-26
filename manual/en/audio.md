# Routing, mixing and loudness

## Hear a one-sided recording in both ears {#routing}

Listen on headphones and solo the dialogue track with **S**. If the source plays on both sides, check the clip’s **Pan** on the timeline. If the left input is a lapel mic and the right is room sound, decide which input to keep.

1. Right-click the source in **Project** and choose **Audio channels…**. Note the current mapping. This change affects every use of the source.
2. For a mono recording, try **Duplicate mono to stereo**. For a stereo file with only one useful input, choose **Left only** or **Right only**. Use **Swap stereo** to correct reversed channels.
3. In a custom matrix, rows are outputs and columns are inputs. Trace each output back to its source. Select automatic routing to restore the default interpretation.
4. Check two instances of the source in the timeline. Release Solo and listen to the full mix.

## Lower music during speech

[![Context menu on an audio track header](/audio-menu.png)](/audio-menu.png)

1. Put speech on A1 and music on A2. Correct individual loud clips with **Volume**. Click **M** on the track header to mute the entire track temporarily.
2. Right-click A2’s header, choose **Track Audio Effects…** and use **Add** to apply **Ducking**. Select the dialogue track A1 as the sidechain input. Apply the effect to the music you want to lower.
3. Play from two seconds before a line to two seconds after it. Use the effect checkbox to compare. If the background pumps with every breath, check for music leaking into the trigger track.

## Measure loudness for delivery

Open **Sequence → Normalize Loudness…**. For a single clip, select one unlocked audio clip. For the whole program, clear temporary mutes and solos and use **Measure Sequence**.

Match the delivery specification. Example presets include streaming at −14 LUFS, podcast at −16 LUFS, EBU at −23 LUFS and ATSC at −24 LUFS. Loudness describes the perceived level over time. The true peak ceiling limits brief peaks. Check both settings before applying, measure again and listen to the [export](./export.md) on headphones and speakers.
