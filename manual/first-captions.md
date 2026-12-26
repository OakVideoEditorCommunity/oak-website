# 给第二段加字幕

**练习 3 / 5**　让“第二段”从第 3 秒显示到片尾。V2 上的标题是画面元素，这次用独立的 S1 字幕轨，交付时可以决定是否压入画面。下面两种方法任选一种。

## 在播放头处输入

1. 把播放头放在切点 **00:00:03:00**，按 **Ctrl+Shift+C**。
2. 查看 **Target caption track**。若没有轨道，点时间线上的 **Add caption track**，选择 **S1**。
3. 在 **Captions** 输入“第二段”。选择 **Start at playhead**，将 **Duration** 下的 **Min / Sec / Ms** 分别填为 **0 / 02 / 000**。这里最后一格用毫秒。
4. 点击 **Insert caption**。点击时间线离开文本框，再播放最后三秒。

![字幕目标轨、文字、持续时间和插入按钮](/captions-guide.png)

## 也可以导入练习文件

若已手动录入，先撤销该条以免重叠。下载 <a :href="withBase('/first-cut.zh.srt')" download>中文字幕</a> 或 <a :href="withBase('/first-cut.en.srt')" download>英文字幕</a>。

1. 选择 **File → Import subtitles**，一次打开一个文件。
2. 选择目标轨，保持播放头偏移未勾选。文件已经包含 3 秒的起始时间。
3. 预览应显示一条 **[90, 150)**，即第 90 帧开始、第 150 帧不再显示。确认导入。

**检查点**　在 **00:00:02:29** 尚无字幕，前进一步出现。若从第 6 秒才开始，可能额外加了 3 秒播放头偏移。撤销后重新导入。

下一步：[导出并检查成片](./first-export.md)。需要双语字幕时，请看[管理字幕轨](./captions.md)。

<script setup>
import {withBase} from 'vitepress'
</script>
