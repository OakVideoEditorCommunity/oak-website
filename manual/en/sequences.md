# Sequence format and timecode

A sequence defines the canvas and time scale of a timeline. Start with delivery requirements. For example, a 25 fps interview with occasional 50 fps cutaways should use a 25 fps master if that is the requested delivery rate.

## Match a source

1. Import representative footage from the main camera. Avoid using a logo with unusual dimensions as the reference.
2. Press **Ctrl+Shift+N** and give the sequence a descriptive name such as Interview-wide.
3. Under **Match project media**, choose that recording. Verify width, height, rate and interlacing before creating the sequence.
4. Place the first clip and check framing and cadence. Create another sequence for a different aspect ratio to preserve the original cut.

On an empty timeline with no sequence, enable **Match source resolution and frame rate** and drop in video. This path uses the first video. Audio alone or leaving the option off gives 1920 × 1080 at 30 fps.

## Set the format manually

For a full HD landscape frame use 1920 × 1080. For portrait, try 1080 × 1920. Swapping dimensions leaves reframing up to you. Check faces and captions shot by shot. Turn **Interlaced** on only for an interlaced deliverable.

| Rate | Numerator | Denominator | Note |
|---|---|---|---|
| 24 | 24 | 1 | 24 frames per second |
| 25 | 25 | 1 | 100 frames span four seconds |
| About 29.97 | 30000 | 1001 | Avoid rounding to 30 |
| 30 | 30 | 1 | Used in the lessons |

## Convert frames to caption times

At 30 fps, **00:00:02:15** means two seconds plus 15 frames, or 2.5 seconds. Enter 0 minutes, 2 seconds and 500 milliseconds in the caption fields. Enter 75 in a frame count field.

**Position and length**: a 60-frame clip starting at frame 15 includes frame 74. Frame 75 is the next position. Step back one frame if the viewer is empty at the end. With fractional rates, convert absolute times using the exact rate to avoid accumulating rounding errors.

See [timeline edits](./edit.md) and [subtitle offsets](./speech.md#sync).
