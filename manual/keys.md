# 快捷键速查与自定义

## Linux 默认键位

| 操作 | Linux 默认键位 |
| --- | --- |
| 新项目 / 新序列 / 导入 | Ctrl+N / Ctrl+Shift+N / Ctrl+I |
| 保存 / 另存副本 / 导出序列 | Ctrl+S / Ctrl+Shift+S / Ctrl+M |
| 播放暂停 / 反向、停止、正向 | 空格 / J、K、L |
| 上一帧、下一帧 / 上一个、下一个切点 | 左、右 / 上、下 |
| 标记入点、出点 / 清除 / 区间播放 | I、O / G / Shift+空格 |
| 指针 / 剃刀 / 在播放头处分割 | V / C / Ctrl+K |
| 切换吸附 / 标记 / 显示完整时间线 | S / M / 反斜杠 |
| 撤销 / 重做 / 搜索命令 | Ctrl+Z / Ctrl+Shift+Z / 斜杠 |
| 插入 / 覆盖 | 逗号 / 句号 |
| 波纹 / 滚动 / 滑移 | B / N / Y |
| 删除 / 波纹删除 | Delete / Shift+Delete |
| 切换链接 / 添加关键帧 | Ctrl+L / Alt+K |
| 添加字幕轨 / 添加字幕条 | Ctrl+Alt+C / Ctrl+Shift+C |
| 上一条 / 下一条字幕 | Alt+上 / Alt+下 |

## 改一个键位

[![键盘设置中的搜索、绑定与预设](/keys-guide.png)](/keys-guide.png)

1. 打开 **View → Preferences → Keyboard**，用 **Export** 保存原配置。搜索命令，例如 Split at Playhead。
2. 点当前绑定，按新的组合键。按 **Esc** 取消录制。若有冲突，核对原命令是否还需要该按键。
3. 点 **Apply**，回到时间线，选一个测试片段，移动播放头并试按新键。用撤销恢复测试前的剪辑。

## 切换预设或恢复

可选 Premiere Pro 预设，或用 **Import Resolve** 读取 Resolve 导出的 .txt 文件。用 **Import** 载入之前导出的配置。**Reset Selected** 只恢复所选命令，**Reset All** 影响全部键位。切换后重新核对常用操作。

按键只输入文字时，先退出搜索框或标题编辑框，单击时间线后再试。轨道头的 S 是独听按钮，时间线快捷键 S 控制吸附。
