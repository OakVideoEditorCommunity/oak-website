# Transcription and import

Start with transcription if you only have audio. Import an existing subtitle file to preserve reviewed line breaks. Both workflows are easier once the picture edit is stable.

## Transcribe an interview

1. Download a Whisper model in settings or select a local model file. The initial download needs a connection. Local transcription works without a chat service.
2. Open **Captions → Speech transcription…**. To locate a quote in an interview, choose the original source with sound. To caption the edited program, use the sequence mix. Listen first to check that dialogue is audible.
3. Select a known language explicitly. An opening with music alone can make automatic detection difficult. Click **Transcribe** and wait for results.
4. Search for names, places, numbers and technical terms. Listen at the indicated times. Click **Generate caption track** and revise punctuation and breaks in the [Captions panel](./captions.md). Check the silence before the first word and the end of the final line.

## Import a subtitle file

Open **File → Import Subtitles** and choose SRT, VTT or ASS. If characters appear garbled, save a copy as UTF-8 in a text editor first. Review start and end times and the proposed tracks. Overlapping cues may occupy additional tracks.

- For program time, import from sequence origin.
- For time measured from the start of a source, park where source zero falls in the sequence and enable the playhead offset. Account for any material trimmed from the head.

Try the sample from [lesson three](./first-captions.md) in a longer sequence. The original cue runs from seconds 3 to 5. Adding a playhead offset of 10 seconds should make it appear at 13 seconds and disappear at 15.

## Diagnose timing errors {#sync}

| Symptom | Correction |
| --- | --- |
| Everything is two seconds late | Move the affected cues two seconds earlier. Check for a duplicate offset. |
| Timing jumps at one edit | Look for a ripple edit there. Adjust only the later cues. |
| Gradual drift | Compare source versions, durations and retimed sections. Align each section separately. |
| One cue is off | Drag its body to move it or one edge to correct a boundary. |

Check a line near the beginning, middle and end before [exporting subtitles](./captions.md).
