# Projects and media

## Choose where to work

[![Project Manager with the default library, Open project copy and New Project controls](/library.png)](/library.png)

- **Use default library** opens your local collection. Select a project and click **Open** to resume. To try a different cut, choose **Duplicate in this library** first.
- **Open library…** selects an existing library. Each library can hold several projects, each with multiple sequences.
- **Open project copy…** opens a separate copy. Press **Ctrl+S** to save or **Ctrl+Shift+S** to save a copy. Library projects support autosave. Confirm the save before handing off.

Back up camera originals, recordings, graphics and fonts along with your project. Reopen a copy at the destination and check important clips before moving the originals.

## Import two shots

1. In the workspace press **Ctrl+I** and select two videos with sound. Find them in **Project**.
2. Preview a shot in **Source Viewer**. Drag the first shot onto the start of **V1**, then place the second against its end. Enable **Snapping** to align the edges.
3. Click the ruler near the cut and check the order in **Program Viewer**. If a black frame appears, zoom in and check for a gap.
4. Reopen missing panels from **Window**. Select a timeline clip before looking for its settings in **Inspector**.

## Improve playback with proxies

Select the video and use the proxy generation button. Once complete, enable the proxy on that item and check **Tools → Use Proxy Media**. The global switch controls use of existing proxies. Disable it to check fine detail and titles against the originals before delivery.

## Find projects after an upgrade

The default Linux library is at `~/.local/share/oak/library.db` unless XDG_DATA_HOME points elsewhere. Older and newer libraries may have independent histories. Back up both, inspect each in Project Manager and use project copies to move the versions you need. Avoid overwriting a database.
