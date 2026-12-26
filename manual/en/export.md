# Export and review

## Choose the deliverable

| Deliverable | Command |
| --- | --- |
| Playable movie or audio | File → Export → Sequence… or Ctrl+M |
| Editable timeline for another application | File → Export → Timeline… |
| Separate subtitle file | File → Export → Subtitles… |
| Editable Oak project copy | Ctrl+Shift+S |

## Test a short range first

1. In the sequence, use **I** and **O** to mark a cut with dialogue and captions. Press **Ctrl+M**. Choose a new file with **Browse…** or type an absolute path including the filename.
2. Choose **High quality · H.264** for MP4. Try **Compact · H.264** for review, **Master · ProRes 422** for further production or **Audio only · WAV** for sound.
3. Set **Range** to **In to Out**. If unavailable, check both timeline marks. Verify duration and dimensions under **Output summary** at the lower right.
4. Enable **Export audio** if needed. Choose whether to burn visible captions and click **Export**. Review picture, dialogue sync and subtitle boundaries in another player.

[![Five-second bars in Export sequence, showing H.264, audio, caption controls and the output summary](/export.png)](/export.png)

## Balance quality and size

Choices depend on the encoder. Compare a short section with fast movement and dark gradients at the same dimensions and frame rate.

| Mode | Use |
| --- | --- |
| CRF | Aim for consistent visual quality. Size varies with complexity. |
| CQP | Set the quantizer. Lower values usually retain more detail with the same encoder. |
| Target bitrate | Meet a bitrate requirement in Mbps. |
| Target file size | Aim for an attachment budget in MiB. Actual size can vary. |

For a 100 MiB upload limit, try 90 MiB first. Check the full export’s size, moving objects for blocking and smooth gradients for banding.

## Queue several versions

Switch back to **Entire sequence**. Set up a clean master and click **Add to queue**. Add a captioned version with a different filename. Open **File → Export queue…**, check both destinations and click **Start queue**. Select a job to inspect details.

A job captures a project snapshot when queued. Queue a fresh job to include later changes. On failure, check the error details, directory permissions, filename conflicts and free space. Look for partial files after cancellation.
