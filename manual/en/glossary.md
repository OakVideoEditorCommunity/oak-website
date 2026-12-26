# Glossary and UI terms

## From files to a finished program

| English | 中文 | Meaning |
| --- | --- | --- |
| Library | 项目库 | Holds projects. Switching libraries changes the project list. |
| Project | 项目 | Organizes media and sequences for one production. |
| Source media | 素材 | A video, sound file or image that can be used repeatedly. |
| Clip | 片段 | An instance on the timeline. Trimming it leaves the original file intact. |
| Sequence | 序列 | An edit with its own frame rate and dimensions. |
| Track | 轨道 | A row for video (V), audio (A) or captions (S). |

Cut three excerpts from one interview into each of two sequences and you have one source, two sequences and six uses. Keep that source in your backup. See [Libraries and media](./workspace.md).

## Time and editing

| English | 中文 | Meaning |
| --- | --- | --- |
| Playhead | 播放头 | Points to the current frame and sets the split position. |
| In / Out | 入点与出点 | Mark a range for editing or export. |
| Timecode | 时间码 | Hours, minutes, seconds and frames. The last field counts frames. |
| Ripple | 波纹 | Changes length and shifts later material. |
| Roll | 滚动 | Moves a shared edit while preserving combined duration. |
| Slip | 滑移 | Changes the source range inside fixed timeline boundaries. |
| Snapping | 吸附 | Helps align edges while dragging. |

## Effects and delivery

- A **keyframe 关键帧** stores a parameter at an instant. Interpolation determines the change between keys.
- A **proxy 代理** is a working copy of source media. A **render cache 渲染缓存** stores computed frames. See [Playback performance](./performance.md).
- A **cue 字幕条** holds text and its display interval. **Burn-in 烧录** makes captions a permanent part of the picture.
- A **container 容器** such as MP4 packages streams together. An **encoder 编码器** compresses picture or sound into a chosen format. See [Export](./export.md).
