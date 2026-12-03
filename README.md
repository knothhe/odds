# odds

macOS 菜单栏小工具集合，使用 Go 和 [MyGo](https://github.com/egoist/mygo) 原生 UI 构建。

支持 macOS 13+ / Apple Silicon，从 [GitHub Releases](https://github.com/knothhe/odds/releases) 下载。

odds 未经 Apple 公证。将 `odds.app` 拖入「应用程序」后首次打开会提示无法验证开发者：点「完成」，再到「系统设置 → 隐私与安全性」底部点「仍要打开」。也可在终端执行 `xattr -dr com.apple.quarantine /Applications/odds.app` 后再打开。之后的自动更新不再提示。

## 鼠标居中

| 动作 | 默认快捷键 |
| --- | --- |
| 移到当前屏幕中央 | ⌃⇧⌘C |
| 移到下一块屏幕中央 | ⌃⇧⌘N |
| 高亮鼠标位置 | 无 |

可在设置中修改快捷键、关闭或调整高亮效果，无需辅助功能权限。

“当前屏幕”按前台应用的活动窗口确定，与鼠标位置无关；窗口跨屏时选择占用面积最大的屏幕，没有可用窗口时回退主屏幕。“下一块屏幕”仍从鼠标所在屏幕开始切换。

## 全球时钟

macOS 14+ 桌面与通知中心小组件，显示多个城市的当前时间、日期和与本地的时差。右键桌面 →「编辑小组件」→ 搜索 odds 添加。城市在 odds 设置的「全球时钟」中添加、排序和移除，保存后小组件立即更新；小、中、大三种尺寸按顺序显示前 2、4、6 个，默认为本地、纽约、伦敦、东京。小组件文案跟随系统语言。

## 通用

界面支持 English 与简体中文，默认跟随系统，无法匹配的语言回退英文。通用设置中可手动选择语言。正式版的手动安装和自动更新共用同一 DMG。

## 开发

需要 Go 1.27.4+（`GOTOOLCHAIN=auto` 可自动下载），代码位于 `source/`；小组件位于 `widgets/`（SwiftUI / WidgetKit），打包需要 Xcode 16+。构建 Dev 图标使用 Python 3.11+。

```sh
make setup                              # 首次准备构建工具
make signing-list                       # 查看可用签名身份
make signing-config IDENTITY="证书的SHA1" # 配置本机 Dev 签名
make install                            # 构建并安装到 ~/Applications/odds Dev.app
make preview                            # 使用临时配置预览
make check                              # 运行测试与原生 UI 检查
make uninstall                          # 卸载 Dev 应用，保留数据
```

Dev 与正式版的应用和数据相互隔离。预览不注册全局快捷键或更改登录项，鼠标动作仍会真实执行。

- [构建与发布](docs/build-release.md)：签名、打包、自动更新与 Homebrew 分发。
- [验收说明](docs/verification.md)：原生窗口与发布后检查。
- [界面设计](design/README.md)：设计画板与界面改动流程。
