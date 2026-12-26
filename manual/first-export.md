# 导出并检查成片

**练习 4 / 5**　制作能独立播放的 MP4。先保存可编辑的项目，以后改字时还能回到时间线。

## 导出五秒测试片

1. 按 **Ctrl+S**。确认当前序列为 **Sequence 1**，V1、V2 和 S1 都可见。
2. 按 **Ctrl+M**，或使用 **File → Export → Sequence…**。点 **Browse…**，选择可写目录，将文件命名为 **first-cut.mp4**。
3. 预设选 **High quality · H.264**，格式确认是 **H.264 (MP4)**，**Range** 选 **Entire sequence**。
4. 勾选 **Burn visible captions**。这次没有录音，可关闭 **Export audio**。
5. 在 **Output summary** 核对 1920 × 1080、30 fps、00:00:05:00。点 **Export** 并等待完成。

[![导出窗口左侧是设置，右侧是预览和输出摘要](/export.png)](/export.png)

## 在其他播放器里检查

只把 MP4 复制到空文件夹后播放，防止播放器自动加载同名字幕，影响检查。

| 位置 | 预期画面 |
|---|---|
| 0 秒 | 只有彩条 |
| 1 秒 | 彩条上有 First Cut |
| 2.5 秒 | 标题消失 |
| 3 秒 | 第二段开始，出现字幕 |
| 5 秒 | 视频结束 |

**再做一份无字幕版**　文件名改成 **first-cut-clean.mp4**，取消 **Burn visible captions** 后导出。V2 标题仍在。想连标题也去掉，还要隐藏 V2，导出后记得恢复。

下一步：[用自己的素材剪短片](./first-story.md)。多版本交付可使用[导出队列](./export.md)。
