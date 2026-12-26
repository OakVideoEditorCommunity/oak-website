# Titles and keyframes

A title is a video clip. Use one for a speaker’s name, a chapter card or opening credits. For dialogue that viewers can switch between languages, see [Caption tracks and styles](./captions.md).

## Show a name for three seconds

1. Put the interview on V1 and check that V2 is clear. If a cutaway already occupies V2, click **Add Video Track** and place the title above the cutaway.
2. Click **Add text clip**. Enter the speaker’s name and role. In a 30 fps sequence, enter 30 for the start frame and 90 for the duration in frames. Choose the destination video track.
3. Check frames 29, 30, 119 and 120 in Program Viewer. The title should appear only at the middle two checkpoints. If it never appears, check the track’s **V** button and look for opaque layers above it.
4. Check readability against the brightest and darkest frames. If a second line covers a face, shorten the role before adjusting the layout.

[![Text clip settings for content, track and frame count](/text-guide.png)](/text-guide.png)

## Animate the background over one second

Select the underlying video. Expand an animatable continuous control such as contrast in **Inspector**. Move to the title’s first frame, note the original value and click **Add key**. Advance one second, add a second key and change its value slightly. Expand **Keyframes**, verify both positions and pause halfway through to check the transition.

To restore the original picture, add a key with the original value one frame before the title ends. To delay the return until the last moment, repeat the second value shortly before that final key.

## Record and correct keys

- **Alt+K** looks for the control under the pointer, the focused control or the last edited parameter. If a chooser opens, verify both effect and parameter.
- New keys default to linear interpolation. Recording again at the same instant updates that key and preserves its interpolation. Move the playhead before adding a distinct key.
- Check that the target clip is selected, its track is unlocked and the playhead is inside it. The first frame of the next clip is outside this one.
