/* ==========================================================
   pages_spec.js — 总览与交互规格页面:
   项目概览 / 交互规格 / 用户流程
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon;
  // pages_ds.js 在本文件之后加载,这里延迟取用 tbl / sec
  const tbl = (...a) => TD.tbl(...a); const sec = (...a) => TD.sec(...a);
  const step = (t, d, cls = '') => `<div class="step ${cls}"><b>${t}</b>${d}</div>`;
  const flow = (arr) => `<div class="steps">${arr.map((s, i) => (i ? '<span class="arrow">→</span>' : '') + step(s[0], s[1], s[2])).join('')}</div>`;

  /* ================= 项目概览 ================= */
  TD.reg({
    id: 'overview', group: '总览', title: '项目概览与需求', h1: 'TrendDash · MyGO 原生重构',
    lead: '本站是重构的第一阶段交付物:UI 风格标准(设计规范)、每个功能页面的高保真交互原型、交互与流程规格,以及 MyGO 开发映射。确认后进入第二阶段——用 MyGO 原生 UI 开发。',
    render() {
      return `<div class="grid g2"><div class="card"><b>我对需求的理解</b><ol style="margin:8px 0 0;padding-left:18px;line-height:1.9"><li>以 <code class="k">/Users/liwenjiao/TrendDash</code>(Swift,v1.5.0,macOS 菜单栏行情应用)为功能蓝本;</li><li>在当前目录 <code class="k">/Users/liwenjiao/MiniPan</code> 里,用 <b>MyGO</b>(Go 桌面框架)<b>重构</b>;</li><li><b>先出原型</b>:一个可在浏览器打开的网页,包含各类 <b>UI 风格标准</b>、<b>每个功能页面</b>及其<b>交互</b>;</li><li>原型确认后再开发,且使用 MyGO <b>原生 UI(native UI,无 WebView)</b>。</li></ol></div>
        <div class="card"><b>怎么看这个原型</b><ul style="margin:8px 0 0;padding-left:18px;line-height:1.9"><li><b>顶栏</b>:实时切换 浅/深色、红涨绿跌 / 绿涨红跌、摸鱼模式、行情模拟,整站即时响应;</li><li><b>设计规范</b>:色彩 / 字体 / 布局 / 图标 / 组件 / 图表 / 动效,可交互;</li><li><b>原型页面</b>:桌面全景与每个窗口形态,均为可操作的真实交互;</li><li><b>交互规格</b>:快捷键、刷新节奏、用户流程;</li><li><b>MyGO 开发映射</b>:组件映射、架构、风险与里程碑。</li></ul></div></div>` +
        sec('1. 功能盘点:现版 → 重构后', '"保持"= 功能与体验完全对等;"优化"= 对等基础上有改进;"需决策"= MyGO 能力差异需要你拍板。', tbl(['模块', '现版 (Swift)', '重构后 (MyGO 原生)', '结论'], [
          ['菜单栏状态项', 'NSStatusItem 富文本着色;固定≤2,轮播', 'mygo.NewTray + SetTitle(纯文本);文字模式无图标,可指定标的/信息', '<span class="tag ok">已定</span> 文字 ▲▼ / 图标可选着色'],
          ['Popover 速览', 'NSPopover + SwiftUI', 'NewFlyout{Tray, Popover:true, Focusable:true}(系统 NSPopover 带箭头)+ 原生 UI', '<span class="tag ok">保持</span>'],
          ['主窗口', 'NavigationSplitView 两栏', 'ui.Split / ui.Sidebar + 详情;ui.Toolbar', '<span class="tag ok">保持</span>'],
          ['分时图 / K 线', 'AppKit 画布(自绘)', 'ui/chart 标尺 + Element.Draw 自绘', '<span class="tag ok">保持</span>'],
          ['悬浮迷你窗', 'NSPanel,三形态,分类面板', 'Frameless + Transparent + AlwaysOnTop + Liquid Glass', '<span class="tag ok">保持</span>'],
          ['偏好设置', 'SwiftUI Form', 'ui.Field / Switch / Segmented / Slider / ShortcutRecorder', '<span class="tag new">优化</span> 整窗设置(左导航 + 滚动高亮)、快捷键可录制'],
          ['自选管理', '分组、拖拽排序、拼音搜索', 'Element.Drag / OnDrop;拼音首字母本地索引', '<span class="tag ok">保持</span>'],
          ['数据层', 'actor ProviderRouter:腾讯/新浪(主)/雅虎/TradingView(兜底);东财已移除;熔断、对冲', 'Go goroutine + context;逐个移植并复用现有 Fixtures 做表驱动测试', '<span class="tag ok">保持</span>'],
          ['智能刷新', '交易时段 / 午休 / 休市 / 睡眠暂停', 'Go 调度器 + 电源/锁屏事件', '<span class="tag ok">保持</span>'],
          ['存储', 'SwiftData + UserDefaults', 'JSON 文件(原子写)', '<span class="tag warn">需决策</span> JSON vs SQLite'],
          ['全局快捷键', '⌥⌘F / L / H / M,⌘,', 'mygo.GlobalShortcut.Register', '<span class="tag ok">保持</span>'],
          ['摸鱼 / 老板键', '低饱和色、关闪色;一键隐藏', '同(主题 token 切换)', '<span class="tag ok">保持</span>'],
          ['备份 / 迁移', 'JSON 导出导入(合并/替换)', '保持 1.x JSON 格式,可直接导入旧版备份', '<span class="tag ok">保持</span>'],
          ['在线更新', '自研 下载+SHA256+签名+脚本替换', 'MyGO Updater(签名更新、增量、Sparkle 窗口)', '<span class="tag new">简化</span> 删除自研安装脚本'],
          ['打包发布', 'xcodegen + zip + Actions', 'mygo build(.app/.dmg 通用二进制)+ Actions 工作流', '<span class="tag new">简化</span>'],
        ])) +
        sec('2. 界面形态地图', '四种形态共享同一份行情数据(QuoteStore),任意一处操作其余同步。', `<div class="arch">
          <div class="layer"><b>入口</b><span class="m ui">菜单栏状态项</span><span class="m ui">全局快捷键 ⌥⌘F/L/H/M</span><span class="m ui">Dock 图标(主窗口打开时)</span></div>
          <div class="layer"><b>速览</b><span class="m ui">Popover(搜索 · 分组 · 自选简表 · 状态栏)</span><span class="m ui">悬浮迷你窗(胶囊 / 列表 / 卡片 + 分类面板)</span></div>
          <div class="layer"><b>深度</b><span class="m ui">主窗口:侧栏(分组 · 过滤 · 拖拽)</span><span class="m ui">详情(分时 / 日周月K · 统计 · 五档/指数概览/合约信息)</span><span class="m ui">偏好设置(9 个分区)</span></div>
          <div class="layer"><b>弹层</b><span class="m">添加自选</span><span class="m">管理分组</span><span class="m">重命名 / 删除确认</span><span class="m">导入备份</span><span class="m">更新窗口</span><span class="m">右键菜单</span><span class="m">Toast</span></div>
          <div class="layer"><b>数据</b><span class="m go">QuoteStore(signals)</span><span class="m go">Watchlist</span><span class="m go">Preferences</span><span class="m go">ProviderRouter + 5 数据源</span><span class="m go">RefreshScheduler</span></div></div>`) +
        sec('3. 待你拍板的设计决策', '每项我都给了推荐。原型里相关处已可预览;不回复则按推荐执行。', tbl(['#', '决策点', '选项', '推荐', '预览位置'], [
          ['1', '菜单栏涨跌表达(v0.2 重新决策)', '原:A 彩色渲染图 / B 纯文本▲▼ / C 彩色箭头图标+文本;现:文字模式不带图标,用 ▲▼;图标模式可选着色', '<b>文字 ▲▼ + 图标可着色</b>(已落地)', '原型页面 → 菜单栏状态项'],
          ['2', '本地存储', 'JSON 原子写文件 / SQLite 插件', '<b>JSON</b>(自选量小,且与旧备份格式一致,调试方便)', '—'],
          ['3', '平台范围', '仅 macOS / 同时 Windows、Linux', '<b>先 macOS</b>,结构上不引入平台专有假设,后续再开', '—'],
          ['4', '图标体系', 'SF Symbols(仅 macOS)/ Lucide SVG(跨平台)', '<b>SF Symbols</b>', '设计规范 → 图标'],
          ['5', '等宽数字', '字体 tnum 特性 / SF Mono / 固定宽度右对齐', '<b>开发时先验证 tnum</b>,不行则固定宽度', '设计规范 → 字体'],
          ['6', '设置页结构', '保持单页长表单 / 改为左侧分栏', '<b>整窗:左侧分类导航 + 右侧长表单(滚动高亮)</b>', '原型页面 → 偏好设置'],
          ['7', '应用标识', '沿用 com.ixxxxoooo.StockMenuBar / 新 ID(如 com.ixxxxoooo.trenddash)', '<b>新 ID</b>(干净起步;旧数据靠"导入备份"迁移)', '—'],
        ]));
    },
  });

  /* ================= 交互规格 ================= */
  TD.reg({
    id: 'interactions', group: '交互规格', title: '交互规格总表', h1: '交互规格总表',
    lead: '快捷键、各界面的鼠标/键盘行为、刷新节奏与可访问性。开发与测试阶段以本页为验收依据。',
    render() {
      return sec('1. 全局快捷键', '', tbl(['快捷键', '行为', '备注'], [['<kbd>⌥⌘F</kbd>', '显示 / 隐藏悬浮迷你窗', '与 Popover 按钮、设置同步'], ['<kbd>⌥⌘L</kbd>', '悬浮窗穿透锁定 开 / 关', '锁定后点击穿透,只能用该快捷键解除'], ['<kbd>⌥⌘H</kbd>', '老板键:一键隐藏 / 恢复所有窗口', '含悬浮窗、Popover、主窗口与 Dock 图标;再按恢复到原位'], ['<kbd>⌥⌘M</kbd>', '摸鱼模式 开 / 关', '降饱和 + 关闪色,不进入备份'], ['<kbd>⌘,</kbd>', '打开偏好设置', '应用内任意窗口(菜单项 Accelerator)'], ['<kbd>⌘Q</kbd>', '退出', ''], ['<kbd>Esc</kbd>', '关闭弹层 / 清除搜索', '']])) +
        sec('2. 应用菜单', '', tbl(['菜单', '项目'], [['TrendDash', '关于 · 偏好设置… ⌘, · 检查更新… · 隐藏 · 退出 ⌘Q'], ['编辑', '标准:撤销 / 重做 / 剪切 / 拷贝 / 粘贴 / 全选(搜索框使用)'], ['显示', '显示侧栏 ✓ · 悬浮迷你窗 ⌥⌘F ✓ · 摸鱼模式 ⌥⌘M ✓ · 进入全屏'], ['窗口', '最小化 · 缩放 · 主面板 · 前置全部'], ['帮助', '项目主页 · 数据源说明 · 反馈问题']])) +
        sec('3. 各界面交互', '', tbl(['界面', '操作', '结果'], [
          ['菜单栏', '左键 / 右键 / 悬停', 'Popover 开关 / 菜单 / Tooltip'],
          ['Popover', '输入搜索', '本地自选 + 在线结果,+ 添加到当前分组'], ['Popover', '点击行(悬停不再自动展开)', '展开 / 收起分时缩略图,同一时刻只展开一行'], ['Popover', '右键行', '固定 · 悬浮窗 · 在主面板查看 · 删除'],
          ['主窗口侧栏', '点击 / 拖拽 / 右键 / 过滤', '选中 / 排序(组内、跨组)/ 菜单 / 实时过滤(过滤时禁用拖拽)'],
          ['主窗口详情', '悬停图表', '十字光标 + 提示框(分时:时间 价格 涨跌 均价 成交;K 线:顶部信息条)'], ['主窗口详情', '切换分时 / 日K / 周K / 月K', '切换品种自动回分时;失败显示"立即重试"'], ['主窗口详情', '图钉 / 悬浮窗按钮', '固定到菜单栏(≤5)/ 加入悬浮窗,开启态高亮,Toast 反馈'],
          ['悬浮窗', '悬停 / 点击 / 双击 / 拖动 / 右键', '出现分类+关闭 / 胶囊与卡片轮换 / 打开详情 / 移动并记忆位置 / 菜单'], ['悬浮窗列表', '点击某行 / 双击某行', '点击展开或收起分时与 4 项统计;双击打开主窗口并定位到该标的'],
          ['设置', '开关 / 分段 / 滑块', '即时生效、即时持久化,无"应用"按钮'], ['设置', '左侧分类导航项', '平滑滚动到分区,滚动时自动高亮'],
        ])) +
        sec('4. 刷新节奏(RefreshScheduler)', '', `<div class="card"><div style="display:flex;height:34px;border-radius:8px;overflow:hidden;font-size:11px;color:#fff;text-align:center;line-height:34px">
          <div style="flex:135;background:var(--accent)">9:15–11:30 用户间隔 3/5/10s</div><div style="flex:90;background:#8e8e93">午休 1 分钟</div><div style="flex:125;background:var(--accent)">13:00–15:05 用户间隔</div><div style="flex:100;background:#c7c7cc;color:#444">盘后 / 夜间:不轮询</div></div>
          <p class="muted" style="margin:10px 0 0;font-size:12.5px">含期货 / 外盘时按各自开市窗口(周一 06:00 – 周六 05:00)至少每 5 秒轮询。睡眠、锁屏、屏保、全部界面隐藏时暂停;低电量 / 高热间隔翻倍。一次批量请求同时驱动所有界面;每只证券一个 ticker,行情变化只重绘对应行。</p></div>`) +
        sec('5. 可访问性与系统偏好', '', tbl(['项', '规则'], [['键盘', '侧栏 ↑↓ Home End 选择;Tab 在区域间跳转;Enter/Space 触发按钮;全部控件可聚焦并显示焦点环(强调色 2pt)'], ['读屏', '行 label=「名称 代码 价格 涨跌幅」;图表提供文字摘要(最新价、最高、最低);菜单栏 ToolTip 补全文字'], ['颜色之外的信号', '涨跌除颜色外必有 +/- 符号;菜单栏 B/C 方案含 ▲▼;满足色盲用户'], ['减弱动态效果', '关闭展开动画与闪色(Preferences.ReduceMotion)'], ['减弱透明度 / 高对比度', '玻璃材质回退不透明背景;分隔线加粗(ReduceTransparency / HighContrast)'], ['文字缩放', '跟随系统 TextScale;布局使用相对间距(Theme.Space/Rem)']]));
    },
  });

  /* ================= 用户流程 ================= */
  TD.reg({
    id: 'flows', group: '交互规格', title: '用户流程', h1: '核心用户流程',
    lead: '把"一个任务从起点到完成"串起来,覆盖原版全部主路径。绿框=终点,红框=异常分支。',
    render() {
      const f = (t, arr) => `<div class="sec" style="margin-top:22px"><h3 style="margin:0 0 10px;font-size:15px">${t}</h3>${flow(arr)}</div>`;
      return f('① 首次启动', [['安装并启动', '菜单栏出现图表图标', 'start'], ['默认固定上证指数', '状态项显示「上证指数 价格 涨跌幅」'], ['点击状态项', 'Popover 展示预置分组「自选A / 贵金属 / 全球指数」'], ['点击某行', '展开分时缩略图(悬停不展开)'], ['需要深度', '点右上 ▭ 打开主窗口(Dock 出现图标)', 'end']]) +
        f('② 添加自选', [['入口', 'Popover 搜索框 或 主窗口「+」', 'start'], ['输入', '拼音 GZMT / 中文 / 6 位代码'], ['看结果', '本地自选 + 在线结果'], ['点 +', '加入当前分组(可在「+」弹层里先选分组)'], ['Toast', '已添加「…」到「分组」', 'end'], ['无结果', '提示换关键词', 'err']]) +
        f('③ 固定到菜单栏 / 加入悬浮窗', [['打开详情或右键行', '', 'start'], ['点图钉', '固定到菜单栏(超过 5 只挤掉最早)'], ['点悬浮窗按钮', '加入悬浮窗监控'], ['观察', '菜单栏文字 / 悬浮窗行出现', 'end']]) +
        f('④ 悬浮窗看盘', [['⌥⌘F 或设置开启', '', 'start'], ['悬停', '出现「分类」「关闭」'], ['点分类', '左侧滑出分类面板'], ['选「全部 / 分组」', '窗口内容切换,选择被记住'], ['移开 0.6s', '面板自动收起'], ['⌥⌘L', '穿透锁定,点击穿过', 'end']]) +
        f('⑤ 摸鱼与老板键', [['⌥⌘M', '涨跌色低饱和、关闪色', 'start'], ['领导走过', '⌥⌘H 隐藏一切'], ['再按 ⌥⌘H', '恢复原位', 'end']]) +
        f('⑥ 换机迁移', [['旧机器:设置 → 备份 → 导出…', '生成 .json', 'start'], ['拷贝文件', ''], ['新机器:导入…', '选择文件 → 摘要'], ['选 合并 / 替换,是否含偏好', ''], ['导入', '结果提示(忽略的代码有说明)', 'end'], ['文件非法 / 过新 / 过大', '明确报错', 'err']]) +
        f('⑦ 在线更新', [['自动检查 / 手动检查', '', 'start'], ['发现新版本', '侧栏底部设置按钮红点;更新窗口展示说明'], ['安装并重启', '下载进度'], ['校验签名', ''], ['替换并重启', '自动打开新版', 'end'], ['任一步失败', '保持旧版,可重试 / 手动下载', 'err']]) +
        f('⑧ 数据源故障自动切换', [['某源超时', '', 'start'], ['1.2s 未返回', '并发对冲请求下一个源'], ['连续失败 3 次', '熔断 30 秒'], ['半开探测', '成功则恢复'], ['全部熔断', 'fail-open 仍尝试;保留最后数据,菜单栏文字末尾加 ⚠︎', 'err']]);
    },
  });
})();
