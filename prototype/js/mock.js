/* ==========================================================
   mock.js — 可复用的界面构件与交互动作:
   菜单栏状态项 / Popover / 主窗口(侧栏+详情+设置)/ 悬浮迷你窗 / 弹层
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const ST = () => TD.state; const I = TD.icon; const SY = (id) => TD.symbols[id];
  TD.version = '1.0.0'; TD.newVersion = '1.1.0';

  /* ---------- 通用小件 ---------- */
  const sw = (k, dis) => `<button class="switch ${TD.get(k) ? 'on' : ''}" ${dis ? 'disabled' : ''} data-act="toggle" data-k="${k}" role="switch" aria-checked="${!!TD.get(k)}"></button>`;
  const seg = (k, opts) => `<div class="seg">${opts.map(([v, t]) => `<button class="${String(TD.get(k)) === String(v) ? 'on' : ''}" data-act="set" data-k="${k}" data-v="${v}">${t}</button>`).join('')}</div>`;
  const kindTag = (s) => (TD.kindTag(s) ? `<span class="kind">${TD.kindTag(s)}</span>` : '');
  TD.sw = sw; TD.seg = seg;
  const tradeClock = () => TD.fmt.clock();

  /* ---------- 菜单栏状态项 ----------
     规则:文字模式只显示文字(不带图标);仅图标模式显示品牌图标(模板,可选按涨跌着色)。 */
  TD.trayModel = () => {
    const p = ST().prefs; const ids = p.pinned.filter((id) => SY(id));
    const content = ids.length ? p.trayContent : 'icon';
    const sym = ids.includes(p.traySymbol) ? p.traySymbol : ids[0];
    let show = null;
    if (content === 'symbol') show = sym;
    else if (content === 'rotate') show = ids[ST().menuIdx % ids.length];
    return { content, ids, sym, show };
  };
  TD.stiText = (id) => {
    const p = ST().prefs; const s = SY(id); const t = TD.cls(id, 'price');
    const lab = p.label === 'none' ? '' : (p.label === 'name' ? s.name : s.code);
    const arrow = p.trayArrow ? (t === 'up' ? '▲' : t === 'down' ? '▼' : '–') : '';
    const q = (k) => TD.qtext(id, k);
    const metric = { price_pct: `${q('price')} ${q('pct')}`, price: q('price'), pct: q('pct'), chg_pct: `${q('chg')} ${q('pct')}` }[p.trayMetric] || q('price');
    const stale = ST().health === 'stale' ? ' <span class="warnmk">⚠︎</span>' : '';
    return `<span>${lab ? `<span class="nm">${lab}</span> ` : ''}${arrow ? `<span class="arw ${t}">${arrow}</span> ` : ''}${metric}${stale}</span>`;
  };
  TD.stiInner = () => {
    const m = TD.trayModel(); const p = ST().prefs;
    if (m.content === 'icon') {
      const cls = p.trayTint && m.sym ? ' ar-' + TD.cls(m.sym, 'price') : '';
      return `<span class="gly${cls}">${TD.glyph(18)}</span>`;
    }
    // 轮播:把池内所有标的叠在同一格里,只显示当前那只,宽度取最宽者,切换时状态项不抖动(原生实现用等宽空格补齐)。
    if (m.content === 'rotate' && m.ids.length > 1) return `<span class="stack">${m.ids.map((id) => `<span class="${id === m.show ? '' : 'inv'}">${TD.stiText(id)}</span>`).join('')}</span>`;
    return TD.stiText(m.show);
  };
  TD.statusItem = (o = {}) => `<div class="sti mono-mode ${o.on ? 'on' : ''}" data-sti="1" data-act="${o.act || 'toggle'}" ${o.act ? '' : 'data-k="popOpen"'} data-ctx="sti:x" title="${TD.trayTip()}">${TD.stiInner()}</div>`;
  TD.trayTip = () => (ST().health === 'stale' ? '行情暂不可用 · 显示 14:32:10 的数据&#10;' : '') + (ST().prefs.pinned.filter((id) => SY(id)).map((id) => `${SY(id).name}  ${TD.val(id, 'price')}  ${TD.val(id, 'pct')}`).join('&#10;') || 'TrendDash');
  TD.refreshSti = () => TD.$$('[data-sti]').forEach((el) => { el.innerHTML = TD.stiInner(); el.title = TD.trayTip().replace(/&#10;/g, '\n'); });

  /* ---------- 搜索结果(Popover 与"添加自选"共用) ---------- */
  TD.searchHtml = (query, gid) => {
    const inList = new Set(TD.allItems()); const all = Object.values(SY ? TD.symbols : {}).filter((s) => TD.match(query, s));
    const local = all.filter((s) => inList.has(s.id)).slice(0, 4); const remote = all.filter((s) => !inList.has(s.id)).slice(0, 6);
    if (!all.length) return `<div class="pop-empty"><div>${I('search', 22)}<br>没有找到「${TD.esc(query)}」<br><span class="faint">试试拼音首字母(GZMT)、中文名或 6 位代码</span></div></div>`;
    const row = (s, done) => `<div class="sr"><div><div class="nm">${s.name} ${kindTag(s)}</div><div class="cd">${s.mkt} ${s.code}</div></div><span class="spacer"></span>${done ? '<span class="go done" title="已在自选">✓</span>' : `<button class="go" data-act="addSym" data-arg="${s.id}" data-g="${gid}" title="添加到自选">+</button>`}</div>`;
    return (local.length ? `<div class="sr-sec">自选中</div>${local.map((s) => row(s, true)).join('')}` : '') + (remote.length ? `<div class="sr-sec">搜索结果(腾讯 / 新浪 / 东财)</div>${remote.map((s) => row(s, false)).join('')}` : '');
  };

  /* ---------- Popover ---------- */
  TD.popoverHtml = (o = {}) => {
    const st = ST(), P = st.pop, min = o.minimal != null ? o.minimal : st.prefs.popoverMinimal; const query = o.query != null ? o.query : P.query;
    const g = st.groups.find((x) => x.id === P.groupId) || st.groups[0]; const items = o.items || (g ? g.items : []);
    const rows = items.map((id) => {
      const s = SY(id), open = P.expanded === id; const pin = st.prefs.pinned.includes(id) ? `<span style="font-size:8px;color:var(--t2)">${I('pin', 9)}</span>` : '';
      return `<div class="prow ${min ? 'min' : ''} ${open ? 'open' : ''}" data-act="popExpand" data-arg="${id}" data-ctx="item:${id}"><div class="main">
        <div style="min-width:0"><div class="nm">${s.name}${pin}</div>${min ? '' : `<div class="cd">${s.code} ${kindTag(s)}</div>`}</div><span class="spacer"></span>
        ${min ? '' : `<div class="px">${TD.qtext(id, 'price')}</div>`}<div class="badge-chg num ${TD.cls(id, 'pct')}" data-q="pct:${id}">${TD.val(id, 'pct')}</div></div>
        <div class="exp"><div class="exp-in"><div class="exp-body">${TD.spark(id, { w: '100%', h: 58, fill: true, base: true, lw: 1.2 })}<div class="stats"><div><span>今开</span>${TD.val(id, 'open')}</div><div><span>最高</span>${TD.val(id, 'high')}</div><div><span>最低</span>${TD.val(id, 'low')}</div><div><span>成交额</span>${s.amt || '--'}</div></div></div></div></div></div>`;
    }).join('');
    const body = query.trim()
      ? `<div class="pop-list" style="height:344px">${TD.searchHtml(query, g.id)}</div>`
      : `<div class="pop-chips">${st.groups.map((x) => `<button class="chip ${x.id === g.id ? 'on' : ''}" data-act="popGroup" data-arg="${x.id}">${x.name}</button>`).join('')}</div>` +
        (items.length ? `<div class="pop-list">${rows}</div>` : `<div class="pop-empty"><div>${I('star', 22)}<br>该分组还没有自选,在上方搜索并点击 + 添加</div></div>`);
    return `<div class="popover" style="width:344px"><div class="pop-tool"><label class="field">${I('search')}<input data-bind="pop.query" value="${TD.esc(query)}" placeholder="搜索 代码 / 名称 / 拼音">${query ? `<span class="clr" data-act="set" data-k="pop.query" data-v="">${I('x')}</span>` : ''}</label>
      <button class="ibtn tip" data-tip="打开主面板" data-act="gotoPage" data-arg="main">${I('window')}</button><button class="ibtn tip ${st.prefs.floatingVisible ? 'on' : ''}" data-tip="悬浮迷你窗 ⌥⌘F" data-act="toggle" data-k="prefs.floatingVisible">${I('windows')}</button></div>
      ${body}<div class="pop-foot"><span class="dot ${TD.prov.every((p) => p.br === 'open') ? 'bad' : 'ok'}"></span><span class="num" data-clock>${tradeClock()}</span><span>· 每 ${st.prefs.refresh} 秒</span><span>· ${TD.activeSrc()}</span><span class="spacer"></span>
      <button class="ibtn tip" data-tip="偏好设置" style="width:22px;height:22px;background:none" data-act="gotoSettings">${I('sliders')}</button><button class="btn plain sm" data-act="toast" data-arg="退出程序(原型演示)">退出程序</button></div></div>`;
  };

  /* ---------- 悬浮迷你窗 ---------- */
  TD.floatHtml = (o = {}) => {
    const p = ST().prefs; const style = o.style || p.floatingStyle; const ids = o.ids || TD.floatSymbols(); const F = ST().float;
    const cyc = ids.length ? ids[F.cycle % ids.length] : null; const cls = ['float', style, p.fade ? 'fade' : '', p.clickThrough ? 'lock' : '', F.catOpen ? 'catopen' : ''].join(' ');
    let inner;
    if (!ids.length) inner = `<div style="padding:18px;font-size:11px;color:var(--t2);text-align:center">${p.floatingGroup == null ? '暂无标的,请先添加自选' : '该分类暂无标的'}</div>`;
    else if (style === 'capsule') inner = `<div class="sum" style="display:contents" data-act="floatCycle"><span class="nm">${SY(cyc).name}</span><span class="px">${TD.qtext(cyc, 'price')}</span><span class="pc">${TD.qtext(cyc, 'pct')}</span></div>`;
    else if (style === 'card') { const s = SY(cyc); inner = `<div data-act="floatCycle" style="height:100%"><div class="t"><b>${s.name}</b><span class="num">${s.code}</span></div><div class="p"><span class="px">${TD.qtext(cyc, 'price')}</span><span class="c">${TD.qtext(cyc, 'pct')}<br>${TD.qtext(cyc, 'chg')}</span></div>${TD.spark(cyc, { w: '100%', h: 40, fill: true, lw: 1.2 })}<div class="hl num"><span>高 ${TD.val(cyc, 'high')}</span><span>低 ${TD.val(cyc, 'low')}</span></div></div>`; }
    else inner = ids.map((id) => { const s = SY(id); const open = F.open === id; return `<div class="frow ${open ? 'open' : ''}" data-ctx="item:${id}" data-act="floatExpand" data-dact="openDetail" data-arg="${id}"><div class="sum"><span class="nm">${s.name}</span>${TD.spark(id, { w: 38, h: 16 })}<span class="px">${TD.qtext(id, 'price')}</span><span class="pc">${TD.qtext(id, 'pct')}</span></div>
      <div class="exp"><div class="exp-in"><div class="exp-body">${TD.spark(id, { w: '100%', h: 58, fill: true, base: true, lw: 1.2 })}<div class="stats num"><div><span>今开</span>${TD.val(id, 'open')}</div><div><span>最高</span>${TD.val(id, 'high')}</div><div><span>最低</span>${TD.val(id, 'low')}</div><div><span>成交额</span>${s.amt || '--'}</div></div></div></div></div></div>`; }).join('');
    const cat = F.catOpen && !o.static ? `<div class="catpanel">${[[null, '默认', TD.floatSymbols.length], ['all', '全部', TD.allItems().length], ...ST().groups.map((g) => [g.id, g.name, g.items.length])].map(([v, t, n]) => `<div class="ci" data-act="floatGroup" data-arg="${v}"><span class="ck">${p.floatingGroup === v ? '✓' : ''}</span>${t}<span class="n">${v === null ? '' : n}</span></div>`).join('')}</div>` : '';
    return `<div class="fwrap" data-floating data-ctx="float:x">${cat}<div class="${cls}">${inner}${o.static ? '' : `<div class="fbtns"><button class="fbtn tip" data-tip="分类" data-act="floatCat">${I('grid', 9)}</button>${style !== 'capsule' ? `<button class="fbtn" data-act="floatClose" title="关闭">✕</button>` : ''}</div>`}</div></div>`;
  };

  /* ---------- 详情:五档 / 指数概览 / 合约信息 ---------- */
  function orderBook(id) {
    const s = SY(id), q = TD.q[id]; const r = TD.rng(TD.hash(id + 'ob')); const tick = Math.pow(10, -s.dec); const sell = [], buy = [];
    for (let i = 1; i <= 5; i++) { sell.push([q.price + tick * i, Math.round(r() * 30 + 1)]); buy.push([q.price - tick * i, Math.round(r() * 30 + 1)]); }
    const mx = Math.max(...sell.map((x) => x[1]), ...buy.map((x) => x[1])); const sv = sell.reduce((a, b) => a + b[1], 0), bv = buy.reduce((a, b) => a + b[1], 0);
    const rowH = (lab, p, v, c) => `<div class="ob"><span class="muted">${lab}</span><b class="${c}">${p.toFixed(s.dec)}</b><em>${v}</em><i class="bar ${c}" style="width:${(v / mx) * 70}%"></i></div>`;
    return `<div class="panel"><h5>五档盘口<small>价格 / 手</small></h5>${sell.slice().reverse().map((x, i) => rowH('卖' + (5 - i), x[0], x[1], 'up')).join('')}<div class="hr"></div>${buy.map((x, i) => rowH('买' + (i + 1), x[0], x[1], 'down')).join('')}
      <div style="display:flex;justify-content:space-between;font-size:10.5px;margin:10px 0 4px"><span class="up">买盘 ${Math.round((bv / (bv + sv)) * 100)}%</span><span class="down">卖盘 ${Math.round((sv / (bv + sv)) * 100)}%</span></div><div style="display:flex;height:4px;border-radius:4px;overflow:hidden"><i style="flex:${bv};background:var(--up)"></i><i style="flex:${sv};background:var(--down)"></i></div></div>`;
  }
  function indexInfo(id) {
    const s = SY(id), q = TD.q[id], se = TD.series(id); const pos = ((q.price - q.low) / ((q.high - q.low) || 1)) * 100;
    return `<div class="panel"><h5>指数概览</h5><div class="ib-row" style="font-size:10.5px"><span>${TD.fmt.price(q.low, s.dec)}</span><span class="faint">日内区间位置</span><span>${TD.fmt.price(q.high, s.dec)}</span></div><div class="rangebar"><i style="left:${pos}%"></i></div>
      <div class="ib-row"><span>较开盘</span>${TD.qtext(id, 'pct')}</div><div class="ib-row"><span>较前收</span>${TD.qtext(id, 'chg')}</div><div class="ib-row"><span>日内振幅</span><b>${TD.val(id, 'amp')}</b></div><div class="ib-row"><span>市场</span><b>${s.kind === 'gindex' ? '全球指数' : 'A 股指数'}</b></div><div class="ib-row"><span>代码</span><b>${s.code}</b></div>
      <div class="hr"></div><div class="hint" style="margin-bottom:4px;font-size:11px">交易时段(交易所当地时间)</div>${se.ax.sess.map((t) => `<div class="num" style="font-size:12px">${t}</div>`).join('')}<div class="hr"></div><div style="font-size:11px;color:var(--t2)">数据源</div><b style="font-size:12px">东财 · 新浪 · 腾讯 · 雅虎</b>
      <div class="faint" style="font-size:10.5px;margin-top:6px">指数没有五档盘口;涨跌幅按前收盘价计算,没有数据的字段已隐藏。</div></div>`;
  }
  function futureInfo(id) {
    const s = SY(id), se = TD.series(id);
    return `<div class="panel"><h5>合约信息</h5><div class="ib-row"><span>交易所</span><b>${s.ex || s.mkt}</b></div><div class="ib-row"><span>合约</span><b>${s.code}</b></div><div class="ib-row"><span>昨结算</span><b class="num">${TD.val(id, 'prev')}</b></div>${s.oi && s.oi !== '--' ? `<div class="ib-row"><span>持仓量</span><b>${s.oi}</b></div>` : ''}
      <div class="hr"></div><div style="font-size:11px;color:var(--t2);margin-bottom:4px">交易时段</div>${se.ax.sess.map((t) => `<div class="num" style="font-size:12px">${t}</div>`).join('')}<div class="hr"></div><div class="faint" style="font-size:10.5px">涨跌幅按昨结算价计算;没有数据的字段已隐藏。免费数据源不提供期货五档盘口。</div></div>`;
  }

  /* ---------- 详情页 ---------- */
  TD.detailHtml = () => {
    const st = ST(); const id = st.sel; const vs = st.viewState;
    if (!id || !SY(id) || vs === 'empty') return `<div class="empty-detail"><div>${I('chart', 40)}<br><br>在左侧选择一只自选股</div></div>`;
    const s = SY(id); const k = s.kind; const fut = k === 'future'; const prevT = fut ? '昨结' : '昨收'; const closed = vs === 'closed';
    const stat = (t, v, cls) => `<div class="stat"><span>${t}</span><b class="${cls || ''}">${v}</b></div>`;
    const cells = [stat('今开', TD.qtext(id, 'open'), ''), stat(prevT, TD.val(id, 'prev')), stat('最高', TD.qtext(id, 'high')), stat('最低', TD.qtext(id, 'low'))];
    if (s.vol && s.vol !== '--') cells.push(stat('成交量', s.vol)); if (s.amt) cells.push(stat('成交额', s.amt)); if (fut && s.oi && s.oi !== '--') cells.push(stat('持仓量', s.oi)); if (s.turn) cells.push(stat('换手率', s.turn)); cells.push(stat('振幅', TD.val(id, 'amp')));
    const mode = st.chartMode; const period = { kline_day: 'day', kline_week: 'week', kline_month: 'month' }[mode];
    let overlay = '';
    if (vs === 'loading') overlay = `<div class="state"><div><span class="spinner"></span><br><br>${period ? 'K 线' : '分时'}加载中…</div></div>`;
    if (vs === 'fail') overlay = `<div class="state"><div>${I('warn', 26)}<br><br>${period ? 'K 线' : '分时'}加载失败(腾讯、新浪均无响应)<br><span class="faint">将在 8 秒后自动重试(退避 2/4/8/16/20 秒)</span><br><br><button class="btn" data-act="retryChart">立即重试</button></div></div>`;
    const side = k === 'stock' || k === 'etf' ? orderBook(id) : (k === 'cnindex' || k === 'gindex') ? indexInfo(id) : futureInfo(id);
    return `<div class="dh1"><h2>${s.name}</h2><span class="cd num">${s.mkt} ${s.code}</span>${kindTag(s)}<div class="acts"><button class="ibtn tip ${st.prefs.pinned.includes(id) ? 'on' : ''}" data-tip="固定到菜单栏显示" data-act="togglePin" data-arg="${id}">${I('pin')}</button><button class="ibtn tip ${st.prefs.floatingSymbols.includes(id) ? 'on' : ''}" data-tip="加入悬浮迷你窗" data-act="toggleFloat" data-arg="${id}">${I('windows')}</button></div></div>
      <div class="pricerow"><span class="big-wrap" style="border-radius:8px"><span class="big num">${TD.qtext(id, 'price')}</span></span><div class="chg num">${TD.qtext(id, 'chg')}<br>${TD.qtext(id, 'pct')}</div>
        <div class="meta"><span class="num">${closed ? '已收盘 15:00:00 · 休市' : '行情时间 <span data-clock>' + tradeClock() + '</span>'}</span><small>${I('antenna', 11)} ${s.src || TD.activeSrc()}</small></div></div>
      <div class="stats">${cells.join('')}</div>
      <div class="dcols"><div class="chartcol"><div class="chart-head">${seg('chartMode', [['minute', '分时'], ['kline_day', '日K'], ['kline_week', '周K'], ['kline_month', '月K']])}
        ${period ? TD.klCtlHtml(id, period) : ''}<div class="legend">${period ? `<span><i style="background:var(--warn)"></i>MA5</span><span><i style="background:var(--accent)"></i>MA10</span><span><i style="background:#af52de"></i>MA20</span>` : `<span><i style="background:${TD.cls(id, 'price') === 'down' ? 'var(--down)' : 'var(--up)'}"></i>分时</span><span><i style="background:var(--warn)"></i>均价</span><span><i style="background:var(--t2)"></i>${prevT}</span>`}</div></div>
        <div class="chart" data-chart="${period ? 'kline' : 'minute'}" data-sym="${id}" ${period ? `data-period="${period}"` : ''}>${overlay}</div></div><div class="side">${side}</div></div>`;
  };

  /* ---------- 设置表单 ---------- */
  const frm = (lb, desc, ct) => `<div class="frm"><div class="lb">${lb}${desc ? `<small>${desc}</small>` : ''}</div><div class="ct">${ct || ''}</div></div>`;
  const fsec = (id, title, body) => `<section class="fsec" id="${id}"><h4>${title}</h4><div class="fgrp">${body}</div></section>`;
  const pinned = (ids, act) => ids.length ? ids.map((id) => `<span class="pinrow">${SY(id).name} <span class="muted num">${SY(id).code}</span><button data-act="${act}" data-arg="${id}">${I('x', 12)}</button></span>`).join('') : '<span class="faint">未设置</span>';
  const SL = (key) => ({ idle: '', checking: '', upToDate: '', available: '', downloading: '', verifying: '', installing: '', failed: '' }[key]);
  void SL;
  TD.updateRows = () => {
    const u = ST().update; const last = '上次检查 ' + new Date().toLocaleString('zh-CN', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
    const head = frm('当前版本', '', `<span class="muted">${TD.version}</span>`) + frm('自动检查更新', '启动后与每 6 小时检查 GitHub 最新正式版', sw('prefs.autoUpdate'));
    switch (u.s) {
      case 'checking': return head + frm('状态', '', '<span class="spinner"></span><span class="muted">正在检查…</span>');
      case 'upToDate': return head + frm(`已是最新版本(${last})`, '', '<button class="btn" data-act="checkUpdate">再次检查</button>');
      case 'available': return head + frm('发现新版本', '', `<b style="color:var(--accent)">${TD.newVersion}</b>`) + `<div class="notes-box"><b>${TD.newVersion} 更新说明</b><br>• 新增:原生 MyGO 重构,内存占用降低约 60%<br>• 改进:分时图与 K 线改用 GPU 自绘<br>• 修复:悬浮窗分类面板展开时卡片抖动</div>` +
        frm('', '', `<button class="btn primary" data-act="installUpdate">立即更新并重启</button><button class="btn" data-act="skipUpdate">跳过此版本</button><button class="btn plain" data-act="toast" data-arg="已在浏览器打开发布页">查看发布页</button>`);
      case 'downloading': return head + frm(`正在下载 ${TD.newVersion}`, '', `<div class="progress" style="width:140px"><i style="width:${u.p}%"></i></div><span class="num muted" style="width:36px;text-align:right">${Math.round(u.p)}%</span>`);
      case 'verifying': return head + frm(`正在校验 ${TD.newVersion}`, 'SHA-256 与 Ed25519 签名', '<span class="spinner"></span>');
      case 'installing': return head + frm(`正在安装 ${TD.newVersion}`, '', '<span class="spinner"></span><span class="muted">应用即将重启…</span>');
      case 'failed': return head + `<div class="frm" style="flex-direction:column;align-items:flex-start"><div style="color:var(--danger);font-size:12.5px">签名校验失败:下载内容与发布者公钥不匹配,已保持当前版本不变。</div><div class="row"><button class="btn" data-act="toast" data-arg="已在 Finder 中显示">在 Finder 中显示新版本</button><button class="btn" data-act="checkUpdate">重试</button><button class="btn plain" data-act="toast" data-arg="已在浏览器打开下载页">手动下载</button></div></div>`;
      default: return head + frm('尚未检查', '', '<button class="btn" data-act="checkUpdate">检查更新</button>');
    }
  };
  // 偏好设置 → 菜单栏:显示内容决定后续行是否出现(文字模式不显示图标)。
  const menubarRows = (p) => {
    const ids = p.pinned.filter((id) => SY(id)); const m = TD.trayModel();
    const symPick = m.content === 'symbol' || (m.content === 'icon' && p.trayTint);
    const contentHint = !ids.length ? '还没有菜单栏标的:在标的上点图钉即可加入,此时仅显示图标。' : m.content === 'icon' ? '只显示 TrendDash 图标,不占用菜单栏宽度。' : m.content === 'rotate' ? (ids.length > 1 ? '每 5 秒切换下一只菜单栏标的。' : '至少固定 2 只才会轮播,当前只显示这一只。') : '固定显示你指定的那一只。';
    return frm('预览', '与菜单栏实时一致', `<div class="mbar-prev">${TD.statusItem({ act: 'noop' })}</div>`) +
      frm('显示内容', contentHint + '显示文字时不再附带图标。', seg('prefs.trayContent', [['symbol', '指定标的'], ['rotate', '轮播'], ['icon', '仅图标']])) +
      (symPick && ids.length ? frm(m.content === 'icon' ? '着色依据' : '显示哪一只', '只能从下面的「菜单栏标的」里选', seg('prefs.traySymbol', ids.map((id) => [id, SY(id).name]))) : '') +
      (m.content !== 'icon' ? frm('显示信息', '', seg('prefs.trayMetric', [['price_pct', '价格 + 涨跌幅'], ['price', '价格'], ['pct', '涨跌幅'], ['chg_pct', '涨跌额 + 涨跌幅']])) +
        frm('名称标识', '', seg('prefs.label', [['name', '名称'], ['code', '代码'], ['none', '不显示']])) +
        frm('涨跌箭头 ▲▼', '文字已按涨跌着色;再叠一个箭头,不依赖颜色也能看出方向(色盲友好)', sw('prefs.trayArrow'))
        : frm('图标随涨跌着色', '开:图标按所选标的涨跌显示红 / 绿;关:跟随系统菜单栏的黑 / 白', sw('prefs.trayTint'))) +
      frm('菜单栏标的(最多 5 只)', '轮播与「指定标的」都从这里选;在任意标的上点图钉即可加入', pinned(p.pinned, 'togglePin')) +
      frm('Popover 极简模式(仅名称与涨跌幅)', '', sw('prefs.popoverMinimal'));
  };
  TD.settingsHtml = () => {
    const p = ST().prefs; const bm = ST().backupMsg;
    const jumps = [['sec-refresh', '刷新'], ['sec-look', '外观'], ['sec-menubar', '菜单栏'], ['sec-float', '悬浮窗'], ['sec-general', '通用'], ['sec-src', '数据源'], ['sec-backup', '备份'], ['sec-update', '更新'], ['sec-about', '关于']];
    const keys = [['⌥⌘F', '显示 / 隐藏悬浮窗'], ['⌥⌘L', '悬浮窗穿透锁定开关'], ['⌥⌘H', '老板键:一键隐藏 / 恢复所有窗口'], ['⌥⌘M', '摸鱼模式开关'], ['⌘,', '打开偏好设置(应用内任意窗口)']];
    return `<div class="settings"><div class="jump">${jumps.map(([i, t]) => `<button class="chip" data-act="jump" data-arg="${i}">${t}</button>`).join('')}</div>` +
      fsec('sec-refresh', '刷新', frm('交易时段刷新间隔', '交易时间(9:15–11:30、13:00–15:05)按此间隔刷新;午休每 1 分钟;盘后与夜间不后台轮询,仅在打开界面时请求一次。系统睡眠、锁屏、屏保时自动暂停。', seg('prefs.refresh', [[3, '3 秒'], [5, '5 秒'], [10, '10 秒']])) + frm('当前状态', '', `<span class="muted num">每 ${p.refresh} 秒 · 更新于 <span data-clock>${tradeClock()}</span></span>`)) +
      fsec('sec-look', '外观', frm('红涨绿跌(A 股习惯)', p.redUp ? '上涨显示红色,下跌显示绿色' : '已反转:上涨显示绿色,下跌显示红色', sw('redUp')) + frm('摸鱼模式(⌥⌘M 一键切换)', '涨跌色降为低饱和灰调、关闭价格变动闪色,整体不再醒目;红涨绿跌的方向习惯保持不变。', sw('stealth')) + frm('外观主题', '跟随系统外观,也可手动指定', seg('theme', [['system', '跟随系统'], ['light', '浅色'], ['dark', '深色']]))) +
      fsec('sec-menubar', '菜单栏', menubarRows(p)) +
      fsec('sec-float', '悬浮迷你窗', frm('显示悬浮窗', '', sw('prefs.floatingVisible')) + frm('形态', '', seg('prefs.floatingStyle', [['capsule', '胶囊'], ['list', '迷你列表'], ['card', '卡片']])) +
        frm('背景不透明度', '', `<input type="range" class="slider" min="30" max="100" value="${p.opacity}" style="width:200px" data-bind="prefs.opacity" data-live="1" data-unit="%"><span class="num muted" style="width:40px" data-val="prefs.opacity">${p.opacity}%</span>`) +
        frm('鼠标移出后淡化', '', sw('prefs.fade')) + frm('穿透锁定(点击穿过悬浮窗,⌥⌘L 解除)', '', sw('prefs.clickThrough')) + frm('悬浮窗监控的标的', '为空则取当前分组前 6 只', pinned(p.floatingSymbols, 'toggleFloat'))) +
      fsec('sec-general', '通用', frm('开机自启', '通过系统登录项注册', sw('prefs.launchAtLogin')) + frm('全局快捷键', '', `<div style="text-align:right;font-size:12px;color:var(--t2);line-height:1.8">${keys.map(([k, t]) => `<kbd>${k}</kbd> ${t}`).join('<br>')}</div>`)) +
      fsec('sec-src', '行情数据源(高可用)', `<div data-prov-list>${TD.provHtml()}</div><div class="frm"><div class="lb"><small>腾讯、新浪、东财、雅虎按延迟与成功率自动排序,各自覆盖的品种不同;主源失败/超时会自动切换并对冲请求;连续失败 3 次熔断 30 秒后探测恢复。数据来自公开接口,可能存在延迟,仅供个人参考,不构成投资建议。</small></div></div>`) +
      fsec('sec-backup', '备份与迁移', frm('自选分组、条目顺序与偏好设置', '', '<button class="btn" data-act="exportBackup">导出…</button><button class="btn" data-act="importBackup">导入…</button>') + (bm ? `<div class="frm"><div style="color:${bm.err ? 'var(--danger)' : 'var(--ok)'};font-size:12.5px">${bm.text}</div></div>` : '') + `<div class="frm"><div class="lb"><small>换机器时:在旧机器点「导出」得到一个 .json 文件,拷到新机器后点「导入」,选择「合并」或「替换」即可。备份不含窗口位置、开机自启与更新状态。</small></div></div>`) +
      fsec('sec-update', '软件更新', `<div data-upd>${TD.updateRows()}</div><div class="frm"><div class="lb"><small>更新包来自项目的 GitHub Release,下载后校验签名,通过后替换当前应用并自动重启。</small></div></div>`) +
      fsec('sec-about', '关于', frm('应用', '', `TrendDash ${TD.version}`) + frm('作者', '', '<a href="#" style="color:var(--accent)">ixxxxoooo</a>') + frm('简介', '', '<span class="muted" style="text-align:right;max-width:340px">原生 macOS 菜单栏行情监控:A 股、期货、贵金属、全球指数</span>') + frm('技术栈', '', '<span class="muted">Go · MyGO 原生 UI</span>') + frm('开源协议', '', '<span class="muted">MIT License</span>') + frm('项目地址', '', `<span style="color:var(--accent)">${I('link', 12)} github.com/ixxxxoooo/StockMenuBar</span>`)) + '</div>';
  };

  /* ---------- 弹层(对话框 / 警示框) ---------- */
  TD.modalBody = (m) => {
    const st = ST();
    if (m.type === 'groups') return `<div class="dialog" style="width:380px"><div class="dh">管理分组<span class="spacer"></span><button class="btn primary" data-act="closeModal">完成</button></div>
      <div style="height:300px;overflow:auto">${st.groups.map((g) => `<div class="frm" style="gap:10px"><span class="faint">${I('grip', 14)}</span><input data-grp-name="${g.id}" value="${TD.esc(g.name)}" style="flex:1;border:0;background:none;outline:0;font-size:13px"><span class="muted" style="font-size:11px">${g.items.length} 只</span><button class="ibtn" style="background:none" ${st.groups.length <= 1 ? 'disabled style="opacity:.3"' : ''} data-act="askDelGroup" data-arg="${g.id}">${I('trash', 14)}</button></div>`).join('')}</div>
      <div class="df" style="justify-content:stretch"><label class="field" style="flex:1"><input data-bind="newGroup" placeholder="新建分组名称" value="${TD.esc(st.newGroup || '')}"></label><button class="btn" data-act="addGroup" ${(st.newGroup || '').trim() ? '' : 'disabled'}>添加</button></div></div>`;
    if (m.type === 'rename') return `<div class="dialog alert"><h4>重命名分组</h4><p>为「${TD.esc(m.name)}」输入新的名称</p><label class="field" style="margin-bottom:14px"><input data-bind="renameText" value="${TD.esc(st.renameText ?? m.name)}"></label><div class="row" style="justify-content:center"><button class="btn" data-act="closeModal" style="flex:1">取消</button><button class="btn primary" data-act="doRename" data-arg="${m.arg}" style="flex:1">确定</button></div></div>`;
    if (m.type === 'delGroup') { const g = st.groups.find((x) => x.id === m.arg); return `<div class="dialog alert"><div style="font-size:34px;margin-bottom:2px">⚠️</div><h4>删除分组「${TD.esc(g.name)}」?</h4><p>组内 ${g.items.length} 只自选将一并移除,此操作无法撤销。</p><div class="row" style="justify-content:center"><button class="btn" data-act="closeModal" style="flex:1">取消</button><button class="btn danger" data-act="doDelGroup" data-arg="${m.arg}" style="flex:1">删除</button></div></div>`; }
    if (m.type === 'import') return `<div class="dialog" style="width:420px"><div class="dh">导入备份</div><div class="db"><div class="row" style="background:var(--card);padding:10px 12px;border-radius:10px"><span style="font-size:22px">📄</span><div><b>TrendDash-backup-2026-10-16.json</b><div class="muted" style="font-size:11.5px">14 KB · 版本 1.5.0 · 4 个分组 · 24 只自选 · 含偏好设置</div></div></div>
      <div style="margin:14px 0 6px;font-weight:600;font-size:12px">导入方式</div>
      <label class="row" style="margin-bottom:6px;cursor:pointer"><input type="radio" name="imode" ${st.importMode !== 'replace' ? 'checked' : ''} data-act="set" data-k="importMode" data-v="merge"><div>合并<div class="muted" style="font-size:11.5px">保留现有内容,只补充新增的分组与自选,重复导入不会产生重复项</div></div></label>
      <label class="row" style="cursor:pointer"><input type="radio" name="imode" ${st.importMode === 'replace' ? 'checked' : ''} data-act="set" data-k="importMode" data-v="replace"><div>替换<div class="muted" style="font-size:11.5px">清空现有自选后恢复为备份</div></div></label>
      <label class="row" style="margin-top:12px;cursor:pointer"><input type="checkbox" checked> 同时导入偏好设置(刷新间隔、红绿习惯、菜单栏与悬浮窗选项等)</label></div>
      <div class="df"><button class="btn" data-act="closeModal">取消</button><button class="btn primary" data-act="doImport">导入</button></div></div>`;
    return '';
  };
  TD.modalHtml = (scope) => { const m = ST().modal; return m && m.scope === scope ? `<div class="backdrop ${scope === 'site' ? 'fixed' : ''}" data-act="${m.type === 'rename' || m.type === 'delGroup' ? 'noop' : 'closeModalBg'}">${TD.modalBody(m)}</div>` : ''; };

  /* ---------- 主窗口 ---------- */
  TD.mainWindow = (o = {}) => {
    const st = ST(); const key = st.filter.trim(); const hidden = !!st.sideHidden; const upd = st.update.s === 'available';
    const list = st.groups.map((g) => {
      const items = g.items.filter((id) => !key || TD.match(key, SY(id))); if (key && !items.length) return '';
      return `<div class="gh" data-ctx="group:${g.id}"><span>${g.name}</span><span>${g.items.length}</span></div>` + items.map((id) => {
        const s = SY(id); const sel = !st.settings && st.sel === id; const pin = st.prefs.pinned.includes(id) ? `<span style="color:var(--t2);opacity:.8">${I('pin', 9)}</span>` : '';
        return `<div class="srow ${sel ? 'sel' : ''}" draggable="${key ? 'false' : 'true'}" data-drag="${id}" data-act="selectItem" data-arg="${id}" data-ctx="item:${id}"><div class="l"><div class="nm">${s.name}${pin}</div><div class="cd num">${s.code}</div></div><div class="r">${TD.qtext(id, 'price')}<small>${TD.qtext(id, 'pct')}</small></div></div>`;
      }).join('');
    }).join('') || `<div class="pop-empty">没有匹配「${TD.esc(key)}」的自选</div>`;
    const add = st.addOpen ? `<div class="pop" style="left:62px;top:50px;width:340px"><div class="row" style="padding:10px"><span class="muted" style="font-size:12px">加入分组</span><select data-bind="addGroupId" style="border-radius:6px;border:.5px solid var(--sep);background:var(--win);padding:2px 6px;width:130px">${st.groups.map((g) => `<option value="${g.id}" ${g.id === st.addGroupId ? 'selected' : ''}>${g.name}</option>`).join('')}</select></div>
      <div style="padding:0 10px 8px"><label class="field">${I('search')}<input data-bind="addQuery" placeholder="搜索 代码 / 名称 / 拼音" value="${TD.esc(st.addQuery)}" autofocus></label></div><div style="border-top:.5px solid var(--sep);height:300px;overflow:auto">${st.addQuery.trim() ? TD.searchHtml(st.addQuery, st.addGroupId) : '<div style="padding:14px;font-size:12px;color:var(--t2)">输入拼音首字母(如 GZMT)、中文名称(如 贵州茅台)或 6 位代码(如 600519),自动识别沪 / 深 / 北交所与创业板、科创板。</div>'}</div></div>` : '';
    return `<div class="mainwin" style="${o.height ? `height:${o.height}px;` : ''}">${hidden ? '' : `<aside class="mw-side">
      <div class="tlbar"><div class="tl"><i></i><i></i><i></i></div><div class="tools"><button class="ibtn tip ${st.addOpen ? 'on' : ''}" data-tip="搜索并添加自选" data-act="toggleAdd">${I('plus')}</button><button class="ibtn tip" data-tip="管理分组" data-act="openGroups">${I('foldergear')}</button></div></div>
      <div class="search"><label class="field">${I('search')}<input data-bind="filter" placeholder="过滤:名称 / 代码 / 拼音" value="${TD.esc(st.filter)}">${key ? `<span class="clr" data-act="set" data-k="filter" data-v="">${I('x')}</span>` : ''}</label></div>
      <div class="mw-list">${list}</div>
      <div class="sidefoot"><button class="ibtn tip ${st.settings ? 'on' : ''}" data-tip="${upd ? '偏好设置 (⌘,) · 有新版本可更新' : '偏好设置 (⌘,)'}" data-act="toggleSettings" style="${st.settings ? 'color:var(--accent)' : ''}">${I('sliders')}${upd ? '<i class="reddot"></i>' : ''}</button><span>${TD.allItems().length} 个标的 · ${st.groups.length} 个分组</span></div>${add}</aside>`}
      <section class="mw-main"><div class="mw-top">${hidden ? '<div class="tl" style="margin-right:6px"><i></i><i></i><i></i></div>' : ''}<button class="ibtn tip" data-tip="显示 / 隐藏侧栏" data-act="toggle" data-k="sideHidden">${I('sidebar')}</button><span>${st.settings ? '偏好设置' : 'TrendDash'}</span></div>
      <div class="mw-scroll" id="mwScroll">${st.settings ? TD.settingsHtml() : TD.detailHtml()}</div></section>${TD.modalHtml('main')}</div>`;
  };

  /* ---------- 主窗口:多套「分类 → 标的」布局方案 ---------- */
  // classic=现状(单栏按分组堆叠) · tri=三栏 · rail=窄分类轨道 · tabs=顶部分类条
  TD.mainLayouts = [['tri', 'A 三栏'], ['rail', 'B 窄轨道'], ['tabs', 'C 分类条'], ['classic', '现状']];
  TD.sortModes = [['custom', '自定义顺序'], ['pct_desc', '涨幅 高→低'], ['pct_asc', '涨幅 低→高'], ['name', '名称'], ['code', '代码']];
  const pctOf = (id) => (TD.q[id].price / TD.q[id].prev - 1) * 100;
  const sortIds = (ids) => {
    const m = ST().sortBy || 'custom'; if (m === 'custom') return ids; const a = [...ids];
    if (m === 'pct_desc') a.sort((x, y) => pctOf(y) - pctOf(x)); else if (m === 'pct_asc') a.sort((x, y) => pctOf(x) - pctOf(y));
    else if (m === 'name') a.sort((x, y) => SY(x).name.localeCompare(SY(y).name, 'zh-Hans-CN')); else a.sort((x, y) => SY(x).code.localeCompare(SY(y).code));
    return a;
  };
  const curCat = () => { const st = ST(); return st.mainGroup && st.groups.some((g) => g.id === st.mainGroup) ? st.mainGroup : 'all'; };
  TD.curCat = curCat;
  const rowHtml = (id) => {
    const st = ST(); const s = SY(id); const sel = !st.settings && st.sel === id; const key = st.filter.trim(); const canDrag = !key && (st.sortBy || 'custom') === 'custom';
    const pin = st.prefs.pinned.includes(id) ? `<span style="color:var(--t2);opacity:.8">${I('pin', 9)}</span>` : '';
    return `<div class="srow ${sel ? 'sel' : ''}" draggable="${canDrag}" data-drag="${id}" data-act="selectItem" data-arg="${id}" data-ctx="item:${id}"><div class="l"><div class="nm">${s.name}${pin}</div><div class="cd num">${s.code}</div></div><div class="r">${TD.qtext(id, 'price')}<small>${TD.qtext(id, 'pct')}</small></div></div>`;
  };
  // 当前分类下的标的列表(「全部」按分组分段显示)
  const listBody = () => {
    const st = ST(); const key = st.filter.trim(); const gid = curCat();
    const f = (ids) => sortIds(ids.filter((id) => !key || TD.match(key, SY(id))));
    if (gid === 'all') {
      const out = st.groups.map((g) => { const it = f(g.items); return it.length ? `<div class="gh" data-ctx="group:${g.id}"><span>${g.name}</span><span>${g.items.length}</span></div>${it.map(rowHtml).join('')}` : ''; }).join('');
      return out || `<div class="pop-empty">没有匹配「${TD.esc(key)}」的自选</div>`;
    }
    const g = st.groups.find((x) => x.id === gid); const it = f(g.items);
    if (it.length) return it.map(rowHtml).join('');
    if (key) { const other = TD.allItems().filter((id) => TD.match(key, SY(id))).length; return `<div class="pop-empty">「${g.name}」里没有匹配「${TD.esc(key)}」的标的${other ? `<br><button class="btn sm" style="margin-top:10px" data-act="pickCat" data-arg="all">在「全部」中查看 ${other} 个结果</button>` : ''}</div>`; }
    return `<div class="pop-empty">这个分类还是空的<br><button class="btn sm primary" style="margin-top:10px" data-act="toggleAdd">${I('plus', 12)} 添加标的</button></div>`;
  };
  const catName = () => { const g = ST().groups.find((x) => x.id === curCat()); return g ? g.name : '全部'; };
  const catCount = () => { const g = ST().groups.find((x) => x.id === curCat()); return g ? g.items.length : TD.allItems().length; };
  const sortLabel = () => (TD.sortModes.find(([v]) => v === (ST().sortBy || 'custom')) || [])[1];
  const sortMenu = () => `<div class="pop sortpop"><div class="pop-h">排序方式</div>${TD.sortModes.map(([v, t]) => `<div class="mi ${(ST().sortBy || 'custom') === v ? 'on' : ''}" data-act="setSort" data-arg="${v}"><span class="ck">${(ST().sortBy || 'custom') === v ? I('check', 12) : ''}</span>${t}</div>`).join('')}<div class="pop-f">非「自定义顺序」时,拖拽排序暂不可用</div></div>`;
  // 中间的「标的列表」栏(三栏 / 轨道 / 分类条 共用)
  const listCol = (withChips) => {
    const st = ST(); const key = st.filter.trim(); const sorted = (st.sortBy || 'custom') !== 'custom';
    const chips = withChips ? `<div class="chipbar">${[['all', '全部', TD.allItems().length], ...st.groups.map((g) => [g.id, g.name, g.items.length])].map(([id, n, c]) => `<button class="chip ${curCat() === id ? 'on' : ''}" data-act="pickCat" data-arg="${id}" ${id !== 'all' ? `data-ctx="group:${id}" data-dropcat="${id}"` : ''}>${n}<i>${c}</i></button>`).join('')}</div>` : '';
    return `<section class="mw-lcol">
      ${withChips ? '' : `<div class="lhead"><div class="lt"><b>${catName()}</b><span class="muted">${catCount()} 个标的</span></div><div class="lacts"><button class="ibtn tip ${sorted ? 'on' : ''}" data-tip="排序:${sortLabel()}" data-act="toggle" data-k="sortOpen">${I('grip')}</button><button class="ibtn tip ${st.addOpen ? 'on' : ''}" data-tip="添加到「${catName()}」" data-act="toggleAdd">${I('plus')}</button></div></div>`}
      ${chips}
      <div class="search"><label class="field">${I('search')}<input data-bind="filter" placeholder="${withChips ? '过滤:名称 / 代码 / 拼音' : `在「${catName()}」中过滤`}" value="${TD.esc(st.filter)}">${key ? `<span class="clr" data-act="set" data-k="filter" data-v="">${I('x')}</span>` : ''}${withChips ? `<span class="clr tip ${sorted ? 'sorton' : ''}" data-tip="排序:${sortLabel()}" data-act="toggle" data-k="sortOpen" style="display:grid">${I('grip', 13)}</span>` : ''}</label></div>
      <div class="mw-list">${listBody()}</div>
      ${st.sortOpen ? sortMenu() : ''}
    </section>`;
  };
  const catRows = () => {
    const st = ST(); const cur = curCat();
    const row = (id, name, n, icon) => `<div class="catrow ${cur === id ? 'sel' : ''}" data-act="pickCat" data-arg="${id}" ${id !== 'all' ? `data-ctx="group:${id}" data-dropcat="${id}"` : ''}><span class="ci">${I(icon, 15)}</span><span class="cn">${name}</span><span class="cc">${n}</span></div>`;
    return `${row('all', '全部', TD.allItems().length, 'grid')}<div class="catsep"></div>${st.groups.map((g) => row(g.id, g.name, g.items.length, 'folder')).join('')}<div class="catrow add" data-act="openGroups"><span class="ci">${I('plus', 15)}</span><span class="cn">新建分类…</span></div>`;
  };
  const railRows = () => {
    const st = ST(); const cur = curCat();
    const row = (id, name, n, short) => `<div class="railitem ${cur === id ? 'sel' : ''}" data-act="pickCat" data-arg="${id}" ${id !== 'all' ? `data-ctx="group:${id}" data-dropcat="${id}"` : ''} title="${name} · ${n}"><span class="rb">${short}<i>${n}</i></span><small>${name}</small></div>`;
    return row('all', '全部', TD.allItems().length, I('grid', 18)) + st.groups.map((g) => row(g.id, g.name, g.items.length, TD.esc(/^[\x00-\x7f]+$/.test(g.name) ? g.name.slice(0, 3) : [...g.name].slice(0, 2).join('')))).join('') + `<div class="railitem" data-act="openGroups" title="新建分类"><span class="rb add">${I('plus', 16)}</span><small>新建</small></div>`;
  };
  TD.actions.pickCat = (el) => { ST().mainGroup = el.dataset.arg; ST().filter = ''; ST().sortOpen = false; ST().settings = false; TD.save(); TD.render(); };
  TD.actions.setSort = (el) => { ST().sortBy = el.dataset.arg; ST().sortOpen = false; TD.save(); TD.render(); };

  const addPop = (left) => { const st = ST(); return st.addOpen ? `<div class="pop" style="left:${left}px;top:50px;width:340px"><div class="row" style="padding:10px"><span class="muted" style="font-size:12px">加入分类</span><select data-bind="addGroupId" style="border-radius:6px;border:.5px solid var(--sep);background:var(--win);padding:2px 6px;width:130px">${st.groups.map((g) => `<option value="${g.id}" ${g.id === st.addGroupId ? 'selected' : ''}>${g.name}</option>`).join('')}</select></div>
      <div style="padding:0 10px 8px"><label class="field">${I('search')}<input data-bind="addQuery" placeholder="搜索 代码 / 名称 / 拼音" value="${TD.esc(st.addQuery)}" autofocus></label></div><div style="border-top:.5px solid var(--sep);height:300px;overflow:auto">${st.addQuery.trim() ? TD.searchHtml(st.addQuery, st.addGroupId) : '<div style="padding:14px;font-size:12px;color:var(--t2)">输入拼音首字母、中文名称或 6 位代码,自动识别沪 / 深 / 北交所。</div>'}</div></div>` : ''; };
  const sideFoot = () => { const st = ST(); const upd = st.update.s === 'available'; return `<div class="sidefoot"><button class="ibtn tip ${st.settings ? 'on' : ''}" data-tip="${upd ? '偏好设置 (⌘,) · 有新版本可更新' : '偏好设置 (⌘,)'}" data-act="toggleSettings" style="${st.settings ? 'color:var(--accent)' : ''}">${I('sliders')}${upd ? '<i class="reddot"></i>' : ''}</button><span>${TD.allItems().length} 个标的 · ${st.groups.length} 个分类</span></div>`; };
  const detailPane = (hiddenSide) => { const st = ST(); return `<section class="mw-main"><div class="mw-top">${hiddenSide ? '<div class="tl" style="margin-right:6px"><i></i><i></i><i></i></div>' : ''}<button class="ibtn tip" data-tip="显示 / 隐藏分类与列表" data-act="toggle" data-k="sideHidden">${I('sidebar')}</button><span>${st.settings ? '偏好设置' : 'TrendDash'}</span></div>
      <div class="mw-scroll" id="mwScroll">${st.settings ? TD.settingsHtml() : TD.detailHtml()}</div></section>`; };
  const tools = () => { const st = ST(); return `<div class="tools"><button class="ibtn tip ${st.addOpen ? 'on' : ''}" data-tip="搜索并添加自选" data-act="toggleAdd">${I('plus')}</button><button class="ibtn tip" data-tip="管理分类" data-act="openGroups">${I('foldergear')}</button></div>`; };

  const mainClassic0 = TD.mainWindow;
  TD.mainWindow = (o = {}) => {
    const st = ST(); const lay = st.mainLayout || 'tri'; if (lay === 'classic') return mainClassic0(o);
    const hidden = !!st.sideHidden; const h = o.height ? `height:${o.height}px;` : '';
    let side = '';
    if (!hidden) {
      if (lay === 'tri') side = `<aside class="mw-cat"><div class="tlbar"><div class="tl"><i></i><i></i><i></i></div>${tools()}</div><div class="catlist">${catRows()}</div>${sideFoot()}</aside>${listCol(false)}`;
      else if (lay === 'rail') side = `<aside class="mw-rail"><div class="tlbar"><div class="tl"><i></i><i></i><i></i></div></div><div class="raillist">${railRows()}</div><div class="railfoot"><button class="ibtn tip ${st.settings ? 'on' : ''}" data-tip="偏好设置 (⌘,)" data-act="toggleSettings" style="${st.settings ? 'color:var(--accent)' : ''}">${I('sliders')}</button></div></aside>${listCol(false)}`;
      else side = `<aside class="mw-side tabs"><div class="tlbar"><div class="tl"><i></i><i></i><i></i></div>${tools()}</div>${listCol(true)}${sideFoot()}</aside>`;
    }
    return `<div class="mainwin lay-${lay}" style="${h}">${side}${detailPane(hidden)}${addPop(lay === 'rail' ? 80 : 62)}${TD.modalHtml('main')}</div>`;
  };

  /* ---------- 右键菜单定义 ---------- */
  TD.ctxMenus.item = (id) => {
    const st = ST(), p = st.prefs; const g = TD.groupOf(id); const idx = g ? g.items.indexOf(id) : -1;
    return [{ t: p.pinned.includes(id) ? '取消固定到菜单栏' : '固定到菜单栏', act: 'togglePin', arg: id }, { t: p.floatingSymbols.includes(id) ? '移出悬浮窗' : '加入悬浮窗', act: 'toggleFloat', arg: id }, { t: '在主面板中查看', act: 'viewInMain', arg: id }, { sep: 1 },
      { t: '置顶', act: 'moveTop', arg: id, off: idx <= 0 }, { t: '移到末尾', act: 'moveEnd', arg: id, off: !g || idx === g.items.length - 1 },
      { t: '移动到分组', sub: st.groups.filter((x) => !g || x.id !== g.id).map((x) => ({ t: x.name, act: 'moveGroup', arg: id + '|' + x.id })) }, { sep: 1 }, { t: '删除自选', act: 'delItem', arg: id, danger: 1 }];
  };
  TD.ctxMenus.group = (gid) => [{ t: '重命名…', act: 'askRename', arg: gid }, { t: '设为当前添加分组', act: 'setAddGroup', arg: gid }, { sep: 1 }, { t: '删除分组', act: 'askDelGroup', arg: gid, danger: 1, off: ST().groups.length <= 1 }];
  TD.ctxMenus.sti = () => { const p = ST().prefs; const ids = p.pinned.filter((id) => SY(id)); const m = TD.trayModel(); return [{ t: '打开主面板', act: 'gotoPage', arg: 'main' }, { t: '菜单栏显示', sub: [{ t: '仅图标', act: 'set', k: 'prefs.trayContent', v: 'icon', ck: m.content === 'icon' }, { t: '轮播', act: 'set', k: 'prefs.trayContent', v: 'rotate', ck: m.content === 'rotate', off: ids.length < 2 }, { sep: 1 }, ...ids.map((id) => ({ t: SY(id).name, act: 'pickTray', arg: id, ck: m.content === 'symbol' && m.sym === id }))] }, { t: '悬浮迷你窗', sc: '⌥⌘F', act: 'toggle', k: 'prefs.floatingVisible', ck: ST().prefs.floatingVisible }, { t: '偏好设置…', sc: '⌘,', act: 'gotoSettings' }, { t: '检查更新…', act: 'checkUpdate' }, { sep: 1 }, { t: '退出 TrendDash', sc: '⌘Q', act: 'toast', arg: '退出(原型演示)' }]; };
  TD.ctxMenus.float = () => { const p = ST().prefs; return [{ t: '形态', sub: [['capsule', '胶囊'], ['list', '迷你列表'], ['card', '卡片']].map(([v, t]) => ({ t, act: 'set', k: 'prefs.floatingStyle', v, ck: p.floatingStyle === v })) }, { t: '穿透锁定', sc: '⌥⌘L', act: 'toggle', k: 'prefs.clickThrough', ck: p.clickThrough }, { t: '移出后淡化', act: 'toggle', k: 'prefs.fade', ck: p.fade }, { sep: 1 }, { t: '打开主面板', act: 'gotoPage', arg: 'main' }, { t: '偏好设置…', act: 'gotoSettings' }, { t: '关闭悬浮窗', act: 'floatClose' }]; };

  /* ---------- 动作 ---------- */
  const A = TD.actions; const R = () => TD.render();
  A.selectItem = (el) => { ST().sel = el.dataset.arg; ST().settings = false; ST().chartMode = 'minute'; ST().viewState = ST().viewState === 'empty' ? 'normal' : ST().viewState; R(); };
  A.toggleSettings = () => { ST().settings = !ST().settings; R(); };
  A.gotoSettings = () => { ST().settings = true; TD.go(['main', 'scene', 'settings'].includes(ST().page) ? ST().page : 'main'); };
  A.gotoPage = (el) => { ST().settings = false; TD.go(el.dataset.arg); };
  A.viewInMain = (el) => { ST().sel = el.dataset.arg; ST().settings = false; TD.go(ST().page === 'scene' ? 'scene' : 'main'); };
  A.openDetail = (el) => { ST().sel = el.dataset.arg; ST().settings = false; if (ST().page !== 'scene') TD.go('main'); else { TD.toast('双击悬浮窗行 → 打开主面板并定位到该品种(原型里请到「主窗口」页查看)'); R(); } };
  A.pickTray = (el) => { const p = ST().prefs; p.trayContent = 'symbol'; p.traySymbol = el.dataset.arg; TD.save(); TD.toast(`菜单栏显示「${SY(el.dataset.arg).name}」`); R(); };
  A.togglePin = (el) => { const id = el.dataset.arg; TD.togglePin(id); TD.toast(ST().prefs.pinned.includes(id) ? `已固定「${SY(id).name}」到菜单栏(最多 5 只)` : `已取消固定「${SY(id).name}」`); R(); };
  A.toggleFloat = (el) => { const id = el.dataset.arg; TD.toggleFloat(id); TD.toast(ST().prefs.floatingSymbols.includes(id) ? `已加入悬浮窗` : `已移出悬浮窗`); R(); };
  A.moveTop = (el) => { const g = TD.groupOf(el.dataset.arg); g.items = [el.dataset.arg, ...g.items.filter((x) => x !== el.dataset.arg)]; TD.save(); R(); };
  A.moveEnd = (el) => { const g = TD.groupOf(el.dataset.arg); g.items = [...g.items.filter((x) => x !== el.dataset.arg), el.dataset.arg]; TD.save(); R(); };
  A.moveGroup = (el) => { const [id, gid] = el.dataset.arg.split('|'); const from = TD.groupOf(id); from.items = from.items.filter((x) => x !== id); ST().groups.find((g) => g.id === gid).items.push(id); TD.save(); TD.toast('已移动到「' + ST().groups.find((g) => g.id === gid).name + '」'); R(); };
  A.delItem = (el) => { const id = el.dataset.arg; TD.removeItem(id); TD.toast(`已删除自选「${SY(id).name}」`); R(); };
  A.popGroup = (el) => { ST().pop.groupId = el.dataset.arg; ST().pop.expanded = null; R(); };
  A.popExpand = (el) => { ST().pop.expanded = ST().pop.expanded === el.dataset.arg ? null : el.dataset.arg; R(); };
  A.toggleAdd = () => { ST().addOpen = !ST().addOpen; ST().addQuery = ''; R(); };
  A.addSym = (el) => {
    const id = el.dataset.arg; const gid = el.dataset.g || ST().addGroupId; const g = ST().groups.find((x) => x.id === gid) || ST().groups[0];
    if (!TD.allItems().includes(id)) { g.items.push(id); TD.save(); } TD.toast(`已添加「${SY(id).name}」到「${g.name}」`); R();
  };
  A.setAddGroup = (el) => { ST().addGroupId = el.dataset.arg; TD.toast('已设为当前添加分组'); };
  A.openGroups = () => { ST().modal = { type: 'groups', scope: ST().page === 'overlays' ? 'site' : 'main' }; ST().newGroup = ''; R(); };
  A.addGroup = () => { const n = (ST().newGroup || '').trim(); if (!n) return; ST().groups.push({ id: 'g' + Date.now(), name: n, items: [] }); ST().newGroup = ''; TD.save(); R(); };
  A.askRename = (el) => { const g = ST().groups.find((x) => x.id === el.dataset.arg); ST().renameText = g.name; ST().modal = { type: 'rename', scope: ST().page === 'overlays' ? 'site' : 'main', arg: g.id, name: g.name }; R(); };
  A.doRename = (el) => { const g = ST().groups.find((x) => x.id === el.dataset.arg); if ((ST().renameText || '').trim()) g.name = ST().renameText.trim(); ST().modal = null; TD.save(); R(); };
  A.askDelGroup = (el) => { ST().modal = { type: 'delGroup', scope: ST().page === 'overlays' ? 'site' : 'main', arg: el.dataset.arg }; R(); };
  A.doDelGroup = (el) => { const gid = el.dataset.arg; const g = ST().groups.find((x) => x.id === gid); g.items.slice().forEach((id) => TD.removeItem(id)); ST().groups = ST().groups.filter((x) => x.id !== gid); ST().modal = null; TD.save(); TD.toast('已删除分组「' + g.name + '」'); R(); };
  A.closeModalBg = (el, e) => { if (e.target === el) { ST().modal = null; R(); } };
  A.retryChart = () => { ST().viewState = 'loading'; R(); setTimeout(() => { ST().viewState = 'normal'; R(); }, 900); };
  A.jump = (el) => { const t = document.getElementById(el.dataset.arg); if (t) t.scrollIntoView({ behavior: 'smooth', block: 'start' }); };
  // 悬浮窗
  A.floatExpand = (el) => { const F = ST().float; F.open = F.open === el.dataset.arg ? null : el.dataset.arg; R(); };
  A.floatCycle = () => { ST().float.cycle++; R(); };
  A.floatCat = () => { ST().float.catOpen = !ST().float.catOpen; R(); };
  A.floatGroup = (el) => { TD.set('prefs.floatingGroup', TD.parse(el.dataset.arg), true); ST().float.cycle = 0; R(); };
  A.floatClose = () => { TD.set('prefs.floatingVisible', false); TD.toast('悬浮窗已关闭,可在 Popover 或 ⌥⌘F 重新打开'); };
  // 备份与更新
  A.exportBackup = () => { ST().backupMsg = { text: '已导出到 ~/Documents/TrendDash-backup-2026-12-12.json(4 个分组 · 24 只自选 · 偏好设置)' }; TD.toast('备份已导出'); R(); };
  A.importBackup = () => { ST().modal = { type: 'import', scope: ST().page === 'overlays' ? 'site' : 'main' }; R(); };
  A.doImport = () => { ST().modal = null; ST().backupMsg = { text: `已${ST().importMode === 'replace' ? '替换' : '合并'}导入:新增 0 个分组、0 只自选(重复项已跳过);已应用偏好设置;忽略 1 个无法识别的证券代码` }; R(); };
  A.setBackupMsg = (el) => { const m = { notbackup: '导入失败:所选文件不是 TrendDash 备份(缺少 format 字段)', newer: '导入失败:该备份来自更新的版本 1.8.0,请先升级应用', big: '导入失败:文件过大(超过 5 MB 上限)', ok: '已合并导入:新增 1 个分组、6 只自选;忽略 2 个无法识别的证券代码' }[el.dataset.arg]; ST().backupMsg = { text: m, err: el.dataset.arg !== 'ok' }; TD.go('settings'); };
  const upd = (s, p) => { ST().update = { s, p: p || 0 }; R(); };
  A.checkUpdate = () => { upd('checking'); setTimeout(() => upd(ST().update.skipped ? 'upToDate' : 'available'), 1100); };
  A.skipUpdate = () => { ST().update.skipped = true; upd('upToDate'); TD.toast('已跳过 ' + TD.newVersion); };
  A.installUpdate = () => { let p = 0; upd('downloading', 0); const t = setInterval(() => { p += 7 + Math.random() * 9; if (p >= 100) { clearInterval(t); upd('verifying'); setTimeout(() => { upd('installing'); setTimeout(() => { TD.version = TD.newVersion; upd('upToDate'); TD.toast('应用已重启并更新到 ' + TD.version + '(原型演示)'); }, 1300); }, 1000); } else { ST().update.p = p; const b = TD.$('[data-upd]'); if (b) b.innerHTML = TD.updateRows(); } }, 220); };
  A.updState = (el) => upd(el.dataset.arg, 46);

  // 拖拽排序(自选侧栏):支持组内与跨组
  document.addEventListener('dragstart', (e) => { const r = e.target.closest && e.target.closest('[data-drag]'); if (r) { e.dataTransfer.setData('text/plain', r.dataset.drag); e.dataTransfer.effectAllowed = 'move'; } });
  document.addEventListener('dragover', (e) => { const r = e.target.closest && e.target.closest('[data-drag],[data-dropcat]'); if (r) { e.preventDefault(); TD.$$('.dragover').forEach((x) => x.classList.remove('dragover')); r.classList.add('dragover'); } });
  document.addEventListener('drop', (e) => {
    const cat = e.target.closest && e.target.closest('[data-dropcat]');
    if (cat) { // 拖到分类上 = 移动到该分类末尾
      e.preventDefault(); const src = e.dataTransfer.getData('text/plain'); const gs = TD.groupOf(src); const gd = ST().groups.find((g) => g.id === cat.dataset.dropcat); if (!gs || !gd || gs === gd) { R(); return; }
      gs.items = gs.items.filter((x) => x !== src); gd.items.push(src); TD.save(); TD.toast(`已移动到「${gd.name}」`); R(); return;
    }
    const r = e.target.closest && e.target.closest('[data-drag]'); if (!r) return; e.preventDefault(); const src = e.dataTransfer.getData('text/plain'); const dst = r.dataset.drag; if (src === dst) return;
    const gs = TD.groupOf(src); gs.items = gs.items.filter((x) => x !== src); const gd = TD.groupOf(dst); gd.items.splice(gd.items.indexOf(dst), 0, src); TD.save(); TD.toast('已调整顺序'); R();
  });
  // 分组名称即时编辑(不整页重绘,避免输入框失焦)
  document.addEventListener('input', (e) => { const el = e.target; if (el.dataset && el.dataset.grpName) { const g = ST().groups.find((x) => x.id === el.dataset.grpName); if (g) { g.name = el.value; TD.save(); } } });
  // 悬浮窗分类面板:鼠标离开 0.6s 自动收起
  let collapse; document.addEventListener('mouseout', (e) => { const f = e.target.closest && e.target.closest('[data-floating]'); if (!f || f.contains(e.relatedTarget) || !ST().float.catOpen) return; clearTimeout(collapse); collapse = setTimeout(() => { ST().float.catOpen = false; R(); }, 600); });
  document.addEventListener('mouseover', (e) => { if (e.target.closest && e.target.closest('[data-floating]')) clearTimeout(collapse); });
})();
