/* ==========================================================
   pages_screens.js — 界面原型页面:
   桌面全景 / 菜单栏 / Popover / 主窗口 / 偏好设置 / 悬浮迷你窗 /
   弹层与对话框 / 更新流程 / 异常与边界状态
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon; const ST = () => TD.state; const tbl = TD.tbl; const sec = TD.sec;
  const G = '原型页面';
  // 可拖动浮层的位置(记忆在状态里,重绘后不丢失)
  const mv = (key, x, y) => { const p = (ST().movePos || {})[key] || [x, y]; return `left:${p[0]}px;top:${p[1]}px;`; };
  const num = (n) => `<span style="display:inline-grid;place-items:center;width:18px;height:18px;border-radius:50%;background:var(--accent);color:#fff;font-size:11px;font-weight:700">${n}</span>`;
  const tips = (arr) => `<div class="card" style="margin-top:12px"><b>试一试</b><ul style="margin:8px 0 0;padding-left:18px;line-height:1.9">${arr.map((t) => `<li>${t}</li>`).join('')}</ul></div>`;

  /* ================= 桌面全景 ================= */
  TD.reg({
    id: 'scene', group: G, title: '桌面全景(四种形态)', h1: '桌面全景:四种形态协同',
    lead: '把菜单栏状态项、Popover、主窗口、悬浮迷你窗放在同一张桌面上,一次看完整体验。所有窗口均可操作,数据实时跳动(顶栏可关闭)。',
    render() {
      const st = ST();
      return `<div class="desk" id="desk">
        <div class="mbar"><b>●</b><b>TrendDash</b><span>文件</span><span>编辑</span><span>显示</span><span>窗口</span><span>帮助</span><span class="sp"></span>${TD.statusItem({ on: st.popOpen })}<span class="ic">${I('wifi', 15)}</span><span class="ic">${I('battery', 17)}</span><span>周六 2:21</span></div>
        <div class="movable" data-movable="scene-main" data-handle=".tlbar,.mw-top" style="${mv('scene-main', 20, 44)}width:800px">${TD.mainWindow({ height: 590 })}</div>
        ${st.popOpen ? `<div class="movable" data-movable="scene-pop" data-handle=".pop-foot" style="${mv('scene-pop', 560, 30)}z-index:40">${TD.popoverHtml()}</div>` : ''}
        ${st.prefs.floatingVisible ? `<div class="movable" data-movable="scene-float" style="${mv('scene-float', 800, 560)}z-index:35">${TD.floatHtml()}</div>` : ''}
        </div><div class="stage-cap">桌面为模拟壁纸;主窗口可拖标题区移动,悬浮窗可整体拖动,Popover 可拖底部状态栏。</div>` +
        tips(['点击菜单栏状态项(行情文字)开关 Popover;<b>右键</b>状态项弹出菜单', '在 Popover 里<b>点击</b>某行展开分时缩略图(悬停不再自动展开),再点收起;<b>右键</b>行出菜单', '主窗口侧栏点击切换品种,右键行 / 分组头;顶部 + 添加自选;侧栏底部的「调节」图标打开偏好设置', '悬浮窗悬停出现「分类」「关闭」按钮;点分类在左侧展开面板(全部分类直接列出,无滚动条);列表形态<b>点击</b>某行展开分时图,<b>双击</b>打开主窗口并定位到该标的', '在主窗口给某品种点「固定到菜单栏」,菜单栏状态项立刻出现(最多 5 只,超出挤掉最早的)']);
    },
  });

  /* ================= 菜单栏 ================= */
  // 用覆盖后的偏好渲染一个状态项(静态预览用),不改动真实状态。
  const stiWith = (over, dark) => {
    const st = ST(); const keep = st.prefs; const idx = st.menuIdx; const health = st.health; if (over.health) st.health = over.health;
    st.prefs = Object.assign({}, keep, over); if (over.menuIdx != null) st.menuIdx = over.menuIdx;
    try { return `<div class="mbar-prev ${dark ? 'dark-bar' : ''}"><div class="sti mono-mode" style="cursor:default">${TD.stiInner()}</div></div>`; } finally { st.prefs = keep; st.menuIdx = idx; st.health = health; }
  };
  TD.reg({
    id: 'menubar', group: G, title: '菜单栏状态项', h1: '菜单栏状态项',
    lead: '常驻入口。核心规则:「文字」与「图标」互斥——显示文字时不带图标;只想要入口时用「仅图标」。文字默认只显示<b>红 / 绿着色的「价格 涨跌幅」</b>,不带名称与箭头(名称、箭头可在设置里打开)。所有选项在「偏好设置 → 菜单栏」里配置并实时预览。',
    render() {
      const P = ST().prefs; const two = ['sh000001', 'sh600519'];
      const card = (title, desc, html) => `<div class="card"><b>${title}</b><div style="margin:10px 0">${html}</div><p class="muted" style="font-size:12px;margin:0">${desc}</p></div>`;
      return sec('1. 显示内容(三选一)', '对应设置 → 菜单栏 → 显示内容。', `<div class="grid g3">
        ${card('指定标的(默认)', '固定显示你指定的那一只;只有红 / 绿数字,没有图标、名称。', stiWith({ trayContent: 'symbol', traySymbol: 'sh000001' }))}
        ${card('轮播', '每 5 秒切换下一只菜单栏标的。宽度按池内最宽的一只固定,切换时不抖动、不挤动旁边的状态项。至少固定 2 只才生效。', stiWith({ trayContent: 'rotate', menuIdx: 1, pinned: two }))}
        ${card('仅图标', '只显示 TrendDash 图标(模板图标,随菜单栏明暗自动变色)。需要时点开 Popover 查看。', stiWith({ trayContent: 'icon' }))}</div>`) +
        sec('2. 「显示信息」与「名称标识」', '文字模式下可自由组合,下表为 4 × 3 的典型结果。', tbl(['显示信息 \\ 名称标识', '名称', '代码', '不显示'], [['价格 + 涨跌幅', ...['name', 'code', 'none'].map((l) => stiWith({ trayContent: 'symbol', label: l, trayMetric: 'price_pct' }))], ['仅价格', ...['name', 'code', 'none'].map((l) => stiWith({ trayContent: 'symbol', label: l, trayMetric: 'price' }))], ['仅涨跌幅', ...['name', 'code', 'none'].map((l) => stiWith({ trayContent: 'symbol', label: l, trayMetric: 'pct' }))], ['涨跌额 + 涨跌幅', ...['name', 'code', 'none'].map((l) => stiWith({ trayContent: 'symbol', label: l, trayMetric: 'chg_pct' }))]].map((r) => r.map((c, i) => (i === 0 ? `<b>${c}</b>` : `<div style="min-width:200px">${c}</div>`))))) +
        sec('3. 涨跌方向怎么表达', '托盘文字<b>着色显示</b>:价格与涨跌幅一起按涨跌变红 / 绿(红涨绿跌可反转,摸鱼模式降饱和)。色彩之外可再叠一个 ▲▼ 箭头,不依赖颜色也能读懂(色盲友好)。', `<div class="grid g2">
        <div class="card"><b>文字模式:着色(默认)</b><div style="margin:10px 0;display:flex;flex-direction:column;gap:6px">${stiWith({ trayContent: 'symbol', traySymbol: 'sh000001' })}${stiWith({ trayContent: 'symbol', traySymbol: 'sz399001' })}${stiWith({ trayContent: 'symbol', traySymbol: 'sh600519' })}</div><p class="muted" style="font-size:12px;margin:0">价格与涨跌幅同色、半粗体(600);平盘用菜单栏文字色 72%。深色菜单栏自动换用亮一档的红 / 绿。</p></div>
        <div class="card"><b>可选:加 ▲▼ 与名称</b><div style="margin:10px 0;display:flex;flex-direction:column;gap:6px">${stiWith({ trayContent: 'symbol', trayArrow: true })}${stiWith({ trayContent: 'symbol', trayArrow: true, label: 'name' })}${stiWith({ trayContent: 'symbol', label: 'code' })}</div><p class="muted" style="font-size:12px;margin:0">名称 / 代码用菜单栏文字色,只有数字与箭头着色,层次一目了然。</p></div>
        <div class="card"><b>图标模式:可选「随涨跌着色」</b><div style="margin:10px 0;display:flex;gap:10px">${['up', 'down', 'flat'].map((tr) => `<div class="mbar-prev"><div class="sti" style="cursor:default"><span class="gly ar-${tr}">${TD.glyph(18)}</span></div></div>`).join('')}</div><p class="muted" style="font-size:12px;margin:0">关闭时是单色模板图标(最「原生」);开启后按所选标的涨跌显示红 / 绿 / 灰。</p></div>
        <div class="card"><b>怎么实现</b><p class="muted" style="font-size:12px;margin:6px 0 0">系统的托盘标题不能给局部文字着色,所以文字模式<b>把文字画成一张位图</b>作为托盘图标(非模板),标题置空。字体用系统 SF、13pt、Semibold、等宽数字;图高 18pt(@2x 36px),宽度随内容。深浅色菜单栏变化、红绿偏好、摸鱼模式变化时重画。轮播时所有标的按最宽者对齐,切换不抖动。</p></div></div>`) +
        sec('4. 浅色 / 深色菜单栏', '', `<div class="grid g2"><div class="card"><b>浅色菜单栏</b><div style="margin:10px 0;display:flex;gap:10px;flex-wrap:wrap">${stiWith({ trayContent: 'symbol' })}${stiWith({ trayContent: 'icon' })}</div></div><div class="card"><b>深色菜单栏</b><div style="margin:10px 0;display:flex;gap:10px;flex-wrap:wrap">${stiWith({ trayContent: 'symbol' }, true)}${stiWith({ trayContent: 'icon' }, true)}</div></div></div>`) +
        sec('5. 数据异常时怎么提示', '托盘不做「整体灰化 / 红点」(会与红绿着色混淆),改为<b>只在文字末尾加一个橙色 ⚠︎</b>,原因放在悬停提示里。', `<div class="grid g3">
          <div class="card"><b>正常</b><div style="margin:10px 0">${stiWith({ trayContent: 'symbol' })}</div><p class="muted" style="font-size:12px;margin:0">每 3 秒刷新。休市时数字就是收盘价,不加任何标记。</p></div>
          <div class="card"><b>数据过期(刷新持续失败)</b><div style="margin:10px 0">${stiWith({ trayContent: 'symbol', health: 'stale' })}</div><p class="muted" style="font-size:12px;margin:0">已有行情但最近 20 秒以上都没刷新成功:显示最后一次数据 + ⚠︎;悬停提示首行「行情暂不可用 · 显示 14:32:10 的数据」。恢复后自动消失。</p></div>
          <div class="card"><b>从未取到行情</b><div style="margin:10px 0"><div class="mbar-prev"><div class="sti mono-mode" style="cursor:default"><span>上证指数 -- --</span></div></div></div><p class="muted" style="font-size:12px;margin:0">文字显示「名称 -- --」,不加 ⚠︎(--已经说明没有数据)。睡眠 / 锁屏时系统不显示菜单栏,无需特殊处理。</p></div></div>`) +
        sec('6. 交互', '', tbl(['操作', '反馈'], [['左键点击', '切换 Popover(再次点击 / Esc / 点外部关闭)'], ['右键点击', '菜单:打开主面板 · <b>菜单栏显示 ▸</b>(仅图标 / 轮播 / 各标的,✓ 标记当前)· 悬浮迷你窗 ⌥⌘F · 偏好设置 ⌘, · 检查更新… · 退出'], ['悬停', 'Tooltip:每只菜单栏标的一行「名称 价格 涨跌幅」'], ['价格变化', '只重画文字,不闪烁;数字等宽,避免宽度抖动;颜色随涨跌实时变化'], ['无菜单栏标的', '自动回落为仅图标,绝不出现空白状态项'], ['数据暂缺', '文字模式显示「名称 -- --」,恢复后立即更新'], ['数据过期', '文字末尾加 ⚠︎,悬停提示首行说明原因;恢复后自动消失'], ['休市', '不做任何标记:数字即收盘价;悬停提示可看到各标的最新值']])) +
        `<div class="note"><b>设计建议(已采纳到本版):</b>① 去掉「固定 2 只并列」——菜单栏寸土寸金,带刘海的机型会把放不下的状态项直接藏掉,并列最容易被挤没;改为单只 + 轮播。② 「紧凑模式」并入「名称标识 → 不显示」,少一个开关。③ 菜单栏标的上限由 2 提到 5(服务轮播)。⑦ <b>托盘文字改为着色位图</b>(按参考图:只显示红 / 绿的「价格 涨跌幅」),名称与箭头默认关闭。④ <b>去掉「休市文字灰化 / 状态栏红点」</b>——纯文本标题做不到,改为 ⚠︎ + 悬停说明。⑤ <b>轮播改为固定宽度</b>——原先标的名称长短不一,切换时状态项宽度跳变,会把菜单栏里其他图标挤得左右抖动。⑥ <b>统计格数值恢复涨跌着色</b>——原型里 CSS 选择器误伤,今开 / 最高 / 最低显示成灰色小字,与「按相对昨收着色」的规格不符。</div>
        <div class="stage-cap" style="margin-top:12px">${TD.statusItem({ act: 'noop' })}<span class="hint" style="margin-left:10px">上面的状态项为「当前设置」实时预览(受「偏好设置 → 菜单栏」控制)</span></div>`;
    },
  });

  /* ================= Popover ================= */
  TD.reg({
    id: 'popover', group: G, title: 'Popover 速览', h1: 'Popover 速览卡片',
    lead: '点菜单栏状态项弹出的轻量卡片:搜索 → 分组芯片 → 自选简表 → 状态栏。适合"瞄一眼"。宽度固定 344。',
    render() {
      const st = ST();
      return `<div class="grid" style="grid-template-columns:372px 1fr;gap:24px"><div><div class="stage" style="padding:24px 14px;min-height:560px;display:flex;justify-content:center">${TD.popoverHtml()}</div><div class="stage-cap">↑ 完整交互(可搜索、切分组、悬停展开、右键)</div></div>
        <div><h3 style="margin:0 0 8px">状态变体</h3><div class="grid g3" style="gap:12px;align-items:start">
          <div><div class="stage" style="padding:14px 8px;pointer-events:none">${TD.popoverHtml({ minimal: true, query: '' })}</div><div class="stage-cap">极简模式(30 高 · 仅名称与涨跌幅)</div></div>
          <div><div class="stage" style="padding:14px 8px;pointer-events:none">${TD.popoverHtml({ query: 'gz' })}</div><div class="stage-cap">搜索态:本地自选 + 在线结果</div></div>
          <div><div class="stage" style="padding:14px 8px;pointer-events:none">${TD.popoverHtml({ items: [] })}</div><div class="stage-cap">分组为空</div></div></div>
        <div style="height:18px"></div>${tbl(['区域', '行为'], [['搜索框', '输入即查:拼音首字母 / 中文 / 代码;本地自选即时匹配(≤4 条)+ 在线结果;右侧 + 添加到当前分组,已添加显示 ✓;清除按钮 / Esc 回到列表'], ['右上两个按钮', '打开主面板;开关悬浮迷你窗(⌥⌘F),开启态高亮'], ['分组芯片', '横向滚动;当前项强调色底;切换时收起已展开行;<b>列表区高度固定</b>(取各分组中最多标的数,限制在 250–420pt,展开行预留 100pt),切换分组 / 展开行时窗口大小不变,内容在固定区域内滚动,不再跳动'], ['自选行', '名称 + 代码 + 类型标签 | 价格 | 涨跌幅徽章;已固定显示图钉;点击展开 / 收起分时缩略图 + 今开/最高/最低/成交额;再次点击收起'], ['右键行', '固定到菜单栏 · 加入悬浮窗 · 在主面板中查看 · 删除自选'], ['状态栏', '健康点(绿/红)· 最近刷新时间 · 刷新间隔 · 当前数据源 | 偏好设置 | 退出程序']])}</div></div>` +
        tips(['在搜索框输入 <code class="k">gzmt</code>、<code class="k">byd</code>、<code class="k">600</code> 试试拼音与代码匹配,点 + 添加', '点击任一行看展开效果,再点收起(悬停只高亮)', `开关「Popover 极简模式」(当前${st.prefs.popoverMinimal ? '开' : '关'}):${TD.sw('prefs.popoverMinimal')}`]);
    },
  });

  /* ================= 主窗口 ================= */
  TD.reg({
    id: 'main', group: G, title: '主窗口(侧栏+详情)', h1: '主窗口:侧栏 + 详情',
    lead: '深度查看。<b>左侧布局有 3 套候选方案,见「待确认 → 主窗口布局方案」</b>(此处默认展示三栏方案)。左侧自选分类(过滤 / 拖拽排序 / 右键 / 设置入口),右侧按品种类型展示不同详情:A 股显示五档盘口,指数显示指数概览,期货显示合约信息。',
    enter() { ST().settings = false; },
    render() {
      const st = ST(); const kinds = [['sh600519', 'A 股(五档)'], ['sh000001', 'A 股指数'], ['gDJIA', '全球指数'], ['fuGC00Y', '外盘期货'], ['fuAU0', '国内期货'], ['tvXAU', '现货黄金'], ['sh588170', 'ETF']];
      return `<div class="row wrap" style="margin-bottom:12px;gap:14px"><span class="muted">品种类型</span><div class="seg">${kinds.map(([id, t]) => `<button class="${st.sel === id && !st.settings ? 'on' : ''}" data-act="selectItem" data-arg="${id}">${t}</button>`).join('')}</div></div>
        <div class="row wrap" style="margin-bottom:14px;gap:14px"><span class="muted">图表状态</span>${TD.seg('viewState', [['normal', '交易中'], ['pre', '集合竞价'], ['lunch', '午休'], ['post', '盘后'], ['closed', '周末休市'], ['holiday', '节假日休市'], ['loading', '加载中'], ['fail', '加载失败'], ['qfail', '行情失败'], ['empty', '未选中']])}</div>
        ${TD.mainWindow({ height: 700 })}
        ${sec('标注与交互规格', '', tbl(['#', '区域', '设计与交互', 'MyGO 组件'], [
          [num(1), '窗口工具栏', '+ 添加自选(弹出搜索层)· 管理分组(sheet)· 显示/隐藏侧栏;图标按钮聚焦无蓝色焦点环', 'ui.Toolbar · ui.Popover · ui.Dialog'],
          [num(2), '过滤框', '过滤名称/代码/拼音;有内容时出现清除按钮,过滤态下禁用拖拽排序;无结果显示空提示', 'ui.SearchField'],
          [num(3), '分组头', '名称 + 数量;右键:重命名… · 设为当前添加分组 · 删除分组(至少保留 1 个)', 'ui.SidebarSection · Element.ContextMenu'],
          [num(4), '自选行', '名称(+图钉)/代码 | 价格 / 涨跌幅,涨跌着色;选中=强调色底白字,窗口失焦=灰底;价格变动行闪色;<b>拖拽</b>排序(组内/跨组);右键:固定 · 悬浮窗 · 置顶 · 移到末尾 · 移动到分组 · 删除', 'ui.SidebarItem · Drag/OnDrop'],
          [num(5), '设置按钮(侧栏底部栏)', '侧栏底部固定一条 40pt 栏:左侧 28pt「调节」图标按钮 + 右侧「N 个标的 · M 个分组」;不再悬浮覆盖列表(旧的玻璃圆钮会盖住最后一行且灰蒙蒙);有新版本右上红点;⌘, 全局打开', 'ui.Button · ui.Stack'],
          [num(6), '价格区', '46pt 大价格 + 涨跌额/幅;右侧行情时间 + 数据源;价格变化闪色', 'ui.Text · s.Dynamic'],
          [num(7), '统计格', '4 列;只展示有数据的字段;最高/最低/今开按相对昨收着色', 'Grid(s.Columns/Repeat)'],
          [num(8), '图表切换', '分时 / 日K / 周K / 月K;悬停十字光标;切换品种自动回到分时;失败显示重试', 'ui.Segmented · ui/chart'],
          [num(9), '右侧面板', '宽 236:A 股/ETF=五档盘口 + 买卖盘占比条;指数=概览(区间位置、较开盘、振幅、交易时段、数据源);期货=合约信息', 'ui.Column + 自绘条'],
        ]))}`;
    },
  });

  /* ================= 偏好设置 ================= */
  TD.reg({
    id: 'settings', group: G, title: '偏好设置', h1: '偏好设置',
    lead: '保留原版「分组式表单」结构与全部设置项,整窗显示(左侧分类导航 + 右侧内容,滚动时导航高亮)。所有开关实时生效(拖动「背景不透明度」可看到悬浮窗预览同步变化)。',
    enter() { ST().settings = true; },
    render() {
      const st = ST(); st.settings = true;
      return `<div class="grid" style="grid-template-columns:minmax(0,1fr) 330px;gap:20px;align-items:start"><div>${TD.mainWindow({ height: 760 })}</div>
        <div><div class="card" style="position:sticky;top:70px"><b>实时预览区</b><p class="muted" style="font-size:12px;margin:4px 0 12px">改动设置时,观察这里的变化</p>
          <div class="stage" style="padding:14px;display:grid;gap:12px;justify-items:start"><div style="width:100%;border-radius:8px;overflow:hidden"><div class="mbar" style="position:relative;justify-content:flex-end;height:28px">${TD.statusItem({ act: 'noop' })}</div></div>${TD.floatHtml({ static: true })}</div>
          <p class="hint" style="margin-top:12px">菜单栏状态项与悬浮窗随设置同步</p>
          <hr style="border:0;border-top:.5px solid var(--sep);margin:14px 0"><b>演示用快捷入口</b><div class="col" style="margin-top:8px">
          <button class="btn" data-act="jump" data-arg="sec-src">看数据源状态与故障模拟</button><button class="btn" data-act="jump" data-arg="sec-update">看软件更新区域</button><button class="btn" data-act="toggle" data-k="prefs.floatingVisible">${st.prefs.floatingVisible ? '关闭' : '打开'}悬浮窗(设置同步)</button></div></div></div></div>` +
        sec('设置项清单', '', tbl(['分区', '设置项', '默认', '影响范围'], [
          ['刷新', '交易时段刷新间隔 3/5/10 秒', '3', '调度器;午休固定 1 分钟,休市不轮询;睡眠/锁屏/屏保暂停;低电量/高热间隔翻倍'],
          ['外观', '红涨绿跌 / 摸鱼模式(⌥⌘M)/ 主题', '开 / 关 / 跟随系统', '全局语义色;摸鱼模式不进入备份'],
          ['菜单栏', '显示内容(指定标的/轮播/仅图标)· 显示哪一只 · 显示信息 · 名称标识 · 涨跌箭头 · 图标着色 · 菜单栏标的(≤5)· Popover 极简', '指定标的 / 上证指数 / 价格+涨跌幅 / 名称 / 开 / 关 / 上证指数 / 关', '状态项与 Popover'],
          ['悬浮窗', '显示 · 形态 · 不透明度 30–100% · 移出淡化 · 穿透锁定 · 监控标的', '关 / 列表 / 85% / 开 / 关 / 空', '悬浮窗;穿透锁定用 ⌥⌘L 解除'],
          ['通用', '开机自启 · 全局快捷键(只读说明)', '关', '登录项;快捷键<b>新增可录制</b>(优化项)'],
          ['数据源', '各源延迟 / 成功率 / 熔断状态(只读)', '—', '新增「模拟故障」仅用于原型演示'],
          ['备份', '导出 / 导入(合并或替换,可选含偏好)', '—', '自选与偏好 JSON'], ['更新', '自动检查 · 检查 / 安装 / 跳过', '开', 'MyGO Updater'], ['关于', '版本 · 作者 · 简介 · 协议 · 项目地址', '—', '—'],
        ])) +
        `<div class="note"><b>相对原版的体验优化(请确认):</b>① 整窗设置:左侧分类导航随滚动高亮,长表单不再要滚动找项;② 快捷键由只读文字改为可点击录制(ui.ShortcutRecorder),并检测冲突;③ 备份导入错误给出原因与处理建议;④ 删除非空分组前二次确认。</div>`;
    },
  });

  /* ================= 悬浮迷你窗 ================= */
  TD.reg({
    id: 'floating', group: G, title: '悬浮迷你窗', h1: '悬浮迷你窗',
    lead: '始终置顶的毛玻璃小窗,三种形态:胶囊(单只轮换)、迷你列表(点击行展开分时,双击开详情)、卡片(大价格 + 走势)。鼠标悬停出现「分类」与「关闭」,分类面板在左侧滑出。',
    render() {
      const p = ST().prefs; const cap = (title, html, desc) => `<div><div class="stage" style="min-height:210px;display:flex;align-items:center;justify-content:center;padding:20px 10px">${html}</div><div class="stage-cap"><b>${title}</b> · ${desc}</div></div>`;
      return `<div class="row" style="margin-bottom:14px;gap:14px"><span class="muted">当前形态</span>${TD.seg('prefs.floatingStyle', [['capsule', '胶囊'], ['list', '迷你列表'], ['card', '卡片']])}<span class="muted">不透明度</span><input type="range" class="slider" min="30" max="100" value="${p.opacity}" data-bind="prefs.opacity" data-live="1" data-unit="%" style="width:150px"><span class="num muted" data-val="prefs.opacity">${p.opacity}%</span><span class="muted">淡化</span>${TD.sw('prefs.fade')}<span class="muted">穿透锁定</span>${TD.sw('prefs.clickThrough')}</div>
        <div class="grid g3">${cap('胶囊 232×34', TD.floatHtml({ style: 'capsule', static: true }), '点击轮换下一只;双击打开详情')}${cap('迷你列表 280 × n×30', TD.floatHtml({ style: 'list', static: true }), '点击行展开分时 + 4 项统计;双击打开主窗口')}${cap('卡片 206×132', TD.floatHtml({ style: 'card', static: true }), '点击轮换,双击打开详情')}</div>
        <h3 style="margin:22px 0 8px">完整交互(分类面板)</h3><div class="stage" style="min-height:300px;display:flex;align-items:flex-start;justify-content:center;padding-top:40px">${TD.floatHtml()}</div>
        <div class="stage-cap">将鼠标移到悬浮窗上 → 右上出现「分类」「关闭」→ 点「分类」→ 左侧滑出面板(默认 / 全部 / 各分组,当前项打勾并显示数量)→ 可连续切换,鼠标离开 0.6 秒后自动收起。选择会被记住,与主面板的分组选择互不影响。</div>` +
        sec('规格', '', tbl(['项', '说明'], [['置顶 / 无边框', 'Frameless + Transparent + AlwaysOnTop,圆角 12,0.5px 白 16% 描边;不出现在 Dock / Cmd-Tab'], ['材质', 'macOS 26 Liquid Glass(VibrancyGlassClear);低版本磨砂;不透明度由设置决定'], ['拖动与记忆', '<b>按住鼠标即可拖动</b>(行 / 胶囊 / 卡片任意位置,移动超过 4pt 判定为拖动;未超过则按单击处理,松开时才触发展开);位置(左上角锚点)持久化;主窗口的位置 / 大小(含全屏前的尺寸)、悬浮窗的位置(记的是卡片左上角,分类面板展开时窗口向左加宽不影响)与形态、主窗口上次选中的品种、Popover 上次停留的分组,下次启动都原样恢复(窗口所在显示器被拔掉时自动回到主屏可见区域)'],['分类面板','直接展开全部分类(全部 + 每个分组),有多少列多少,不出现滚动条;窗口高度随分类数增长,超出屏幕高度时才压缩行高'], ['淡化', '鼠标移出后不透明度 72%;可关'], ['穿透锁定', 'IgnoreMouseEvents=true,点击穿过窗口;⌥⌘L 解除(锁定态用虚线描边提示)'], ['监控标的', '优先「手动勾选」,否则跟随分组;分类面板可切换 默认 / 全部 / 分组;最多 8 行'], ['双击行 / 卡片', '打开主窗口并定位到该品种'], ['右键', '形态 ▸ · 穿透锁定 · 移出后淡化 · 打开主面板 · 偏好设置 · 关闭悬浮窗'], ['空态', '「暂无标的,请先添加自选」/「该分类暂无标的」'], ['老板键 ⌥⌘H', '一键隐藏 / 恢复所有窗口(含悬浮窗)']])) +
        `<div class="note">${p.clickThrough ? '当前已开启穿透锁定:列表中的虚线描边即锁定提示(原型里仍可操作,真实应用中点击会穿透)。' : '提示:打开「穿透锁定」可预览锁定态的描边。'}</div>`;
    },
  });

  /* ================= 弹层与对话框 ================= */
  TD.reg({
    id: 'overlays', group: G, title: '弹层与对话框', h1: '弹层、对话框与菜单',
    lead: '点击下面的按钮在页面上打开真实弹层(Esc 或点遮罩关闭)。所有弹层规格与 MyGO 的 Dialog / AlertDialog / Popover / ContextMenu / Toast 一一对应。',
    render() {
      const b = (act, text, extra = '') => `<button class="btn" data-act="${act}" ${extra}>${text}</button>`;
      return `<div class="grid g2">
        <div class="card"><b>管理分组 · Sheet</b><p class="muted" style="font-size:12px">新建 / 重命名(行内直接编辑)/ 删除 / 拖拽排序;至少保留一个分组。</p>${b('openGroups', '打开管理分组')}</div>
        <div class="card"><b>重命名分组 · Alert</b><p class="muted" style="font-size:12px">单行输入 + 取消/确定;Enter 确认,Esc 取消。</p>${b('askRename', '重命名「自选A」', 'data-arg="g1"')}</div>
        <div class="card"><b>删除分组 · 破坏性 Alert</b><p class="muted" style="font-size:12px">非空分组二次确认(新增);删除按钮为危险红色。</p>${b('askDelGroup', '删除「期货」分组', 'data-arg="g4"')}</div>
        <div class="card"><b>导入备份 · Dialog</b><p class="muted" style="font-size:12px">选择文件后展示摘要,选择 合并 / 替换,可选含偏好设置。</p>${b('importBackup', '打开导入对话框')}</div>
        <div class="card"><b>Toast 反馈</b><p class="muted" style="font-size:12px">操作结果:添加、移动、固定、导出…</p>${b('toast', '触发 Toast', 'data-arg="已添加「宁德时代」到「自选A」"')}</div>
        <div class="card"><b>右键菜单</b><p class="muted" style="font-size:12px">在下面的示例行上右键。</p><div class="srow" data-ctx="item:sh600519" style="background:var(--card)"><div class="l"><div class="nm">贵州茅台</div><div class="cd">600519</div></div><div class="r">${TD.qtext('sh600519', 'price')}<small>${TD.qtext('sh600519', 'pct')}</small></div></div></div></div>` +
        sec('规格', '', tbl(['类型', '尺寸 / 规则', '关闭方式'], [['Sheet(管理分组)', '380×420,标题栏右侧「完成」(默认按钮,Enter),底部新建输入', 'Esc / 完成 / 点遮罩'], ['Alert(重命名)', '宽 280,居中标题 + 说明 + 输入 + 双按钮', 'Esc=取消;点遮罩不关闭'], ['Alert(破坏性)', '主按钮危险色且不是默认按钮;Enter 触发"取消"更安全', 'Esc=取消'], ['Dialog(导入)', '宽 420,摘要卡 + 单选 + 复选 + 底部按钮', 'Esc / 取消'], ['Popover(添加自选)', '宽 340,头部选分组 + 搜索框 + 300 高结果区;打开即聚焦', '点外部 / Esc'], ['菜单', '圆角 10,毛玻璃;选中行强调色;子菜单向右展开;危险项红色', '选择后 / 点外部 / Esc'], ['Toast', '底部居中,2.6s', '自动']])) + TD.modalHtml('site');
    },
  });

  /* ================= 更新流程 ================= */
  TD.reg({
    id: 'update', group: G, title: '在线更新', h1: '在线更新流程与界面',
    lead: '原版自写了 GitHub Release 下载 + SHA-256 + 代码签名 + 脚本替换。MyGO 自带带签名的 Updater 与 Sparkle 风格更新窗口,重构后直接使用它,删除自研安装脚本。',
    render() {
      const states = [['idle', '空闲'], ['checking', '检查中'], ['upToDate', '已是最新'], ['available', '发现新版本'], ['downloading', '下载中'], ['verifying', '校验中'], ['installing', '安装中'], ['failed', '失败']];
      const save = ST().update; const tiles = states.map(([s, t]) => { ST().update = { s, p: 46, skipped: save.skipped }; const h = TD.updateRows(); return `<div class="state-tile"><h5>${t}</h5><div style="padding:0"><div class="fgrp" style="border-radius:0">${h}</div></div></div>`; }).join(''); ST().update = save;
      return `<div class="steps" style="margin-bottom:8px"><div class="step start"><b>检查</b>启动后 + 每 6 小时;或手动</div><span class="arrow">→</span><div class="step"><b>发现新版本</b>展示说明(Markdown)</div><span class="arrow">→</span><div class="step"><b>下载</b>进度条</div><span class="arrow">→</span><div class="step"><b>校验</b>签名(Ed25519)</div><span class="arrow">→</span><div class="step"><b>替换并重启</b>失败回滚</div><span class="arrow">→</span><div class="step end"><b>完成</b></div></div>
        <div class="row" style="margin:14px 0">${TD.sw('prefs.autoUpdate')}<span>自动检查更新</span><span class="spacer"></span><button class="btn primary" data-act="checkUpdate">走一遍真实流程(设置页内)</button></div>
        <h3 style="margin:18px 0 8px">设置页里的 8 种状态</h3><div class="grid g2">${tiles}</div>
        <h3 style="margin:22px 0 8px">更新窗口(updater.Plugin,Sparkle 风格)</h3><div class="stage" style="display:flex;justify-content:center;padding:36px"><div class="win" style="width:520px"><div class="win-bar"><div class="tl"><i></i><i></i><i></i></div><span class="win-title">软件更新</span></div><div style="padding:22px;display:flex;gap:18px"><div style="width:64px;height:64px;border-radius:15px;background:linear-gradient(135deg,#ff5e57,#ff9500);display:grid;place-items:center;color:#fff;font-weight:800;font-size:22px;flex:none">TD</div><div style="flex:1"><b style="font-size:15px">TrendDash ${TD.newVersion} 现已推出</b><div class="muted" style="margin:4px 0 10px">您当前使用的是 ${TD.version}。</div><div class="notes-box" style="margin:0 0 14px;max-height:120px"><b>更新说明</b><br>• 原生 MyGO 重构,内存降低约 60%<br>• 分时图与 K 线改用 GPU 自绘<br>• 悬浮窗分类面板展开不再抖动</div><div class="row"><button class="btn">跳过此版本</button><button class="btn">稍后提醒</button><span class="spacer"></span><button class="btn primary">安装并重启</button></div></div></div></div></div>` +
        tips(['点击「走一遍真实流程」后,到「偏好设置」页观察:检查 → 发现新版本 → 安装(下载进度 → 校验 → 安装)', '侧栏底部设置按钮的红点在"发现新版本"时出现']);
    },
  });

  /* ================= 异常与边界 ================= */
  TD.reg({
    id: 'states', group: G, title: '异常与边界状态', h1: '异常、空与边界状态',
    lead: '把"不是正常行情"的所有情形集中设计:休市、全部数据源失败、离线、睡眠暂停、首次使用空自选、搜索无结果、导入错误、老板键。',
    render() {
      const tile = (t, body) => `<div class="state-tile"><h5>${t}</h5><div>${body}</div></div>`;
      const foot = (dot, txt) => `<div class="pop-foot" style="border:.5px solid var(--sep);border-radius:8px"><span class="dot ${dot}"></span>${txt}</div>`;
      return `<div class="grid g3">
        ${tile('① 休市', `<div class="row"><b style="font-size:20px" class="num up">1312.97</b><span class="tag">已收盘</span></div><div class="muted" style="font-size:12px;margin-top:6px">时间显示「已收盘 15:00:00 · 休市」;不再轮询;菜单栏照常显示收盘价(不加标记);图表保留当日走势。</div>`)}
        ${tile('② 数据源全部熔断', foot('bad', '行情暂不可用 · 3 秒后重试') + `<div class="muted" style="font-size:12px;margin-top:8px">全部熔断时 fail-open(仍尝试请求);界面保留最后一次数据,Popover 状态点变红;菜单栏文字末尾加 ⚠︎,悬停提示说明原因。</div>`)}
        ${tile('③ 离线', foot('', '离线 · 显示 14:32:10 的数据') + `<div class="muted" style="font-size:12px;margin-top:8px">网络恢复自动刷新;已有数据时同样在菜单栏文字末尾加 ⚠︎。</div>`)}
        ${tile('④ 睡眠 / 锁屏 / 屏保', foot('warn', '已暂停(锁屏)· 解锁后立即刷新') + `<div class="muted" style="font-size:12px;margin-top:8px">调度器暂停;低电量 / 高热时刷新间隔翻倍并在状态栏提示「省电」。</div>`)}
        ${tile('⑤ 首次使用 · 空自选', `<div style="text-align:center;padding:6px 0">${I('star', 30)}<div style="margin:6px 0 10px">还没有自选</div><div class="row wrap" style="justify-content:center"><span class="chip">+ 上证指数</span><span class="chip">+ 纳斯达克</span><span class="chip">+ 纽约金</span></div></div><div class="muted" style="font-size:12px">默认预置「自选A / 贵金属 / 全球指数」三个分组;上证指数默认固定到菜单栏,装完即见行情。</div>`)}
        ${tile('⑥ 搜索无结果', `<div class="pop-empty" style="height:auto;padding:6px 0">${I('search', 22)}<br>没有找到「zzzz」<br><span class="faint">试试拼音首字母(GZMT)、中文名或 6 位代码</span></div>`)}
        ${tile('⑦ 分时加载失败', `<div style="text-align:center;color:var(--t2);padding:4px 0">${I('warn', 22)}<br>分时加载失败<br><span class="faint" style="font-size:11px">2 / 4 / 8 / 16 / 20 秒指数退避自动重试</span><br><button class="btn sm" style="margin-top:6px">立即重试</button></div>`)}
        ${tile('⑧ 无成交量 / 无字段', `<div class="muted" style="font-size:12.5px">韩国指数等免费源没有成交量:统计格与量能区<b>整块隐藏</b>,不显示「--」。</div>`)}
        ${tile('⑨ 老板键 ⌥⌘H', `<div class="muted" style="font-size:12.5px;margin-bottom:8px">一键隐藏所有窗口(含悬浮窗、Popover、Dock 图标),再按一次恢复原位。</div><button class="btn" data-act="bossDemo">演示:按下老板键</button>`)}
        </div>` +
        sec('导入备份错误提示', '点击按钮会跳到偏好设置页,在「备份与迁移」里看到对应提示。', `<div class="row wrap">${[['notbackup', '不是备份文件'], ['newer', '来自更新版本'], ['big', '文件过大'], ['ok', '成功(含忽略项)']].map(([k, t]) => `<button class="btn" data-act="setBackupMsg" data-arg="${k}">${t}</button>`).join('')}</div>`) +
        sec('数据源高可用 · 故障模拟器', '点「模拟故障」让某个数据源持续失败:连续 3 次失败 → 熔断 30 秒 → 半开探测 → 恢复;"当前"标记会自动切到下一个最优源。', `<div class="fgrp" data-prov-list style="max-width:760px">${TD.provHtml()}</div><div class="note" style="max-width:760px"><b>路由算法(沿用现版):</b>能力过滤 → 覆盖度排序 → 健康评分 latency×(1+5×failureRate) 升序 → 熔断 → 首选源 1.2 秒未返回则对冲请求 → 数据校验(prevClose&gt;0、分时非空)→ 缺失品种最多 3 轮补查。</div>`);
    },
  });
  TD.actions.bossDemo = () => {
    const o = document.createElement('div'); o.className = 'backdrop fixed'; o.style.cssText = 'background:#000;flex-direction:column;color:#888;font-size:13px;gap:8px'; o.innerHTML = '<div>⌥⌘H 老板键已触发:所有窗口、悬浮窗与菜单栏文字已隐藏</div><div style="font-size:11px">点击任意处 / 再按 ⌥⌘H 恢复</div>'; o.onclick = () => o.remove(); document.body.appendChild(o);
  };
})();
