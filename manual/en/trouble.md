# Troubleshooting and recovery

## Startup or plug-in scan failure {#startup}

1. Note the last plug-in shown and any recent installations. On Linux run `oak-editor --safe-mode` in a terminal to skip OpenFX for this launch. The alias is `--no-ofx`. On other platforms append the same flag to the Oak executable.
2. If the editor opens, check basic playback in an empty project. Keep the original project intact while plug-ins are missing. Check recent plug-in updates, restart normally and test a project copy.
3. For a crash while rendering a specific effect, try `--ofx-worker`. This isolates rendering. Discovery and instantiation still run inside the editor.

## Recover an interrupted edit

If a recovery prompt appears on restart, verify the project and time. Save the recovered edit as a separate copy before checking recent cuts, captions and audio. If the project is missing, confirm the current library in Project Manager and check [older library locations](./workspace.md). Back up libraries and source media before migrating.

## Check by symptom

| Symptom | First checks |
| --- | --- |
| Black program image | Park inside a clip. Check V, opaque upper layers and gaps. Switch back to Picture. |
| Missing panel | Reopen it in Window or use Reset default layout to restore the workspace. |
| Clip will not move | Check L, linked clips, destination track and placement. Select only cues for group caption moves. |
| No sound | Listen in Source Viewer, check M and S on all tracks, then inspect [routing](./audio.md). |
| Short export | Check Range, choose Entire sequence for full delivery and add a fresh [queue job](./export.md). |

## Report a reproducible issue

Record the Oak version, OS, steps, expected behavior and actual result. Try to reproduce with built-in color bars. Default log folders are listed below.

- Linux　`~/.local/state/oak/logs`
- Windows　`%LOCALAPPDATA%\Oak\Logs`
- macOS　`~/Library/Logs/Oak`

Share only the relevant excerpt. Remove personal paths, credentials and confidential media names first.
