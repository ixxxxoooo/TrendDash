/* ==========================================================
   pages_ds.js — 设计规范(Design System)页面:
   色彩 / 字体 / 间距圆角材质 / 图标 / 组件库 / 图表 / 动效
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon; const ST = () => TD.state;
  const tbl = (heads, rows) => `<table class="tbl"><thead><tr>${heads.map((h) => `<th>${h}</th>`).join('')}</tr></thead><tbody>${rows.map((r) => `<tr>${r.map((c) => `<td>${c}</td>`).join('')}</tr>`).join('')}</tbody></table>`;
  const sw = (c, label) => `<span style="display:inline-flex;align-items:center;gap:6px"><i style="width:16px;height:16px;border-radius:5px;background:${c};border:.5px solid rgba(128,128,128,.4);display:inline-block"></i><code class="k">${label || c}</code></span>`;
  const sec = (h, sub, body) => `<section class="sec"><h2>${h}</h2>${sub ? `<p class="sub">${sub}</p>` : ''}${body}</section>`;
  const go = (s) => `<code class="k">${s}</code>`;
  TD.tbl = tbl; TD.sec = sec; TD.swatch = sw; TD.go_ = go;

  /* ================= 色彩 ================= */
  TD.reg({
    id: 'ds-color', group: '设计规范', title: '色彩 Color', h1: '色彩规范',
    lead: '沿用 TrendDash 现有的「红涨绿跌」金融语义,并补全浅色 / 深色 / 摸鱼三套取值。所有颜色以语义 token 命名,界面只引用 token,不直接写色值;MyGO 侧落到自定义 Theme(light / dark 两套)。',
    render() {
      const neutral = [
        ['--win 窗口背景', '主窗口详情区、设置页', '#FFFFFF', '#1E1E20', 'Palette.Background'],
        ['--side 侧栏背景', '主窗口侧栏(macOS 用毛玻璃 Vibrancy)', '#ECECEF', '#2A2A2D', 'Palette.Surface / Vibrancy'],
        ['--card 卡片底', '统计格、五档/指数/合约面板、表单分组', 'rgba(0,0,0,.04)', 'rgba(255,255,255,.06)', 'Palette.SurfaceHover(叠加)'],
        ['--chip 控件底', '搜索框、分段控件、胶囊分组、图标按钮', 'rgba(0,0,0,.06)', 'rgba(255,255,255,.09)', 'Palette.Surface'],
        ['--hover 悬停', '行悬停、按钮悬停', 'rgba(0,0,0,.07)', 'rgba(255,255,255,.10)', 'Palette.SurfaceHover'],
        ['--sel 失焦选中', '窗口失焦时侧栏选中行', 'rgba(0,0,0,.09)', 'rgba(255,255,255,.14)', 'Palette.Selection(inactive)'],
        ['--sep 分隔线', '0.5px 分隔、卡片描边', 'rgba(0,0,0,.10)', 'rgba(255,255,255,.12)', 'Palette.Border'],
        ['--t1 主文字', '名称、数值', '#1D1D1F', '#F5F5F7', 'Palette.Text'],
        ['--t2 次文字', '代码、说明、坐标轴', 'rgba(60,60,67,.62)', 'rgba(235,235,245,.62)', 'Palette.TextMuted'],
        ['--t3 三级文字', '占位、时间轴、禁用', 'rgba(60,60,67,.32)', 'rgba(235,235,245,.32)', 'TextMuted @ 50%'],
      ].map((r) => [`<b>${r[0]}</b>`, r[1], sw(r[2]), sw(r[3]), go(r[4])]);
      const func = [
        ['--accent 强调色', '选中、主按钮、焦点环、链接、分类勾选', '#007AFF', '#0A84FF', 'Palette.Accent(跟随系统强调色 Preferences.Accent)'],
        ['--warn 均价/警告', '分时均价线、MA5、数据源降级', '#FF9500', '#FF9F0A', 'Palette.Warning(自定义)'],
        ['--danger 危险', '删除、熔断、更新红点、错误文案', '#FF3B30', '#FF453A', 'Palette.Danger'],
        ['--ok 成功', '数据源健康点、导入成功', '#28A745', '#32D74B', 'Palette.Success'],
      ].map((r) => [`<b>${r[0]}</b>`, r[1], sw(r[2]), sw(r[3]), go(r[4])]);
      const ud = [
        ['红涨绿跌 · 浅色', '#E02D33', '#14A154'], ['红涨绿跌 · 深色', '#FF5E57', '#33D178'], ['摸鱼 · 浅色', '#9E7A7A', '#758F80'], ['摸鱼 · 深色', '#9E8585', '#80998A'],
      ];
      const demo = (u, d, title) => `<div class="card" style="--up:${u};--down:${d}"><div class="muted" style="font-size:11px;margin-bottom:6px">${title}</div>
        <div class="row" style="gap:18px"><div><div style="font-size:26px;font-weight:700;color:var(--up)" class="num">1312.97</div><div class="num" style="color:var(--up);font-weight:600">+26.97 +2.10%</div></div><div><div style="font-size:26px;font-weight:700;color:var(--down)" class="num">3707.48</div><div class="num" style="color:var(--down);font-weight:600">-58.92 -1.59%</div></div></div>
        <div class="row" style="margin-top:10px"><span class="badge-chg" style="background:${u}">+2.10%</span><span class="badge-chg" style="background:${d}">-1.59%</span><span class="badge-chg" style="background:#8e8e93">0.00%</span></div></div>`;
      return sec('1. 中性色 / 表面', '决定窗口层级。浅色模式层级靠"白底 + 浅灰卡片",深色模式靠"提亮叠加"。', tbl(['Token', '用途', '浅色', '深色', 'MyGO 映射'], neutral)) +
        sec('2. 功能色', '', tbl(['Token', '用途', '浅色', '深色', 'MyGO 映射'], func)) +
        sec('3. 涨跌语义色(核心)', '语义只有 --up / --down / flat 三个。「红涨绿跌」开关只是交换 --up 与 --down 指向哪种色相;摸鱼模式则整体换成低饱和色并关闭闪色。所有价格、涨跌幅、徽章、分时线、K 线、五档柱都只引用语义色。',
          `<div class="grid g4">${demo('#e02d33', '#14a154', '红涨绿跌 · 浅色')}${demo('#ff5e57', '#33d178', '红涨绿跌 · 深色')}${demo('#9e7a7a', '#758f80', '摸鱼 · 浅色')}${demo('#14a154', '#e02d33', '绿涨红跌(反转)· 浅色')}</div>` +
          `<div style="margin-top:12px">${tbl(['场景', '--up(涨)', '--down(跌)', '规则'], ud.map((r) => [r[0], sw(r[1]), sw(r[2]), r[0].includes('摸鱼') ? '饱和度降到约 15%,关闭价格闪色' : '标准饱和度']).concat([['平盘(flat)', sw('#8E8E93'), sw('#8E8E93'), '文字用 --t2;徽章底色 #8E8E93']]))}</div>
           <div class="note">已落实到 Theme.swift 的取值;「反转」不影响摸鱼模式的低饱和规则。以上 4 种可在顶栏实时切换,整个原型随之变化。</div>`) +
        sec('4. 图表专用色', '', tbl(['名称', '色值', '用途'], [['分时线 / 面积', '= --up 或 --down(按最新价相对昨收)', '线宽 1.4,面积渐变 33% → 3% 透明度'], ['均价线', sw('#FF9500') + ' / ' + sw('#FF9F0A'), '线宽 1'], ['昨收 / 昨结基准线', '= --t2', '4/3 虚线 0.8'], ['MA5 / MA10 / MA20', sw('#FF9500') + ' ' + sw('#007AFF') + ' ' + sw('#AF52DE'), 'K 线均线,线宽 1'], ['十字光标', '= --t2', '3/3 虚线 0.6;K 线价位标签用 --accent 底']]));
    },
  });

  /* ================= 字体 ================= */
  TD.reg({
    id: 'ds-type', group: '设计规范', title: '字体 Typography', h1: '字体与数字规范',
    lead: '系统字体(macOS: SF Pro + 苹方)。金融界面的关键是"数字稳定":所有价格、涨跌幅、时间一律等宽数字(tabular),刷新时宽度不跳动。',
    render() {
      const rows = [
        ['Display 价格', 46, 700, '主窗口大价格', '<span class="num" style="font-size:46px;font-weight:700;letter-spacing:-1px;line-height:1.1">1312.97</span>'],
        ['Title 标题', 22, 700, '详情页标的名称', '<span style="font-size:22px;font-weight:700">贵州茅台</span>'],
        ['Headline 涨跌额', 18, 600, '主窗口涨跌额 / 幅(圆体)', '<span class="num up" style="font-size:18px;font-weight:600">+26.97 +2.10%</span>'],
        ['Price 卡片价', 25, 700, '悬浮卡片价格', '<span class="num" style="font-size:25px;font-weight:700">1312.97</span>'],
        ['Number 数值', 15, 600, '统计格数值', '<span class="num" style="font-size:15px;font-weight:600">75.38亿</span>'],
        ['Body 正文', 13, 400, '侧栏名称、表单、设置', '<span style="font-size:13px">侧栏条目名称 / 设置项</span>'],
        ['Row price 行价格', 13, 600, 'Popover 行价格 (14)、悬浮行 (12.5)', '<span class="num" style="font-size:13px;font-weight:600">3707.48</span>'],
        ['Caption 说明', 11, 400, '代码、字段名、脚注、坐标轴', '<span style="font-size:11px;color:var(--t2)">SH 600519 · 行情时间 15:34:59</span>'],
        ['Mini 微标', 9.5, 400, '悬浮窗最高/最低、K 线说明', '<span style="font-size:9.5px;color:var(--t2)">高 1317.76  低 1282.00</span>'],
      ];
      return sec('1. 字阶', '', tbl(['层级', '字号', '字重', '用途', '示例'], rows.map((r) => [`<b>${r[0]}</b>`, r[1] + ' pt', r[2], r[3], r[4]]))) +
        sec('2. 数字规则', '', `<div class="grid g2"><div class="card"><b>等宽数字(Tabular)</b><p class="muted">价格、涨跌额、涨跌幅、时间、成交量、统计格全部启用。对比:</p>
          <div class="row" style="gap:30px"><div><div class="hint" style="font-size:11px">等宽(✔)</div><div class="num" style="font-size:22px;font-weight:600;line-height:1.5">1111.11<br>8888.88<br>1212.12</div></div><div><div class="hint" style="font-size:11px">比例数字(✘ 刷新时抖动)</div><div style="font-size:22px;font-weight:600;line-height:1.5;font-variant-numeric:proportional-nums">1111.11<br>8888.88<br>1212.12</div></div></div></div>
          <div class="card"><b>格式化</b>${tbl(['类型', '规则', '示例'], [['价格', '按品种小数位(A 股 2、ETF 3、期货按合约)', '1312.97 / 0.838'], ['涨跌额', '带符号,与价格同小数位', '+26.97 / -58.92'], ['涨跌幅', '带符号,2 位小数 + %', '+2.10% / -1.59%'], ['成交额', '亿 / 万亿', '75.38亿'], ['成交量', '手 / 万手 / 亿股(全球指数以股计)', '5.77万手 / 2.98亿股'], ['缺失', '无数据字段整格隐藏,不显示 --', '—']])}</div></div>
          <div class="note warn"><b>MyGO 落地提示:</b>需要确认 MyGO 文本是否支持 OpenType <code class="k">tnum</code> 特性。若不支持,备选:① 价格区使用 SF Mono / 等宽字体;② 固定宽度容器 + 右对齐(Popover、悬浮窗已用固定宽度列);见「MyGO 开发映射 → 风险与待决策」。</div>`) +
        sec('3. 中文与西文混排', '', `<div class="card"><p style="margin:0">中文标的名称使用苹方;代码、价格用 SF Pro 数字。行高 1.3–1.5;名称过长以省略号截断(侧栏 / 悬浮窗行固定宽度 70pt)。<br><span class="muted">例:科创半导体… · 道琼斯 · 韩国KOSDAQ</span></p></div>`);
    },
  });

  /* ================= 布局 / 间距 / 圆角 / 材质 ================= */
  TD.reg({
    id: 'ds-layout', group: '设计规范', title: '布局·圆角·材质', h1: '间距、圆角、材质与窗口尺寸',
    lead: '4pt 栅格。圆角遵循 macOS 连续曲线(MyGO 的 s.Radius 在 macOS 上自带连续圆角)。窗口尺寸直接取自现有实现,保证重构后视觉一致。',
    render() {
      const space = [4, 8, 12, 16, 20, 24, 32].map((n) => `<div style="text-align:center"><div style="width:${n}px;height:${n}px;background:var(--accent);border-radius:3px;margin:0 auto 6px"></div><code class="k">${n}</code></div>`).join('');
      const rad = [['xs', 4, '行闪色'], ['sm', 6, '行选中、芯片'], ['md', 8, '搜索框、按钮'], ['lg', 10, '统计格'], ['xl', 12, '面板、悬浮窗、Popover'], ['win', 14, '窗口']].map(([n, r, u]) => `<div style="text-align:center"><div style="width:56px;height:56px;border:1.5px solid var(--accent);background:var(--accent-soft);border-radius:${r}px;margin:0 auto 6px"></div><code class="k">${n} ${r}</code><div class="hint" style="font-size:10.5px;margin-top:2px">${u}</div></div>`).join('');
      return sec('1. 间距 Spacing', '统一基数 4(对应 MyGO <code class="k">Theme.Space(n)</code>)。', `<div class="card row" style="gap:28px;align-items:flex-end">${space}</div>`) +
        sec('2. 圆角 Radius', '', `<div class="card row wrap" style="gap:26px">${rad}</div>`) +
        sec('3. 材质 Material', '三层:不透明内容层、Liquid Glass 浮层(Popover / 菜单 / 分类面板 / 悬浮窗)、着色玻璃(强调按钮)。macOS 26+ 用 <code class="k">glass.Glass</code> 绘制(磨砂 + 边缘折射 + 边沿高光),低版本 / 「降低透明度」回退为不透明表面。', `<div class="stage-wall"><div class="row wrap" style="gap:18px;align-items:center">
          <div class="glass-demo glass-regular">Regular · 磨砂提亮</div>
          <div class="glass-demo glass-clear" style="color:#fff">Clear · 通透</div>
          <div class="glass-demo glass-tint">Tint · 强调</div>
          <div class="glass-demo glass-regular" style="border-radius:50%;width:46px;height:46px;padding:0;justify-content:center">${I('gear', 16)}</div></div>
          <p style="margin:14px 0 0;color:#fff;font-size:12px;text-shadow:0 1px 2px rgba(0,0,0,.35)">点按任一玻璃:按下时略微变大(150ms Snappy),悬停点亮边沿。</p></div>` +
          tbl(['样式', '组成', '用在'], [['Regular', '背景渐变(顶 66% → 底 44% 白;深色 58% → 50% 灰)· blur 28 · 饱和 1.8 · 上沿 1px 高光 · 0.5px 描边 · 底部内侧弱光 · 左上镜面反光', 'Popover、右键菜单、分类面板、悬浮窗、图表提示、玻璃圆钮'], ['Clear', '白 22% → 8% · blur 6 · 上沿高光;几乎不改变透出内容的色调', '壁纸 / 图片之上的悬浮元素(悬浮窗可选)'], ['Tint', '强调色 78% → 58% + 白色高光', '醒目的主按钮(如「立即更新并重启」可选)'], ['降低透明度', '全部回退为 --win / --side 不透明表面 + 描边', '系统「降低透明度」开启时'], ['提高对比度', '边沿高光加强,不透明玻璃加描边', '系统「提高对比度」开启时']])) +
        sec('内容层与阴影', '', `<div class="card" style="background:var(--win)"><b>内容层 Opaque</b><p class="muted" style="margin:4px 0 0;font-size:12px">窗口详情区、设置表单。背景 --win,无模糊,无高光。</p></div>` +
          tbl(['阴影', '值', '用途'], [['--shadow-win', '0 22 60 / .22 + 0.5px 描边', '窗口'], ['--shadow-pop', '0 10 34 / .20 + 0.5px 描边', 'Popover、菜单、悬浮窗、对话框']])) +
        sec('4. 窗口与组件尺寸', '', tbl(['对象', '尺寸 / 规则', '来源'], [
          ['主窗口', '默认 1024×760,最小 820×560;侧栏 220–340(默认 250)可拖动分隔;详情区内边距 24', 'MainView / NavigationSplitView'],
          ['工具栏', '高 52;加号 / 分组管理 / 侧栏开关为 28×28 图标按钮;设置按钮在侧栏底部栏(28×28 图标按钮 + 标的计数,不悬浮)', 'MainView'],
          ['统计格', '4 列网格,间距 12;格内边距 9×12,圆角 10', 'StockDetailView'],
          ['图表 + 右侧面板', '图表自适应,右侧面板固定 236,间距 16;图表高 330(分时 70% + 量能 30%)', 'StockDetailView'],
          ['Popover', '宽 344;行高 46(极简 30);列表最大高 372;点击展开 92 分时区;搜索态高 344', 'PopoverView'],
          ['悬浮窗 · 胶囊', '232 × 34,圆角 12', 'FloatingLayout'], ['悬浮窗 · 列表', '宽 280,高 = min(n,8)×30 + 12;点击展开行再 +96', 'FloatingLayout'], ['悬浮窗 · 卡片', '206 × 132', 'FloatingLayout'],
          ['分类面板', '宽 132,在悬浮窗左侧展开;窗口先扩宽、面板再滑入,卡片位置不动', 'FloatingCategoryView'],
          ['设置表单', '分组式表单,最大宽 760,居中;行最小高 40;整窗显示,左侧分类导航 + 滚动高亮', 'SettingsView(优化)'],
        ]));
    },
  });

  /* ================= 品牌与图标(应用图标 / 菜单栏图标) ================= */
  TD.reg({
    id: 'ds-brand', group: '设计规范', title: '品牌与应用图标 Logo', h1: '品牌:应用图标与菜单栏图标',
    lead: '图形概念:「上行趋势线(Trend)+ 虚线基线(Dash)」。虚线就是分时图里的「昨收基线」,红色端点是最新价;整体深靛蓝圆角板,符合 macOS 图标网格。菜单栏图标取同一图形,做成 18pt 单色模板图标。Go 代码里的图标生成器使用与此处完全相同的坐标。',
    render() {
      const sizes = [[1024, '1024', '1x', 'icon_512x512@2x'], [512, '512', '', 'icon_512x512 / icon_256x256@2x'], [256, '256', '', 'icon_256x256 / icon_128x128@2x'], [128, '128', '', 'icon_128x128 / icon_64x64@2x'], [64, '64', '', 'icon_32x32@2x'], [32, '32', '', 'icon_32x32 / icon_16x16@2x'], [16, '16', '', 'icon_16x16']];
      const grid = (n, c) => Array.from({ length: n + 1 }, (_, i) => `<path d="M${i * 18 / n} 0V18M0 ${i * 18 / n}H18" stroke="${c}" stroke-width=".04"/>`).join('');
      const glyphBig = (bg, fg, extra = '') => `<div style="width:216px;height:216px;border-radius:10px;background:${bg};display:grid;place-items:center;position:relative"><svg width="216" height="216" viewBox="0 0 18 18" style="position:absolute;inset:0">${grid(18, 'rgba(120,120,140,.35)')}<rect x="1" y="1" width="16" height="16" fill="none" stroke="rgba(255,69,58,.6)" stroke-width=".06" stroke-dasharray=".3 .2"/></svg><div style="color:${fg};position:relative">${TD.glyph(216)}</div>${extra}</div>`;
      const bar = (dark, inner, label) => `<div style="display:inline-grid;gap:6px;justify-items:center"><div class="mbar-prev ${dark ? 'dark-bar' : ''}" style="height:30px;padding:0 10px">${inner}</div><span class="muted" style="font-size:11px">${label}</span></div>`;
      const g = (c) => `<span style="display:inline-flex;color:${c || 'inherit'}">${TD.glyph(18)}</span>`;
      return sec('1. 应用图标', '', `<div class="grid" style="grid-template-columns:auto 1fr;gap:24px;align-items:start">
        <div class="card" style="padding:24px;display:grid;place-items:center;background:var(--chip)"><div id="logoHero">${TD.logo(280)}</div></div>
        <div>${tbl(['要素', '规格'], [['画布', '1024 × 1024 px,透明背景;图形板 824 × 824(四周留白 100),圆角 185(22.5%)'], ['底板', '线性渐变 135°:#2A3C72 → #0A1128;顶部 330px 叠加白色 14% → 0% 高光'], ['趋势线', '白色,线宽 56,圆角端点/折点;节点 (236,626)(390,486)(498,566)(646,382)(772,292);起点 70% 不透明 → 终点 100%'], ['端点', '圆 r=64,#FF5468(A 股红,象征最新价);周围留 12px 隔离环(趋势线在此处断开)'], ['虚线基线', '6 段胶囊,线宽 22,白色 30%,y=735;对应分时图的「昨收基线」'], ['阴影', '向下 14px,高斯 σ=14,黑色 35%(烘焙进图标)'], ['为什么是红点', '红色同时是品牌色与「红涨」语义;图标不随用户的红绿偏好变化,保持识别稳定']])}</div></div>`) +
        sec('2. 尺寸阶梯与 .icns 对照', '同一份 1024 母版,由构建工具缩放生成各档尺寸;小尺寸(≤32)依然能辨认折线与红点。', `<div class="card" style="display:flex;gap:26px;align-items:flex-end;flex-wrap:wrap;background:var(--chip)">${[128, 64, 32, 16].map((s) => `<div style="display:grid;gap:6px;justify-items:center">${TD.logo(s)}<span class="muted num" style="font-size:11px">${s} px</span></div>`).join('')}<div style="margin-left:auto;display:flex;gap:12px;padding:14px;border-radius:14px;background:#1b1b1f;align-items:flex-end">${[64, 48, 32].map((s) => TD.logo(s)).join('')}<span style="color:#8e8e93;font-size:11px">深色背景</span></div></div>` + tbl(['母版/像素', '用途(.icns 条目)'], sizes.map((s) => [`<b class="num">${s[1]} px</b>`, s[3]]))) +
        sec('3. 菜单栏图标(模板图标)', '18pt 网格(@1x 18px / @2x 36px),<b>只用黑色 + alpha</b>,系统按菜单栏明暗自动变色,点击高亮时自动反白。不烘焙颜色。左图为 18pt 网格放大 12 倍,红色虚线为 1pt 安全边距。', `<div class="grid g2"><div class="card" style="display:flex;gap:18px;flex-wrap:wrap;align-items:center">${glyphBig('#fff', '#000')}${glyphBig('#2b2b2e', '#fff')}</div>
          <div>${tbl(['要素', '规格(18pt 网格坐标)'], [['折线', '线宽 1.7,圆角;(2.6,11.4)(6.2,8.0)(8.8,10.0)(12.2,5.8)(14.8,4.0)'], ['端点', '实心圆 r=2.0,圆心 (14.8,4.0);周围 r=3.0 隔离环(折线在此断开)'], ['虚线基线', '4 段胶囊,线宽 1.2,y=15;x 区间 [3.2,4.4] [7.0,8.2] [10.8,12.0] [14.6,15.8](圆角端点向外各 0.6)'], ['像素', '@2x 为 36×36 PNG,超采样 4 倍抗锯齿;MyGO 会把图高统一缩放到 18pt'], ['模板标志', 'SetIcon(png, template=true)']])}</div></div>`) +
        sec('4. 菜单栏中的状态', '', `<div class="card" style="display:flex;gap:22px;flex-wrap:wrap;align-items:flex-end">
          ${bar(false, g(), '浅色菜单栏')}${bar(true, g(), '深色菜单栏')}
          ${bar(false, `<span style="display:inline-flex;align-items:center;padding:2px 6px;border-radius:5px;background:var(--accent);color:#fff">${TD.glyph(18)}</span>`, '点击高亮(系统自动反白)')}
          ${bar(false, `<span style="opacity:.4;display:inline-flex">${TD.glyph(18)}</span>`, '禁用 / 休市')}
          ${bar(false, g('var(--up)'), '着色:上涨')}${bar(false, g('var(--down)'), '着色:下跌')}${bar(false, g('var(--t2)'), '着色:平盘 / 无数据')}
          ${bar(true, g('#ff6a6a'), '深色栏着色(提亮一档)')}</div>
          <div class="note"><b>规则:</b>仅「仅图标」模式显示这枚图标;选「指定标的 / 轮播」显示文字时<b>不显示任何图标</b>(见「菜单栏状态项」页)。着色为可选项,默认关闭以保持系统原生质感。</div>`) +
        sec('5. 使用规范', '', tbl(['', 'Do', "Don't"], [['应用图标', '保持圆角板与留白 100;只用提供的母版缩放', '不要自行加边框 / 文字 / 二次圆角;不要拉伸'], ['菜单栏图标', '单色模板、18pt、留 ≥1pt 边距', '不要放大于 18pt;不要使用彩色模板;文字模式下不要再叠图标'], ['颜色', '图标红点固定 #FF5468', '不要跟随「红涨绿跌」反转;菜单栏着色版才随偏好变化'], ['文件', 'resources/icon.png(1024 母版);菜单栏图标运行时由代码绘制,无资源文件', '']]));
    },
  });

  /* ================= 图标 ================= */
  TD.reg({
    id: 'ds-icons', group: '设计规范', title: '图标 Icons', h1: '图标规范',
    lead: '线性图标,1.8 描边,圆角端点,跟随文字色。macOS 优先使用 SF Symbols(MyGO sfsymbols 插件直接绘制系统符号);为跨平台保留 Lucide SVG 备选。原型中的内联 SVG 为示意。',
    render() {
      const list = [['plus', 'plus', '添加自选'], ['foldergear', 'folder.badge.gearshape', '管理分组'], ['sidebar', 'sidebar.left', '显示/隐藏侧栏'], ['sliders', 'slider.horizontal.3', '偏好设置'], ['pin', 'pin / pin.fill', '固定到菜单栏'], ['windows', 'rectangle.on.rectangle', '悬浮迷你窗'], ['window', 'macwindow', '打开主面板'], ['search', 'magnifyingglass', '搜索/过滤'], ['grid', 'square.grid.2x2', '悬浮窗分类'], ['x', 'xmark', '关闭 / 清除'], ['trash', 'trash', '删除'], ['grip', 'line.3.horizontal', '拖拽排序'], ['star', 'star', '空自选'], ['chart', 'chart.line.uptrend.xyaxis', '空状态'], ['antenna', 'antenna.radiowaves.left.and.right', '数据源'], ['link', 'link', '项目链接'], ['refresh', 'arrow.clockwise', '重试 / 刷新'], ['download', 'arrow.down.circle', '下载更新'], ['warn', 'exclamationmark.triangle', '失败 / 警告'], ['eyeoff', 'eye.slash', '老板键'], ['lock', 'lock', '穿透锁定'], ['keyboard', 'keyboard', '快捷键'], ['moon', 'moon', '深色'], ['sun', 'sun.max', '浅色']];
      return sec('图标库', '', `<div class="grid g5">${list.map(([k, sf, u]) => `<div class="card row" style="gap:12px;padding:12px"><span style="width:34px;height:34px;border-radius:9px;background:var(--chip);display:grid;place-items:center">${I(k, 18)}</span><div><b style="font-size:12px">${k}</b><div class="muted" style="font-size:10.5px">${sf}</div><div class="faint" style="font-size:10.5px">${u}</div></div></div>`).join('')}</div>`) +
        sec('尺寸与状态', '', tbl(['场景', '尺寸', '状态规则'], [['工具栏按钮', '图标 14 / 按钮 28×28 / 圆角 7', '默认:--chip 底;开启态(固定/加入悬浮窗):--accent-soft 底 + --accent 图标'], ['设置按钮(侧栏底部)', '图标 14 / 按钮 28×28 圆角 7,无玻璃底', '选中时底色 --accent-soft + 图标 --accent;有新版本右上角红点'], ['行内小图标(pin)', '8–9', '--t2;选中行为白色'], ['空状态', '22–40', '--t3 / --t2']])) +
        `<div class="note"><b>决策点:</b>SF Symbols 仅 macOS 可用(符合"当前只做 macOS 菜单栏应用"的定位);若后续要出 Windows/Linux 托盘版,统一切到 Lucide SVG(<code class="k">ui.Icon</code> 直接吃 SVG,颜色随文字)。</div>`;
    },
  });

  /* ================= 组件库 ================= */
  TD.reg({
    id: 'ds-components', group: '设计规范', title: '组件库 Components', h1: '组件库',
    lead: '所有组件都可交互。每个组件标注了对应的 MyGO 原生组件,开发阶段直接按此映射实现。',
    render() {
      const c = (title, mygo, body) => `<div class="card"><div class="row" style="margin-bottom:10px"><b>${title}</b><span class="spacer"></span><code class="k">${mygo}</code></div>${body}</div>`;
      const row = (inner) => `<div class="row wrap" style="gap:10px">${inner}</div>`;
      const sampleRow = (state) => {
        const sel = state === 'sel' ? ' sel' : ''; return `<div class="srow${sel}" style="${state === 'hover' ? 'background:var(--hover)' : ''}"><div class="l"><div class="nm">贵州茅台</div><div class="cd num">600519</div></div><div class="r"><span class="num up">1312.97</span><small class="num up">+2.10%</small></div></div>`;
      };
      return `<div class="grid g2">
      ${c('按钮 Button', 'ui.Button / ui.PrimaryButton', row('<button class="btn">默认</button><button class="btn primary">主要</button><button class="btn danger">危险</button><button class="btn plain">朴素</button><button class="btn" disabled>禁用</button><button class="btn sm">小号</button>'))}
      ${c('图标按钮 / 玻璃圆钮', 'ui.Toggle · glass 插件', row(`<button class="ibtn">${I('plus')}</button><button class="ibtn on">${I('pin')}</button><button class="ibtn glass" style="color:var(--t1)">${I('gear')}</button><button class="ibtn glass" style="color:var(--t1)">${I('gear')}<i class="reddot"></i></button><span class="hint">默认 / 开启 / 玻璃 / 带红点</span>`))}
      ${c('分段控件 Segmented', 'ui.Segmented', row(`${TD.seg('chartMode', [['minute', '分时'], ['kline_day', '日K'], ['kline_week', '周K'], ['kline_month', '月K']])}${TD.seg('prefs.refresh', [[3, '3 秒'], [5, '5 秒'], [10, '10 秒']])}`))}
      ${c('开关 / 滑块', 'ui.Switch / ui.Slider', row(`${TD.sw('redUp')}<span>红涨绿跌</span>${TD.sw('stealth')}<span>摸鱼模式</span><input type="range" class="slider" min="30" max="100" value="${ST().prefs.opacity}" data-bind="prefs.opacity" data-live="1" data-unit="%" style="width:140px"><span class="num muted" data-val="prefs.opacity">${ST().prefs.opacity}%</span>`))}
      ${c('搜索框 SearchField', 'ui.SearchField', `<label class="field">${I('search')}<input placeholder="过滤:名称 / 代码 / 拼音"></label><p class="hint" style="margin:8px 0 0">聚焦:白底 + 强调色描边 + 3px 柔光环</p>`)}
      ${c('芯片 / 标签 / 徽章', 'ui.Badge · 自绘', row(`<button class="chip on">自选A</button><button class="chip">贵金属</button><span class="kind">指数</span><span class="kind">期货</span><span class="kind">ETF</span><span class="pill">当前</span><span class="pill red">熔断中</span><span class="badge">3</span>`))}
      ${c('涨跌幅徽章', '自绘(s.Background)', row(`<span class="badge-chg up num">+2.10%</span><span class="badge-chg down num">-1.59%</span><span class="badge-chg flat num">0.00%</span><span class="hint">宽 62 · 圆角 6 · 白字 600</span>`))}
      ${c('状态点 / 进度 / 加载', 'ui.Spinner / ProgressBar / Meter', row(`<span class="dot ok"></span>健康 <span class="dot warn"></span>降级 <span class="dot bad"></span>熔断 <span class="spinner"></span> 加载中 <div class="progress" style="width:120px"><i style="width:62%"></i></div>`))}
      ${c('快捷键 / 提示', 'ui.ShortcutRecorder · Tooltip', row(`<kbd>⌥⌘F</kbd><kbd>⌥⌘L</kbd><kbd>⌥⌘H</kbd><kbd>⌥⌘M</kbd><kbd>⌘,</kbd><button class="ibtn tip" data-tip="悬停显示提示(0.6s 延迟)">${I('info')}</button>`))}
      ${c('侧栏行 Sidebar Row', 'ui.Sidebar / ui.List', `<div style="background:var(--side);padding:8px;border-radius:10px;width:250px">${sampleRow('')}${sampleRow('hover')}${sampleRow('sel')}<div class="srow"><div class="l"><div class="nm">上证指数 <span style="color:var(--t2)">${I('pin', 9)}</span></div><div class="cd num">000001</div></div><div class="r"><span class="num down">3707.48</span><small class="num down">-1.59%</small></div></div></div><p class="hint">默认 / 悬停 / 选中(强调色底白字)/ 已固定</p>`)}
      ${c('Popover 行', '自绘 + ui.List', `<div style="background:var(--glass);border-radius:10px;width:330px;overflow:hidden"><div class="prow"><div class="main"><div><div class="nm">贵州茅台</div><div class="cd">600519</div></div><span class="spacer"></span><div class="px num up">1312.97</div><div class="badge-chg num up">+2.10%</div></div></div><div class="prow min"><div class="main"><div class="nm">上证指数</div><span class="spacer"></span><div class="badge-chg num down">-1.59%</div></div></div></div><p class="hint">标准(46)/ 极简(30)</p>`)}
      ${c('统计格 Stat', '自绘', `<div class="stats" style="grid-template-columns:repeat(3,1fr);margin:0"><div class="stat"><span>最高</span><b class="up num">1317.76</b></div><div class="stat"><span>最低</span><b class="down num">1282.00</b></div><div class="stat"><span>成交额</span><b class="num">75.38亿</b></div></div>`)}
      ${c('表单行 Form Row', 'ui.Field + 分组容器', `<div class="fgrp"><div class="frm"><div class="lb">鼠标移出后淡化<small>悬浮窗不被操作时降低存在感</small></div><div class="ct">${TD.sw('prefs.fade')}</div></div><div class="frm"><div class="lb">形态</div><div class="ct">${TD.seg('prefs.floatingStyle', [['capsule', '胶囊'], ['list', '列表'], ['card', '卡片']])}</div></div></div>`)}
      ${c('右键 / 下拉菜单', 'Element.ContextMenu / ui.MenuButton', `<div class="ctx inline">${TD.menuHtml(TD.ctxMenus.item('sh600519'))}</div><p class="hint">在侧栏、Popover、悬浮窗行上右键即可打开同款菜单</p>`)}
      ${c('对话框 / 警示框', 'ui.Dialog / ui.AlertDialog', `<div class="row" style="align-items:flex-start;gap:14px"><div class="dialog alert" style="animation:none;box-shadow:var(--shadow-pop)"><h4>重命名分组</h4><p>输入新的名称</p><label class="field" style="margin-bottom:12px"><input value="自选A"></label><div class="row"><button class="btn" style="flex:1">取消</button><button class="btn primary" style="flex:1">确定</button></div></div>
        <div class="dialog alert" style="animation:none;box-shadow:var(--shadow-pop)"><h4>删除分组「期货」?</h4><p>组内 5 只自选将一并移除</p><div class="row"><button class="btn" style="flex:1">取消</button><button class="btn danger" style="flex:1">删除</button></div></div></div>`)}
      ${c('Toast', 'ctx.Toast(...)', `<button class="btn" data-act="toast" data-arg="已添加「宁德时代」到「自选A」">触发 Toast</button> <span class="hint">底部居中 · 2.6s 自动消失 · 圆角 12</span>`)}
      </div>`;
    },
  });

  /* ================= 图表 ================= */
  TD.reg({
    id: 'ds-chart', group: '设计规范', title: '图表 Charts', h1: '图表规范',
    lead: '分时图与 K 线图使用 MyGO 的 ui/chart(标尺、刻度、选择)+ Element.Draw 自绘。数据变化时绘制一次,鼠标悬停只更新十字光标,与 1.5.0 的性能优化目标一致。',
    render() {
      const ids = ['sh600519', 'gDJIA', 'fuGC00Y']; const cur = ST().dsSym || ids[0]; const mode = ST().dsChart || 'minute';
      const period = { k_day: 'day', k_week: 'week', k_month: 'month' }[mode];
      return `<div class="row" style="margin-bottom:12px"><div class="seg">${ids.map((i) => `<button class="${cur === i ? 'on' : ''}" data-act="set" data-k="dsSym" data-v="${i}">${TD.symbols[i].name}(${{ sh600519: 'A股', gDJIA: '指数', fuGC00Y: '期货' }[i]})</button>`).join('')}</div>
        ${TD.seg('dsChart', [['minute', '分时'], ['k_day', '日K'], ['k_week', '周K'], ['k_month', '月K']])}<span class="hint">悬停图表查看十字光标与提示</span></div>
        <div class="card"><div class="chart" data-chart="${period ? 'kline' : 'minute'}" data-sym="${cur}" ${period ? `data-period="${period}"` : ''} style="height:360px"></div></div>` +
        sec('1. 分时图规范', '', tbl(['元素', '规范'], [['布局', '价格区占 70%,时间轴一行,量能区占 30%;左 54 / 右 54 为刻度留白'], ['纵轴', '以昨收(昨结)为中心对称;左为价格(涨跌着色),右为涨跌幅;5 条虚线网格'], ['横轴', '由连续交易时段首尾相接(A 股 240 分钟、美股 390、国内期货含夜盘跨零点、外盘期货 06:00–05:00);只在时段边界标注时间'], ['线与面积', '线宽 1.4,颜色随最新价相对昨收的方向;面积渐变 33% → 3%'], ['均价线', '--warn,线宽 1'], ['最新点', '半径 3 实心圆'], ['量能', '每分钟一根;颜色 = 该分钟价格相对上一分钟的涨跌;左上角标最大量'], ['未走完品种', '右侧留白(如美股开盘中、外盘期货),不拉伸']])) +
        sec('2. K 线规范', '', tbl(['元素', '规范'], [['蜡烛', '实心;宽 = 步长 × 0.68;影线 1px;涨跌色按语义色'], ['均线', 'MA5 / MA10 / MA20,颜色见色彩页'], ['范围', '默认一屏 90 根,历史共约 600 根:拖动 / 横向滚动向前翻看,⌘+滚轮 / 双指捏合 / ± 按钮缩放(20–300 根),双击或「回到最新」复位;底部总览条显示当前窗口位置。日 K 取日线,周/月 K:新浪源只有日线 → 本地聚合;均线按完整历史计算,翻到哪里都连续,纵轴只按可见根数自适应'], ['顶部信息条', '默认显示末根;悬停显示该根的 日期、开高低收、涨跌幅、MA 值'], ['光标', '竖线 + 横线 + 右侧强调色价格标签'], ['刷新', '交易中每 60 秒;休市只取一次']])) +
        sec('3. 图表状态', '', `<div class="grid g3">
          <div class="state-tile"><h5>加载中</h5><div style="display:grid;place-items:center;height:130px;color:var(--t2)"><div style="text-align:center"><span class="spinner"></span><br><br>分时加载中…</div></div></div>
          <div class="state-tile"><h5>加载失败(指数退避 2/4/8/16/20s)</h5><div style="display:grid;place-items:center;height:130px;text-align:center;color:var(--t2)"><div>${I('warn', 24)}<br>分时加载失败<br><button class="btn sm" style="margin-top:8px">立即重试</button></div></div></div>
          <div class="state-tile"><h5>休市 / 无成交量</h5><div style="display:grid;place-items:center;height:130px;text-align:center;color:var(--t2);padding:0 12px"><div>量能区整块隐藏(如韩国指数无成交量);标题显示「已收盘 · 休市」</div></div></div></div>`) +
        sec('4. 迷你走势线 Sparkline', '用于悬浮窗行(38×16)、展开区(宽 × 58)、卡片(×40)。', `<div class="card row wrap" style="gap:28px">${['sh000001', 'sh600519', 'fuGC00Y', 'gN225'].map((id) => `<div><div class="muted" style="font-size:11px">${TD.symbols[id].name}</div>${TD.spark(id, { w: 38, h: 16 })}</div><div>${TD.spark(id, { w: 160, h: 58, fill: true, base: true, lw: 1.2 })}</div>`).join('')}</div>`);
    },
  });

  /* ================= 动效 ================= */
  TD.reg({
    id: 'ds-motion', group: '设计规范', title: '动效 Motion', h1: '动效与反馈',
    lead: '克制:只在"价格变化"与"展开收起"上用动效。全部尊重系统「减弱动态效果」(MyGO Preferences.ReduceMotion);摸鱼模式关闭价格闪色。',
    render() {
      return `<div class="grid g2"><div class="card"><b>价格闪色 Tick Flash</b><p class="muted">价格变化时所在行 / 价格背景短暂泛起涨跌色(30% → 0,600ms,ease-out)。</p>
        <div class="srow" style="background:var(--card);margin-bottom:8px" id="flashDemo"><div class="l"><div class="nm">贵州茅台</div><div class="cd num">600519</div></div><div class="r"><span class="num" id="fdPrice">1312.97</span><small class="num" id="fdPct">+2.10%</small></div></div>
        <div class="row"><button class="btn" data-act="flashDemo" data-arg="up">涨一笔</button><button class="btn" data-act="flashDemo" data-arg="down">跌一笔</button><span class="hint">摸鱼模式下无闪色</span></div></div>
        <div class="card"><b>点击展开 Click Expand</b><p class="muted">Popover / 悬浮列表:点一下才展开分时缩略图,鼠标划过只有底色高亮,不再触发展开(旧的悬停停留方案会让整列随鼠标上下抖动)。高度以弹簧直接动画到内容真实高度,内容被裁剪后再淡入,不会重排;同一时刻只展开一行,点另一行时上一行与新行同时收起 / 展开。数据在按下时就开始预加载。</p>
        <div style="background:var(--glass);border-radius:10px;overflow:hidden;width:300px">${['sh000001', 'sz399001'].map((id) => `<div class="frow"><div class="sum"><span class="nm">${TD.symbols[id].name}</span>${TD.spark(id, { w: 38, h: 16 })}<span class="px">${TD.qtext(id, 'price')}</span><span class="pc">${TD.qtext(id, 'pct')}</span></div><div class="exp"><div class="exp-in"><div class="exp-body">${TD.spark(id, { w: '100%', h: 58, fill: true, base: true, lw: 1.2 })}<div class="stats num"><div><span>今开</span>${TD.val(id, 'open')}</div><div><span>最高</span>${TD.val(id, 'high')}</div><div><span>最低</span>${TD.val(id, 'low')}</div><div><span>成交额</span>${TD.symbols[id].amt}</div></div></div></div></div></div>`).join('')}</div></div></div>` +
        sec('动效 Token', '原生用 MyGO 的弹簧 <code class="k">ui.Snappy</code>;原型里用 cubic-bezier(.22,1,.36,1) 近似同样的「先快后稳、几乎无回弹」体感。', tbl(['名称', '时长 / 曲线', '用途'], [['flash', '600ms ease-out', '价格变化闪色(摸鱼模式关闭)'], ['expand', '300ms Snappy,高度直接动画到内容真实高度(grid 0fr → 1fr / 原生 Height 过渡 + 裁剪)', 'Popover 行 / 悬浮行展开'], ['collapse', '220ms Snappy,延迟 100ms 开始(离开宽限)', '收起;鼠标斜着划过相邻行时不会来回抖'], ['dwell', 'Popover 350ms / 悬浮 250ms 后才展开;点击立即展开', '防止鼠标划过时列表抖动'], ['content-fade', '200ms,比容器晚 50ms 淡入', '展开内容先被裁剪、再淡入,文字不会在高度变化中重排'], ['preload', '悬停开始即加载分时数据(不等展开)', '展开时数据已就绪,不会「先空后跳」'], ['glass-press', '150ms Snappy,放大约 1.1pt', '玻璃按钮按下'], ['category-in', '窗口先扩宽,面板 200ms 从右滑入', '悬浮窗分类面板'], ['category-out', '鼠标离开 600ms 后收起', '悬浮窗分类面板'], ['fade', '180ms ease-out;未悬停不透明度 72%', '悬浮窗淡化'], ['theme', '280ms 整页交叉淡化', '浅色 / 深色 / 跟随系统切换'], ['toast', '220ms 淡入上移;停留 2.6s', '操作反馈'], ['dialog', '180ms 缩放 .96 → 1', '对话框 / 警示框'], ['rotate', '每 5 秒轮播一只', '菜单栏轮播'], ['chart-hover', '无动画,仅重绘光标', '图表悬停(性能)'], ['减弱动态效果', '位移 / 尺寸立即到位,仅保留 120ms 淡入淡出', '系统设置 → 辅助功能']]));
    },
  });
  TD.actions.flashDemo = (el) => {
    const row = TD.$('#flashDemo'); if (!row) return; const up = el.dataset.arg === 'up'; const p = TD.$('#fdPrice'), c = TD.$('#fdPct');
    p.textContent = up ? '1318.20' : '1306.40'; c.textContent = up ? '+2.51%' : '+1.59%'; p.className = c.className = 'num ' + (up ? 'up' : 'down');
    row.classList.remove('flash-up', 'flash-down'); void row.offsetWidth; if (!ST().stealth) row.classList.add(up ? 'flash-up' : 'flash-down');
  };
})();
