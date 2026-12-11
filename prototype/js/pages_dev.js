/* ==========================================================
   pages_dev.js — MyGO 开发映射:架构、组件映射、窗口配置、风险与里程碑
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const tbl = (...a) => TD.tbl(...a); const sec = (...a) => TD.sec(...a); const k = (s) => `<code class="k">${s}</code>`;
  const G = 'MyGO 开发';

  TD.reg({
    id: 'mygo-arch', group: G, title: '架构与目录', h1: '开发架构(Go + MyGO 原生 UI)',
    lead: '纯 Go、无 cgo、无 WebView。数据层与 UI 层通过 signal 解耦:数据源 goroutine 写入 QuoteStore,视图只绑定 signal,变化只重绘对应行。',
    render() {
      return sec('1. 分层', '', `<div class="arch">
        <div class="layer"><b>UI 视图</b><span class="m ui">tray</span><span class="m ui">flyout(Popover)</span><span class="m ui">main window</span><span class="m ui">floating</span><span class="m ui">settings</span><span class="m ui">dialogs</span><span class="m ui">charts</span></div>
        <div class="layer"><b>应用层</b><span class="m go">store.Quotes (signals)</span><span class="m go">store.Watchlist</span><span class="m go">store.Prefs</span><span class="m go">nav</span><span class="m go">hotkeys</span><span class="m go">tray controller</span><span class="m go">window controllers</span></div>
        <div class="layer"><b>核心</b><span class="m go">sched(交易时钟/调度)</span><span class="m go">router(熔断/对冲/健康评分)</span><span class="m go">providers: tencent · sina · eastmoney · yahoo · tradingview</span><span class="m go">minute axis</span><span class="m go">kline 聚合</span><span class="m go">backup</span><span class="m go">pinyin</span></div>
        <div class="layer"><b>平台</b><span class="m">mygo.NewTray</span><span class="m">mygo.NewFlyout</span><span class="m">mygo.GlobalShortcut</span><span class="m">mygo.Updater</span><span class="m">App.SetActivationPolicy</span><span class="m">Start at login</span><span class="m">Notifications / Dialogs</span></div></div>
        <div class="note">依赖方向:UI → 应用层 → 核心 → 平台。<b>核心层不依赖 UI</b>,可直接 <code class="k">go test</code>(复用现有 Fixtures 做表驱动测试,等同 Swift 版 Core/Data/Shared 直接编入测试包的做法)。</div>`) +
        sec('2. 目录结构(拟)', '', `<pre class="card" style="font-family:var(--mono);font-size:12px;line-height:1.7;margin:0;overflow:auto">TrendDash/
├─ main.go                    入口:mygo.App 装配、Tray、窗口、快捷键
├─ mygo.config.ts             名称 / identifier / 版本 / 签名 / 更新源
├─ internal/
│  ├─ app/                    生命周期、tray、flyout、主窗口、悬浮窗、热键、激活策略
│  ├─ store/                  Quotes · Watchlist · Prefs · Nav(signals + 持久化)
│  ├─ view/
│  │  ├─ theme/               色板 token(浅/深/摸鱼)、字阶、间距
│  │  ├─ sidebar.go  detail.go  popover.go  floating.go  settings.go
│  │  ├─ chart/               minute.go · kline.go · sparkline.go
│  │  └─ widget/              涨跌徽章、统计格、状态点、芯片…
│  ├─ core/                   sched · clock · axis · kline · pinyin
│  ├─ data/                   model/ · providers/{tencent,sina,eastmoney,yahoo,tradingview}.go · router.go
│  └─ backup/                 导入导出(兼容 1.x JSON)
├─ testdata/                  复用现版 Fixtures(tencent/sina/em/yahoo 样本)
└─ prototype/                 本原型站(设计依据,保留在仓库)</pre>`) +
        sec('3. 数据流', '', `<div class="steps">
          <div class="step start"><b>Scheduler</b>按交易时钟与电源状态发起批量刷新</div><span class="arrow">→</span><div class="step"><b>Router</b>能力过滤 → 健康排序 → 对冲 → 校验</div><span class="arrow">→</span><div class="step"><b>Provider</b>HTTP + 解析(GBK→UTF-8)</div><span class="arrow">→</span><div class="step"><b>Quotes</b>每只证券一个 signal</div><span class="arrow">→</span><div class="step end"><b>View</b>只重绘变化的行 / 图表光标</div></div>`);
    },
  });

  TD.reg({
    id: 'mygo-map', group: G, title: '组件与窗口映射', h1: '原型元素 → MyGO 组件映射',
    lead: '本表来自 MyGO 文档(llms-full)逐项核对,开发时直接照此实现。⚠ 标记处需要在脚手架阶段做小型验证。',
    render() {
      return sec('1. UI 组件', '', tbl(['原型元素', 'MyGO', '说明'], [
        ['窗口 / 分割', k('mygo.NewWindow') + ' · ' + k('ui.Split'), 'Split 的分隔线可拖;StateKey 记忆窗口位置尺寸'],
        ['侧栏分组与行', k('ui.Sidebar') + ' · ' + k('ui.SidebarSection') + ' · ' + k('ui.SidebarItem'), '选中=强调色(窗口失焦自动变灰,对应 ui.Context.WindowActive);Section 的 Action 可放"+"'],
        ['长列表', k('ui.List'), '虚拟化;悬浮窗/Popover 行数少,直接 Column'],
        ['过滤 / 搜索框', k('ui.SearchField'), '自带放大镜与清除;输入法(IME)友好'],
        ['分段控件', k('ui.Segmented'), '分时/日K/周K/月K、刷新间隔、悬浮形态'],
        ['开关 / 滑块 / 单选 / 复选', k('ui.Switch') + ' ' + k('ui.Slider') + ' ' + k('ui.Radio') + ' ' + k('ui.Checkbox'), ''],
        ['表单行', k('ui.Field'), 'Label + Description + Error'],
        ['快捷键录制', k('ui.ShortcutRecorder'), '设置页新增'],
        ['右键菜单', k('Element.ContextMenu'), '构建函数每次打开重新执行,读取最新状态'],
        ['对话框 / 警示框', k('ui.Dialog') + ' · ' + k('ui.AlertDialog'), 'AlertDialog 的 Destructive 按钮;Esc 取消'],
        ['Popover(添加自选)', k('ui.Popover'), '锚定在 + 按钮'],
        ['Toast', k('ui.Current().Toast'), ''],
        ['Tooltip', k('Element.Tooltip'), '默认 0.6s 延迟'],
        ['进度 / 加载', k('ui.ProgressBar') + ' ' + k('ui.Spinner'), ''],
        ['拖拽排序', k('Element.Drag') + ' · ' + k('OnDrop[T]'), '侧栏行组内/跨组'],
        ['图表', k('ui/chart') + ' + ' + k('Element.Draw'), '标尺/刻度/选择由 chart 提供,线/蜡烛用 Painter 自绘;⚠ 验证 1 万点性能'],
        ['玻璃材质', k('glass 插件') + ' · ' + k('Vibrancy*'), '设置玻璃圆钮、悬浮窗、Popover'],
        ['SF Symbols', k('sfsymbols 插件'), '仅 macOS'],
        ['测试', k('ui.NewTester'), '无窗口点击、输入、读文本;含读屏可见内容'],
      ])) +
        sec('2. 窗口与桌面能力', '', tbl(['需求', 'MyGO 实现', '注意'], [
          ['菜单栏状态项', k('mygo.NewTray(TrayOptions{Icon, IconIsTemplate, MonospacedTitle})') + ' + ' + k('SetTitle'), '⚠ 标题纯文本;使用 MonospacedTitle 让数字等宽;着色见决策 #1'],
          ['Popover 速览', k('mygo.NewFlyout{Tray, Placement:Bottom, Focusable, Popover:true}'), '系统 NSPopover(带箭头、材质、动画);点外部自动关闭;点图标=关闭(不触发 OnClick)。Popover 内的确认对话框需以 Flyout 为 Parent 的 Modal 窗口'],
          ['主窗口', k('mygo.NewWindow{Content, StateKey}'), '打开时 ' + k('SetActivationPolicy(Regular)') + ' 显示 Dock 图标;全部关闭回到 Accessory(对应现版 Dock 策略)'],
          ['悬浮迷你窗', k('NewWindow{Frameless, Transparent, AlwaysOnTop, Vibrancy: VibrancyGlassClear, CornerRadius:12}'), '穿透锁定 ' + k('SetIgnoreMouseEvents') + ';拖动用 ' + k('--app-region: drag') + ' 等价能力;位置自行持久化'],
          ['不出现在 Dock', k('App.SetActivationPolicy(ActivationPolicyAccessory)'), '启动默认 Accessory'],
          ['全局快捷键', k('mygo.GlobalShortcut.Register("Alt+Cmd+F", fn)'), '回调在主线程,不要阻塞'],
          ['开机自启', 'App 的 Start at login', '同时支持 Windows / Linux'],
          ['更新', k('updater.Plugin') + ' · ' + k('mygo.Updater.Check'), 'Ed25519 签名;GitHub Releases;增量更新'],
          ['打包', k('mygo build -platform darwin/universal'), '.app + .dmg;签名/公证写入 mygo.config.ts'],
        ])) +
        sec('3. 主题 token 落地', '', `<pre class="card" style="font-family:var(--mono);font-size:12px;line-height:1.7;margin:0;overflow:auto">// 浅/深两套 ui.Theme,跟随系统;涨跌色走自定义 token(随红绿习惯/摸鱼切换)
light := *ui.LightTheme(); light.Accent = s.Hex("#007aff")
dark  := *ui.DarkTheme();  dark.Accent  = s.Hex("#0a84ff")
c.SetThemes(&light, &dark)

// 涨跌色:signal 驱动,切换时只改颜色(只重绘,不重排)
up   := ui.NewMemo(func() s.Color { return palette(prefs.RedUp.Get(), prefs.Stealth.Get()).Up })
down := ui.NewMemo(func() s.Color { return palette(prefs.RedUp.Get(), prefs.Stealth.Get()).Down })
ui.Text(price).Style(s.TextColor(trendColor(q.Trend, up, down)), s.FontSize(46), s.FontWeight(s.Bold))</pre>`);
    },
  });

  TD.reg({
    id: 'mygo-risk', group: G, title: '风险与里程碑', h1: '风险、待验证项与里程碑',
    lead: '开发前我已核对到的限制,以及脚手架阶段要先做的"小验证"。MyGO 当前为 v1.0.0-beta.11,API 可能变动,将锁定版本并用 mygo vet 把关。',
    render() {
      return sec('1. 风险与待验证', '', tbl(['#', '风险 / 待验证', '影响', '应对'], [
        ['1', '托盘标题纯文本,无法局部着色', '菜单栏"红绿"表现', '三方案已在原型中给出;默认 C(彩色箭头图标 + 文本),可扩展 A'],
        ['2', '等宽数字(tnum)是否可用', '价格列抖动', '脚手架阶段先验证;否则固定宽度 + 右对齐 / 等宽字体'],
        ['3', 'Popover 内弹出确认框被裁剪在 Flyout 内', '删除自选二次确认', '用以 Flyout 为 Parent 的 Modal 窗口(文档给出了做法)'],
        ['4', 'MyGO 为 beta(v1.0.0-beta.11)', 'API 变动', '锁定版本;升级走单独提交;mygo vet 纳入 CI'],
        ['5', '分时/K 线大量点位绘制性能', '悬停卡顿', 'Draw 只在数据变化时绘制,悬停只重绘光标层(与 1.5.0 优化一致);必要时降采样 chart.Downsample'],
        ['6', 'TradingView 匿名 WebSocket 为非官方接口', '现货黄金', '沿用现版降级策略;失败显示重试,不阻塞其它品种'],
        ['7', 'GBK 编码(腾讯 / 新浪)', '乱码', 'golang.org/x/text/encoding/simplifiedchinese;用现有 Fixtures 覆盖'],
        ['8', '签名与公证', '分发', 'mygo.config.ts 配置 Developer ID;未配置时 ad-hoc 并沿用 Gatekeeper 提示'],
        ['9', 'Go 版本要求 ≥ 1.27.3', '构建', '本机 go1.27.4 ✓'],
      ])) +
        sec('2. 里程碑与验收', '', `<div class="steps" style="gap:0">${[
          ['M0 脚手架', 'mygo init -template native;主题 token;窗口骨架;验证 tnum / Flyout / Glass', 'start'],
          ['M1 数据层', '5 个 provider + router + 调度 + 轴 + K 线聚合;复用 Fixtures 全通过'],
          ['M2 主窗口', '侧栏 + 详情 + 分时/K 线 + 三类右侧面板 + 设置页骨架'],
          ['M3 菜单栏 + Popover', 'Tray + Flyout + 搜索/添加 + 右键菜单'],
          ['M4 悬浮窗', '三形态 + 分类面板 + 穿透/淡化 + 记忆位置'],
          ['M5 系统集成', '全局快捷键 · 老板键 · 摸鱼 · 备份 · Updater · 开机自启'],
          ['M6 打磨与发布', '无障碍 · 深浅色 · 性能 · NewTester 覆盖 · mygo build', 'end'],
        ].map((s, i) => (i ? '<span class="arrow">→</span>' : '') + `<div class="step ${s[2] || ''}" style="max-width:190px"><b>${s[0]}</b>${s[1]}</div>`).join('')}</div>`) +
        sec('3. 测试策略', '', tbl(['层', '方式'], [['核心 / 数据', '表驱动 go test + 现有 Fixtures(解析、路由熔断、对冲、轴、聚合、备份)'], ['视图', 'ui.NewTester:无窗口点击/输入/读文本(过滤、拖拽排序、设置开关、导入对话框)'], ['端到端', 'automation 插件 + mygo-automation:snapshot / press / screenshot,对照本原型截图'], ['手工', '浅深色 · 红绿反转 · 摸鱼 · 休市 · 离线 · 多显示器']]));
    },
  });
})();
