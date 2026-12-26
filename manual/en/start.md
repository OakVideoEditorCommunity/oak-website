# Getting started: create a project

**Lesson 1 of 5**　Build a five-second test film from scratch. Add a title, make a cut at three seconds and burn a caption into an MP4. The first four lessons use built-in tools. The last uses your own footage.

Examples use **Oak 0.6** with the English interface and default Linux shortcuts. The 0.5 series looks different. No camera, plug-ins or AI account are required.

## Choose a library

1. In Project Manager choose **Use default library** on the left to work locally.
2. Click **New Project…** at the top right. If you’re already editing, save the current project and press **Ctrl+N**.
3. Name the project **First Cut** and keep **Sequence 1** as its initial sequence. A project can have several sequences. You’ll use one here.

[![Default library and New Project button in Project Manager](/library.png)](/library.png)

## Set the frame size and rate

| Field | Setting | Why |
|---|---|---|
| Resolution preset | 1920 × 1080 (Full HD) | Landscape 16:9 |
| Frame rate preset | 30 fps | Exactly 30 frames per second |
| FPS numerator / denominator | 30 / 1 | Rules out an accidental 29.97 fps setting |
| Interlaced | Off | Full progressive frames |

Confirm the dialog. **Sequence 1** should appear at the bottom. Reopen hidden panels from **Window**.

## Put bars on V1

1. Choose **Tools → Add → Color Bars**. Open a sequence first if unavailable.
2. Enter **0** for Start frame and **150** for Frames. Select **V1** under Timeline. The default **Add Video Track** creates another track.
3. Click **OK** and select the clip on V1. Look for **Color Bars → Standard** in **Inspector**.

[![Color Bars in Tools → Add](/tools.png)](/tools.png)

![Start frame 0, 150 frames, destination V1](/bars-guide.png)

## Check your first shot

Press **Home** to return to the start. Press Space to play and again to pause. Look at **Program Viewer** in the middle. **Source Viewer** on the left is for source footage and can be empty here.

[![Desktop showing bars and the five-second clip](/editor.png)](/editor.png)

**Checkpoint**　One clip spans zero to five seconds. At 30 frames per second, 150 frames last five seconds. The bars are silent. Press **Ctrl+S** to save.

If the duration differs, check the [sequence frame rate](./sequences.md). Next: [Title and split the clip](./assemble.md).
