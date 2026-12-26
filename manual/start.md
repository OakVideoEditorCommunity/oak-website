# 入门指南：创建第一个项目

**练习 1 / 5**　从空项目做一支五秒测试片。你会叠加标题，在第 3 秒切开画面，再把字幕压入 MP4。前四课只用内置工具，最后一课换成自己的素材。

本指南使用 **Oak 0.6** 的英文界面和 Linux 默认键位。0.5 系列界面有所不同。无需相机、插件或 AI 账号。

## 选择项目库

1. 在项目管理器左侧选 **Use default library**，把练习放在本机。
2. 点击右上角的 **New Project…**。已进入编辑器时，先保存当前工作，再按 **Ctrl+N**。
3. 输入项目名 **First Cut**，保留初始序列 **Sequence 1**。一个项目可以有多条序列，这次只用一条。

[![项目管理器左侧的默认库和右上角的新建项目按钮](/library.png)](/library.png)

## 设定画面和帧率

| 新项目设置 | 选择 | 作用 |
|---|---|---|
| Resolution preset | 1920 × 1080 (Full HD) | 横向 16:9 画面 |
| Frame rate preset | 30 fps | 每秒正好 30 帧 |
| FPS numerator / denominator | 30 / 1 | 排除误选 29.97 fps |
| Interlaced | 不勾选 | 使用逐行画面 |

确认后，底部应出现 **Sequence 1**。若某个面板关闭了，从 **Window** 菜单打开它。

## 在 V1 上放彩条

1. 选择 **Tools → Add → Color Bars**。如果不可用，先打开序列。
2. **Start frame** 填 **0**，**Frames** 填 **150**，**Timeline** 选 **V1**。保留默认的 **Add Video Track** 会新建一条轨道。
3. 点击 **OK**，再单击 V1 上的片段。右侧 **Inspector** 应显示 **Color Bars → Standard**。

[![在 Tools 的 Add 子菜单中选择 Color Bars](/tools.png)](/tools.png)

![起始帧 0，长度 150，目标轨 V1](/bars-guide.png)

## 检查第一段画面

按 **Home** 回到开头，按空格播放，再按一次暂停。看中间的 **Program Viewer**。左侧 **Source Viewer** 预览源素材，此时空白很正常。

[![彩条和下方五秒片段的桌面截图](/editor.png)](/editor.png)

**检查点**　V1 上应有一个片段，起点为零，终点对齐 5 秒。150 帧除以每秒 30 帧，正好是 5 秒。彩条本身没有声音。按 **Ctrl+S** 保存。

时长不对时先检查[序列帧率](./sequences.md)。下一步：[叠加标题与分割画面](./assemble.md)。
