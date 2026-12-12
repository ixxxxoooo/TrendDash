<div align="center">

<img src="docs/images/icon.png" width="96" alt="TrendDash" />

# TrendDash

**原生 macOS 菜单栏行情监控：A 股、期货、贵金属、全球指数**

菜单栏常驻 · Popover 速览 · 主窗口深度查看 · 悬浮迷你窗 · 多数据源高可用自动切换

[![CI](https://github.com/ixxxxoooo/TrendDash/actions/workflows/ci.yml/badge.svg)](https://github.com/ixxxxoooo/TrendDash/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ixxxxoooo/TrendDash)](https://github.com/ixxxxoooo/TrendDash/releases/latest)
![Platform](https://img.shields.io/badge/macOS-13%2B-blue)
![Go](https://img.shields.io/badge/Go-MyGO%20原生%20UI-00ADD8)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

</div>

![主窗口](docs/images/main.png)

## 功能特性

- **四种形态**：菜单栏标题（指定某一只或多只轮播，也可仅显示图标）、Popover 速览、主窗口（分时 / 日 K / 周 K / 月 K + 成交量 + 五档）、可拖动的悬浮迷你窗（胶囊 / 列表 / 卡片，列表点击展开分时、双击打开主窗口，分类面板一键切换内容）。
- **覆盖品种**：A 股 / ETF / 指数（沪深北，识别创业板与科创板）、国内外期货、贵金属（纽约金、伦敦金、纽约银、伦敦银、现货黄金）、全球指数（道琼斯、纳斯达克、标普 500、日经 225、KOSPI 等）。
- **K 线**：蜡烛图 + MA5/10/20 + 成交量，悬停十字光标显示开高低收；约 600 根历史，拖动 / 横向滑动向前翻看，⌘ + 滚轮 / 双指捏合缩放，双击回到最新。
- **摸鱼模式**（⌥⌘M）：涨跌色降为低饱和灰调、关闭价格闪色；红涨绿跌的方向习惯不变。
- **高可用行情**：腾讯、新浪为主，雅虎财经、TradingView 兜底的多源路由，按延迟与成功率排序，熔断 + 对冲请求 + 数据校验，失败自动换源。
- **智能刷新**：交易时段 3 / 5 / 10 秒，午休 1 分钟，休市不轮询；睡眠、锁屏自动暂停，低电量降频。
- **自选管理**：分组、拖拽排序、拼音 / 中文 / 代码搜索、右键置顶 / 固定到菜单栏 / 加入悬浮窗。
- **快捷键**：⌥⌘F 悬浮窗、⌥⌘L 点击穿透、⌥⌘H 老板键（一键隐藏全部窗口）、⌥⌘M 摸鱼模式、⌘, 偏好设置。
- **备份与迁移**：一键导出自选分组与设置为 JSON，换机后导入（合并 / 替换），兼容旧版 StockMenuBar 备份。
- **自动更新**：定时检查 GitHub 最新正式版，Ed25519 签名校验后原地替换并重启。

| Popover | 悬浮迷你窗 | 偏好设置 |
| --- | --- | --- |
| ![Popover](docs/images/popover.png) | ![悬浮窗](docs/images/floating.png) | ![设置](docs/images/settings.png) |

## 安装

从 [Releases](https://github.com/ixxxxoooo/TrendDash/releases/latest) 下载 `TrendDash-<版本>.dmg`（Intel 与 Apple 芯片通用，需要 macOS 13+），拖进「应用程序」。

> 安装包为 ad-hoc 签名、未公证。首次打开如果被 Gatekeeper 拦截，请右键 → 打开，或执行
> `xattr -dr com.apple.quarantine /Applications/TrendDash.app`。
> 校验下载：`shasum -a 256 -c SHA256SUMS`，或 `gh attestation verify <dmg> --repo ixxxxoooo/TrendDash` 验证构建来源。

### 在线更新

启动后与每 6 小时自动检查最新正式版，也可在「偏好设置 → 软件更新」或菜单栏右键「检查更新…」手动检查。点「立即更新并重启」后依次：下载 → 校验 SHA-256 与 Ed25519 签名 → 原地替换 → 自动重启，任一步失败都保持旧版本不变。应用需放在可写位置（如「应用程序」文件夹）才能自动更新。

## 从源码构建

需要 macOS 13+ 与 Go 1.26+。构建工具随依赖一起通过 `go tool` 提供，无需额外安装。

```bash
make test             # 全部测试（含竞态检测）
make vet              # go vet + mygo vet
make demo             # 开发模式，使用内置演示行情（不访问网络）
make run              # 开发模式，真实行情
make build-universal  # 构建通用 .app 与 .dmg（输出到 build/）
make selftest         # 构建后在真实窗口环境里跑冒烟自检
```

调试用环境变量与命令行：

| 名称 | 说明 |
| --- | --- |
| `TRENDDASH_DATA_DIR` | 指定数据目录（默认 `~/Library/Application Support/TrendDash`） |
| `TRENDDASH_DEMO=1` | 使用内置演示行情，不访问网络 |
| `--show-main` / `--show-settings` / `--show-popover` / `--show-floating` | 启动后直接打开对应界面 |
| `--pin=sh000001,sz399001` | 覆盖菜单栏固定的标的 |
| `--export-backup=<路径>` / `--import-backup=<路径>` | 无界面备份导出 / 导入（导入可加 `--import-mode=replace`、`--no-settings`），完成后退出 |

## 架构

```
main.go                入口
internal/data          行情数据层：五个数据源、高可用路由、期货目录、演示数据源
internal/core          核心层：偏好、自选、备份、刷新调度、行情仓库、搜索、交易时钟
internal/gui           界面层（MyGO 原生 UI）：Popover、主窗口、设置页、悬浮窗、图表
internal/app           应用控制器：托盘、窗口、全局快捷键、电源事件、自动更新
```

界面状态全部放在信号里，行情由核心层后台刷新，经合并通知切回界面线程更新对应信号，只有真正变化的元素才会重绘。

## 发布流程

1. 在 `mygo.json` 提高 `version`，并在 `CHANGELOG.md` 添加 `## [x.y.z]` 条目。
2. 提交并推送，打 tag：`git tag vX.Y.Z && git push origin vX.Y.Z`。
3. GitHub Actions（`release.yml`）复用 CI：测试 → 构建通用 DMG → 用仓库 Secret `MYGO_UPDATER_PRIVATE_KEY` 签名生成更新清单 → 冒烟自检 → 创建 Release 并上传 DMG、更新包、增量包、`update-darwin-universal.json`、`SHA256SUMS`。

## 许可证

[MIT](LICENSE)
