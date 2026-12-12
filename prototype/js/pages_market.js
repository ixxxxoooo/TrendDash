/* ==========================================================
   pages_market.js — 本轮新增的设计:
   ① 首页「看板」(A 股主要指数 / 市场情绪 / 资金流向 / 榜单 / 海外与港股 / 大宗商品)
   ② 个股详情新增「资金流向」「大盘环境」(指数与外盘有各自的变体)
   ③ 设置页整窗化:左侧分类导航(滚动时高亮当前分区)+ 右侧内容
   ④ 数据源盘点、窗口按钮紧凑化、综合检查 等待确认页面
   数据均为模拟值,取数口径与接口见「③ 数据源盘点与替换」。
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon; const ST = () => TD.state; const SY = (id) => TD.symbols[id]; const rng = TD.rng; const hash = TD.hash;
  const G = '待确认';
  const P = () => ST().prefs;
  const cls = (v) => TD.trend(v);
  const pct = (v) => TD.fmt.pct(v);
  const sgn = (v, d = 2) => (v >= 0 ? '+' : '-') + Math.abs(v).toFixed(d);
  // 亿元数值 → 文本:≥1 万亿用「万亿」,否则「亿」
  const yi = (v, signed) => { const a = Math.abs(v); const t = a >= 10000 ? (a / 10000).toFixed(2) + '万亿' : (a >= 100 ? a.toFixed(0) : a.toFixed(2)) + '亿'; return (signed ? (v >= 0 ? '+' : '-') : v < 0 ? '-' : '') + t; };
  const parseAmt = (t) => { const m = /([\d.]+)\s*(万亿|亿|万)/.exec(t || ''); if (!m) return 0; const n = Number(m[1]); return m[2] === '万亿' ? n * 10000 : m[2] === '亿' ? n : n / 10000; };
  const num = (c, t) => `<span class="num ${c}">${t}</span>`;

  /* ---------- 模拟市场数据(口径见「数据源盘点」) ---------- */
  const M = (TD.mkt = {
    updated: '15:00:03', amt: 17284, prevAmt: 15950, amtHist: [['12-05', 14210], ['12-08', 14860], ['12-09', 15380], ['12-10', 16020], ['12-11', 15950]],
    up: 1796, down: 3398, flat: 211, limitUp: 47, limitDown: 18,
    // 各板块涨 / 跌 / 平(新浪 hs_a / sh_a / sz_a / cyb / kcb / bj 节点)
    boards: [['沪市主板', 1012, 1203, 61, 8519], ['深市主板', 566, 1197, 58, 5291], ['创业板', 133, 862, 36, 3128], ['科创板', 52, 521, 23, 1692], ['北交所', 33, 115, 33, 176]],
    // 涨跌分布(13 档):跌停 / <-7 / -7~-5 / -5~-3 / -3~-1 / -1~0 / 平 / 0~1 / 1~3 / 3~5 / 5~7 / >7 / 涨停
    hist: [['跌停', 18], ['<-7', 85], ['-7~-5', 142], ['-5~-3', 391], ['-3~-1', 1062], ['-1~0', 1700], ['平', 211], ['0~1', 905], ['1~3', 596], ['3~5', 168], ['5~7', 51], ['>7', 29], ['涨停', 47]],
    flow: { main: -428.6, xl: -231.4, l: -197.2, m: 118.3, s: 310.3, hist: [-102.4, 56.7, -213.9, -377.2, -428.6] },
    sectors: {
      ind: { in: [['电力行业', .80, 20.41], ['农林牧渔', .37, 11.93], ['公用事业', .52, 9.64], ['医药商业', .21, 6.08], ['银行', -.11, 4.37], ['煤炭行业', .05, 3.12]], out: [['电子元件', -2.83, -62.4], ['半导体', -3.41, -58.7], ['通信设备', -2.12, -41.9], ['软件开发', -2.47, -37.2], ['汽车零部件', -1.96, -29.5], ['电池', -2.64, -26.8]] },
      con: { in: [['超超临界发电', 1.12, 14.6], ['动物疫苗', .64, 7.9], ['绿色电力', .71, 7.2], ['可控核聚变', .38, 5.1], ['宠物经济', .29, 3.4], ['养鸡', .22, 2.9]], out: [['国产芯片', -3.62, -71.3], ['存储芯片', -4.05, -49.6], ['CPO概念', -3.17, -43.8], ['AI应用', -2.58, -35.2], ['机器人概念', -2.31, -28.4], ['智能驾驶', -2.04, -22.7]] },
    },
  });
  // 个股 / ETF 资金流:按 id 种子生成,详情页与榜单共用同一份,保证两处数字一致
  const flowCache = {};
  const flowOf = (id) => {
    if (flowCache[id]) return flowCache[id]; const s = SY(id); const r = rng(hash(id + 'flow')); const amt = parseAmt(s.amt) || 4 + r() * 18;
    const days = []; for (let d = 0; d < 10; d++) { const main = (r() - 0.47) * amt * 0.2 * (0.7 + r() * 0.6); const xl = main * (0.5 + r() * 0.25); const l = main - xl; const m = -(main * (0.2 + r() * 0.3)); days.push({ xl, l, m, s: -(xl + l + m) }); }
    return (flowCache[id] = { amt, days });
  };
  const flowSum = (id, n) => { const f = flowOf(id); const d = f.days.slice(-n); const t = { xl: 0, l: 0, m: 0, s: 0 }; d.forEach((x) => { t.xl += x.xl; t.l += x.l; t.m += x.m; t.s += x.s; }); t.main = t.xl + t.l; return t; };
  const mainOf = (id) => flowSum(id, 1).main;
  const rankIds = () => Object.keys(TD.symbols).filter((id) => ['stock'].includes(SY(id).kind));
  TD.boardPct = () => TD.q.sh000001 ? (TD.q.sh000001.price / TD.q.sh000001.prev - 1) * 100 : 0;
  TD.boardBrief = () => `上证 <span class="${cls(TD.boardPct())}">${pct(TD.boardPct())}</span> · <span class="up">↑${M.up}</span> <span class="down">↓${M.down}</span>`;

  /* ---------- 公共小件 ---------- */
  const tabs = (key, opts) => `<span class="seg sm">${opts.map(([v, t]) => `<button class="${String(ST()[key]) === String(v) ? 'on' : ''}" data-act="set" data-k="${key}" data-v="${v}">${t}</button>`).join('')}</span>`;
  const card = (title, sub, body, o = {}) => `<div class="bd-card ${o.cls || ''}" style="${o.style || ''}"><div class="bd-ch"><b>${title}</b>${sub ? `<small>${sub}</small>` : ''}<span class="spacer"></span>${o.right || ''}</div>${body}</div>`;
  // 涨跌色横向对比条:左绿(跌)右红(涨),值按各自最大值归一
  const dvBar = (v, max) => { const w = Math.min(100, (Math.abs(v) / max) * 100); return `<div class="dv"><i class="neg" style="width:${v < 0 ? w : 0}%"></i><u></u><i class="pos" style="width:${v > 0 ? w : 0}%"></i></div>`; };
  // 对称柱图:零轴在中间,正值在上(涨色)、负值在下(跌色)
  const hc = (v, max, hh, extra) => `<div class="hc ${extra || ''}"><div class="t">${v > 0 ? `<i class="up" style="height:${Math.max(2, (Math.abs(v) / max) * hh)}px"></i>` : ''}</div><div class="b">${v < 0 ? `<i class="down" style="height:${Math.max(2, (Math.abs(v) / max) * hh)}px"></i>` : ''}</div></div>`;
  const sessionNote = () => { const vs = ST().viewState; return TD.sessTag(vs === 'normal' || !vs ? 'normal' : vs); };

  /* ---------- 看板:A 股指数卡片 ---------- */
  const idxCard = (id, o = {}) => {
    const s = SY(id); if (!s) return '';
    return `<div class="idxcard ${o.mini ? 'mini' : ''}" data-act="selectItem" data-arg="${id}" data-ctx="item:${id}" title="点击查看详情">
      <div class="t"><b>${s.name}</b><span class="cd num">${s.code}</span></div>
      <div class="px num">${TD.qtext(id, 'price')}</div>
      <div class="d">${TD.qtext(id, 'chg')}${TD.qtext(id, 'pct')}</div>
      ${o.mini ? '' : `<div class="sp">${TD.spark(id, { w: '100%', h: 24, fill: true, base: true })}</div>`}
      <div class="m">${o.note || s.amt ? `<span>${o.note || '成交 ' + s.amt}</span>` : ''}</div></div>`;
  };
  // 列数:让每一行都铺满(8 张 = 4 × 2;9 张 = 3 × 3),不留半行空白
  const fillCols = (n) => { let best = 4, bc = 1e9; for (const c of [6, 5, 4, 3]) { if (c > n && n > 0) continue; const rows = Math.ceil(n / c); const blank = rows * c - n; const cost = blank * 2 + rows; if (cost < bc) { bc = cost; best = c; } } return Math.min(best, Math.max(n, 1)); };
  const aIdxModule = () => card('A 股主要指数', '腾讯 · 一次请求取全部', `<div class="bd-idx fill" style="--cols:${fillCols(P().boardAIdx.length)}">${P().boardAIdx.map((id) => idxCard(id)).join('')}</div>`, { right: sessionNote() });

  /* ---------- 看板:市场情绪(涨跌家数 / 成交额 / 分布) ---------- */
  const sentimentModule = () => {
    const tot = M.up + M.down + M.flat; const w = (n) => ((n / tot) * 100).toFixed(2);
    const mx = Math.max(...M.hist.map((h) => h[1]));
    const bins = M.hist.map(([lab, n], i) => { const c = i < 6 ? 'down' : i === 6 ? 'flat' : 'up'; const lim = i === 0 || i === 12; return `<div class="hb"><em class="num">${n}</em><i class="${c} ${lim ? 'lim' : ''}" style="height:${Math.max(3, (n / mx) * 74)}px"></i><span>${lab}</span></div>`; }).join('');
    const body = `<div class="bd-breadth"><div class="n"><b class="up num">${M.up}</b><span>上涨</span></div><div class="n mid"><b class="num">${M.flat}</b><span>平盘</span></div><div class="n r"><b class="down num">${M.down}</b><span>下跌</span></div></div>
      <div class="bd-ratio"><i class="up" style="width:${w(M.up)}%"></i><i class="flat" style="width:${w(M.flat)}%"></i><i class="down" style="width:${w(M.down)}%"></i></div>
      <div class="bd-lim"><span>涨停 <b class="up num">${M.limitUp}</b></span><span>跌停 <b class="down num">${M.limitDown}</b></span><span class="faint">涨 : 跌 = ${(M.up / M.down).toFixed(2)} : 1</span></div>
      <div class="bd-hist">${bins}</div>`;
    const dAmt = M.amt - M.prevAmt;
    const boards = M.boards.map(([n, u, d, f, a]) => { const t = u + d + f; return `<div class="bd-brow"><span class="nm">${n}</span><div class="bd-ratio sm"><i class="up" style="width:${(u / t) * 100}%"></i><i class="flat" style="width:${(f / t) * 100}%"></i><i class="down" style="width:${(d / t) * 100}%"></i></div><span class="num c1"><span class="up">${u}</span>/<span class="down">${d}</span></span><span class="num c2 muted">${yi(a)}</span></div>`; }).join('');
    const avg5 = M.amtHist.reduce((a, x) => a + x[1], 0) / M.amtHist.length; const vsAvg = (M.amt / avg5 - 1) * 100; const vsPrev = (dAmt / M.prevAmt) * 100;
    const vt = vsPrev > 5 && vsAvg > 8 ? ['放量', 'up'] : vsPrev < -5 && vsAvg < -8 ? ['缩量', 'down'] : ['平量', 'flat'];
    const hmx = Math.max(M.amt, ...M.amtHist.map((x) => x[1])); const bars5 = [...M.amtHist, ['今日', M.amt]].map(([d, v], i, a) => `<i class="${i === a.length - 1 ? 'now' : ''}" style="height:${Math.max(6, (v / hmx) * 30)}px" title="${d} ${yi(v)}"><em>${(v / 10000).toFixed(2)}</em></i>`).join('');
    const right = `<div class="bd-amt"><span class="lab">两市成交额(沪 + 深 + 北)</span><b class="num">${yi(M.amt)}</b><div class="vrow"><span class="vchip ${vt[1]}">${vt[0]}</span><span class="num ${cls(dAmt)}">较昨日 ${yi(dAmt, true)}(${vsPrev >= 0 ? '+' : ''}${vsPrev.toFixed(1)}%)</span><span class="num ${cls(vsAvg)}">较近 5 日均额 ${vsAvg >= 0 ? '+' : ''}${vsAvg.toFixed(1)}%</span></div></div><div class="amt5">${bars5}</div><div class="bd-bt"><span>板块</span><span>涨 / 跌</span><span>成交额</span></div>${boards}`;
    return `<div class="bd-grid2">${card('市场情绪', `沪深京 ${tot} 只 · 新浪全市场榜单统计`, body)}${card('成交与板块广度', '腾讯指数成交额 + 新浪分板块', right)}</div>`;
  };

  /* ---------- 看板:资金流向(全市场)+ 板块 / 个股榜 ---------- */
  const flowModule = () => {
    const f = M.flow; const mx = Math.max(Math.abs(f.xl), Math.abs(f.l), Math.abs(f.m), Math.abs(f.s));
    const tiers = [['超大单', f.xl], ['大单', f.l], ['中单', f.m], ['小单', f.s]].map(([n, v]) => `<div class="tier"><span>${n}</span>${dvBar(v, mx)}${num(cls(v), yi(v, true))}</div>`).join('');
    const hmx = Math.max(...f.hist.map(Math.abs)); const days = ['12-07', '12-08', '12-09', '12-10', '12-11'];
    const hist = f.hist.map((v, i) => `<div class="hcw">${hc(v, hmx, 26)}<span>${days[i]}</span></div>`).join('');
    return card('资金流向 · 全市场', '主力 = 超大单 + 大单(新浪口径)', `<div class="flow-top"><div><span class="lab">今日主力净流${f.main >= 0 ? '入' : '出'}</span><b class="big num ${cls(f.main)}">${yi(f.main, true)}</b></div><div class="nt">≈ 各行业主力净额合计<br>占成交额 ${((Math.abs(f.main) / M.amt) * 100).toFixed(1)}%</div></div>${tiers}<div class="hc-wrap"><div class="hcs">${hist}</div><small>近 5 日主力净额</small></div>`);
  };
  const sectorRows = (list) => { const mx = Math.max(...list.map((x) => Math.abs(x[2]))); return list.map(([n, p, v], i) => `<div class="rk"><span class="no">${i + 1}</span><span class="nm">${n}</span><span class="num ${cls(p)}">${pct(p)}</span><div class="bar"><i class="${cls(v)}" style="width:${(Math.abs(v) / mx) * 100}%"></i></div>${num(cls(v), yi(v, true))}</div>`).join(''); };
  const sectorModule = () => {
    const st = ST(); const d = M.sectors[st.boardTab] || M.sectors.ind; const dir = st.flowTab === 'out' ? 'out' : 'in';
    const right = `${tabs('boardTab', [['ind', '行业'], ['con', '概念']])}${tabs('flowTab', [['in', '净流入'], ['out', '净流出']])}`;
    return card('板块资金榜', '新浪 · 近 1 个交易日', `<div class="rk-h"><span></span><span>板块</span><span>涨跌幅</span><span></span><span>主力净额</span></div>${sectorRows(d[dir])}`, { right });
  };
  const stockRankModule = () => {
    const st = ST(); const dir = st.stockTab === 'out' ? 'out' : 'in';
    const list = rankIds().map((id) => [id, mainOf(id)]).sort((a, b) => (dir === 'in' ? b[1] - a[1] : a[1] - b[1])).slice(0, 6); const mx = Math.max(...list.map((x) => Math.abs(x[1])), 0.01);
    const rows = list.map(([id, v], i) => `<div class="rk click" data-act="selectItem" data-arg="${id}"><span class="no">${i + 1}</span><span class="nm">${SY(id).name}<small class="num">${SY(id).code}</small></span>${TD.qtext(id, 'pct')}<div class="bar"><i class="${cls(v)}" style="width:${(Math.abs(v) / mx) * 100}%"></i></div>${num(cls(v), yi(v, true))}</div>`).join('');
    return card('个股主力资金榜', '新浪 · 已剔除 ETF', `<div class="rk-h"><span></span><span>名称</span><span>涨跌幅</span><span></span><span>主力净额</span></div>${rows}`, { right: tabs('stockTab', [['in', '净流入'], ['out', '净流出']]) });
  };

  /* ---------- 看板:海外与港股 / 大宗商品 ---------- */
  const GLOBAL_GROUPS = [['hk', '港股', ['hkHSI', 'hkHSTECH'], '已收盘 16:08'], ['us', '美股', ['gDJIA', 'gIXIC', 'gSPX'], '周五已收盘'], ['jk', '日韩', ['gN225', 'gKS11', 'gKQ11'], '已收盘'], ['eu', '欧洲', ['gDAX', 'gUKX', 'gCAC'], '已收盘'], ['ot', '其他亚太', ['gTWII', 'gSTI', 'gSENSEX'], '已收盘']];
  const globalModule = () => {
    const st = ST(); const tab = st.globalTab; const pick = P().boardGlobal;
    const groups = GLOBAL_GROUPS.filter((g) => tab === 'all' || tab === g[0]).map(([k, n, ids, status]) => { const list = ids.filter((id) => pick.includes(id)); if (!list.length) return ''; return `<div class="bd-gp"><div class="bd-gh"><b>${n}</b><span class="sesstag"><i></i>${status}</span></div><div class="bd-idx fill" style="--cols:${Math.min(list.length, 3)}">${list.map((id) => idxCard(id, { mini: true, note: SY(id).mkt })).join('')}</div></div>`; }).join('');
    const body = groups ? `<div class="bd-gg">${groups}</div>` : '<div class="pop-empty">没有选中的指数,到 设置 → 看板 里勾选</div>';
    return card('海外与港股', '新浪 · 腾讯 · 按各市场开收盘自动降频', body, { right: tabs('globalTab', [['all', '全部'], ['hk', '港股'], ['us', '美股'], ['jk', '日韩'], ['eu', '欧洲'], ['ot', '其他']]) });
  };
  const commodityModule = () => card('大宗商品与 A50', '新浪', `<div class="bd-idx fill" style="--cols:3">${['fuGC00Y', 'fuSI00Y', 'fuCL00Y', 'fuAU0', 'fuHG00Y', 'fuCHA50'].map((id) => idxCard(id, { mini: true, note: SY(id).ex })).join('')}</div>`);

  /* ---------- 看板:整体 ---------- */
  TD.boardHtml = () => {
    const mods = P().boardMods; const vs = ST().viewState;
    const head = `<div class="bd-head"><div><h2>市场看板</h2><div class="sub">${sessionNote()}<span class="num">数据更新于 ${!vs || vs === 'normal' ? TD.fmt.clock() : '15:00:03'}</span><span>· 腾讯 / 新浪</span></div></div></div>`;
    return `<div class="board">${head}${mods.aidx ? aIdxModule() : ''}${mods.sentiment ? sentimentModule() : ''}${mods.flow ? `<div class="bd-grid2">${flowModule()}${sectorModule()}</div>` : ''}${mods.rank || mods.commodity ? `<div class="bd-grid2">${mods.rank ? stockRankModule() : ''}${mods.commodity ? commodityModule() : ''}</div>` : ''}${mods.global ? globalModule() : ''}
      <div class="bd-foot">${I('info', 12)} 资金流向按成交额划分单子大小,各家口径不同,与券商 / 其它软件的数字不会完全一致;数据来自公开接口,仅供个人参考,不构成投资建议。看板不可见或窗口关闭时不发请求。</div></div>`;
  };
  // 看板工具栏:刷新 + 自定义(弹层里勾选模块)
  const MOD_NAMES = [['aidx', 'A 股主要指数'], ['sentiment', '市场情绪(涨跌家数 / 成交额)'], ['flow', '资金流向与板块榜'], ['rank', '个股主力资金榜'], ['global', '海外与港股'], ['commodity', '大宗商品与 A50']];
  TD.boardTools = () => {
    const st = ST(); const mods = P().boardMods;
    return `<button class="btn sm plain" data-act="toast" data-arg="已刷新看板(模拟)">${I('refresh', 12)} 刷新</button><button class="btn sm ${st.boardEdit ? 'primary' : ''}" data-act="toggle" data-k="boardEdit">自定义</button>
      ${st.boardEdit ? `<div class="pop stylepop boardpop"><div class="pop-h">显示哪些模块</div>${MOD_NAMES.map(([k, t]) => `<div class="mi" data-act="toggle" data-k="prefs.boardMods.${k}"><span class="ck">${mods[k] ? I('check', 12) : ''}</span>${t}</div>`).join('')}<div class="pop-f">指数选择、打开时先显示什么 → 设置 → 看板 / 主窗口</div></div>` : ''}`;
  };
  // 设置 → 看板
  const ALL_AIDX = ['sh000001', 'sz399001', 'sz399006', 'sh000688', 'sh000300', 'sh000016', 'sh000905', 'sh000852', 'bj899050'];
  const ALL_GLOBAL = ['hkHSI', 'hkHSTECH', 'gDJIA', 'gIXIC', 'gSPX', 'gN225', 'gKS11', 'gKQ11', 'gTWII', 'gSTI', 'gSENSEX', 'gDAX', 'gUKX', 'gCAC'];
  const chipSel = (ids, picked, act) => `<div class="chipsel">${ids.map((id) => `<button class="chip ${picked.includes(id) ? 'on' : ''}" data-act="${act}" data-arg="${id}">${SY(id).name}</button>`).join('')}</div>`;
  TD.boardSettingsSec = (frm, fsec, sw, seg) => fsec('sec-board', '看板',
    frm('显示模块', '关掉的模块不会发请求。也可在看板右上角的「自定义」里临时开关。', `<div class="chipsel">${MOD_NAMES.map(([k, t]) => `<button class="chip ${P().boardMods[k] ? 'on' : ''}" data-act="toggle" data-k="prefs.boardMods.${k}">${t.replace(/(.*)(\(.*\))/, '$1')}</button>`).join('')}</div>`) +
    frm('A 股指数', '最多 8 个,按选择顺序排列;卡片点击后可查看详情并一键加入自选。', chipSel(ALL_AIDX, P().boardAIdx, 'toggleBoardA')) +
    frm('海外与港股', '日韩、欧洲、台湾等来自新浪;美股、港股来自腾讯(不使用东方财富)。', chipSel(ALL_GLOBAL, P().boardGlobal, 'toggleBoardG')) +
    frm('看板刷新', '看板可见时才请求:指数随主刷新(3 / 5 / 10 秒);情绪、资金榜单按下面的间隔合并请求。', seg('prefs.boardRefresh', [[30, '30 秒'], [60, '60 秒'], [120, '2 分钟']])) +
    frm('休市后', '收盘后保留最后一次数据,不再轮询;下一个交易日开盘前自动恢复。', '<span class="muted">自动</span>'));
  const toggleIn = (arr, id, max) => { const i = arr.indexOf(id); if (i >= 0) arr.splice(i, 1); else { arr.push(id); if (max && arr.length > max) arr.shift(); } TD.save(); TD.render(); };
  TD.actions.toggleBoardA = (el) => toggleIn(P().boardAIdx, el.dataset.arg, 8);
  TD.actions.toggleBoardG = (el) => toggleIn(P().boardGlobal, el.dataset.arg, 0);
  TD.actions.quickAdd = (el) => { const id = el.dataset.arg; const g = ST().groups.find((x) => x.id === ST().addGroupId) || ST().groups[0]; if (!TD.allItems().includes(id)) { g.items.push(id); TD.save(); } TD.toast(`已添加「${SY(id).name}」到「${g.name}」`); TD.render(); };
  if (P().boardRefresh == null) P().boardRefresh = 60;

  /* ---------- 个股详情:资金流向 / 大盘环境 ---------- */
  const flowPanel = (id) => {
    const st = ST(); const n = Number(st.flowRange) || 1; const t = flowSum(id, n); const f = flowOf(id); const s = SY(id);
    const gross = f.amt * n; const mx = Math.max(Math.abs(t.xl), Math.abs(t.l), Math.abs(t.m), Math.abs(t.s), 0.001);
    const share = { xl: 0.34, l: 0.26, m: 0.22, s: 0.18 };
    const row = (key, name) => { const net = t[key]; const g = gross * share[key]; return `<div class="tier"><span>${name}</span>${dvBar(net, mx)}<span class="io num"><em class="up">${yi((g + net) / 2)}</em><em class="down">${yi((g - net) / 2)}</em></span>${num(cls(net), yi(net, true))}</div>`; };
    const days = f.days.map((d, i) => ({ v: d.xl + d.l, i })); const hmx = Math.max(...days.map((d) => Math.abs(d.v)), 0.001);
    const hist = days.map((d) => hc(d.v, hmx, 26, n > 1 && d.i >= 10 - n ? 'hl' : n === 1 && d.i === 9 ? 'hl' : '')).join('');
    const pctOfAmt = (Math.abs(t.main) / gross) * 100;
    return `<div class="panel dx"><h5>资金流向<small>新浪 · ${s.kind === 'etf' ? 'ETF' : '个股'}</small></h5>
      <div class="flow-top"><div><span class="lab">${n === 1 ? '今日' : '近 ' + n + ' 日'}主力净流${t.main >= 0 ? '入' : '出'}</span><b class="big num ${cls(t.main)}">${yi(t.main, true)}</b></div>${tabs('flowRange', [[1, '今日'], [5, '5 日'], [10, '10 日']])}</div>
      <div class="nt" style="margin:-2px 0 8px">占成交额 ${pctOfAmt.toFixed(1)}% · 主力 = 超大单 + 大单</div>
      <div class="tier th"><span></span><span></span><span class="io"><em>流入</em><em>流出</em></span><span>净额</span></div>
      ${row('xl', '超大单')}${row('l', '大单')}${row('m', '中单')}${row('s', '小单')}
      <div class="hc-wrap"><div class="hcs tight">${hist}</div><small>近 10 日主力净额(高亮为所选区间)</small></div></div>`;
  };
  const relStrength = (id) => { const p1 = (TD.q[id].price / TD.q[id].prev - 1) * 100; const p0 = (TD.q.sh000300.price / TD.q.sh000300.prev - 1) * 100; return [p1, p0, p1 - p0]; };
  const envPanel = (id) => {
    const s = SY(id); const tot = M.up + M.down + M.flat; const rows = ['sh000001', 'sz399001', 'sz399006'].filter((x) => x !== id).map((x) => `<div class="envrow click" data-act="selectItem" data-arg="${x}"><span>${SY(x).name}</span>${TD.qtext(x, 'price')}${TD.qtext(x, 'pct')}</div>`).join('');
    let rel = '';
    if (s.kind === 'stock' || s.kind === 'etf') { const [a, b, d] = relStrength(id); rel = `<div class="hr"></div><div class="rel"><span class="lab">相对沪深 300</span><b class="num ${cls(d)}">${d >= 0 ? '跑赢' : '跑输'} ${Math.abs(d).toFixed(2)} 个百分点</b></div><div class="relbar"><i class="${cls(b)}" style="width:${Math.min(50, Math.abs(b) * 10)}%;${b >= 0 ? 'left:50%' : 'right:50%'}"></i><i class="${cls(a)} me" style="width:${Math.min(50, Math.abs(a) * 10)}%;${a >= 0 ? 'left:50%' : 'right:50%'}"></i><u></u></div><div class="relleg"><span><em class="${cls(a)}"></em>${s.name} ${pct(a)}</span><span><em class="${cls(b)} o"></em>沪深300 ${pct(b)}</span></div>`; }
    return `<div class="panel dx"><h5>大盘环境<small>腾讯 · 新浪</small></h5>${rows}<div class="hr"></div>
      <div class="env-b"><span class="up num"><b>${M.up}</b> 涨</span><div class="bd-ratio sm"><i class="up" style="width:${(M.up / tot) * 100}%"></i><i class="flat" style="width:${(M.flat / tot) * 100}%"></i><i class="down" style="width:${(M.down / tot) * 100}%"></i></div><span class="down num">跌 <b>${M.down}</b></span></div>
      <div class="env-s"><span>涨停 <b class="up num">${M.limitUp}</b></span><span>跌停 <b class="down num">${M.limitDown}</b></span><span>成交 <b class="num">${yi(M.amt)}</b></span></div>${rel}</div>`;
  };
  // 指数详情:按市场看广度(各板块涨跌家数);外盘 / 期货:其它市场联动
  const breadthPanel = (id) => {
    const map = { sh000001: 0, sz399001: 1, sz399006: 2, sh000688: 3, bj899050: 4 }; const hit = map[id];
    const rows = M.boards.map(([n, u, d, f], i) => { const t = u + d + f; return `<div class="bd-brow ${i === hit ? 'hit' : ''}"><span class="nm">${n}</span><div class="bd-ratio sm"><i class="up" style="width:${(u / t) * 100}%"></i><i class="flat" style="width:${(f / t) * 100}%"></i><i class="down" style="width:${(d / t) * 100}%"></i></div><span class="num c1"><span class="up">${u}</span>/<span class="down">${d}</span></span></div>`; }).join('');
    return `<div class="panel dx"><h5>市场广度<small>新浪 · 各板块涨 / 跌家数</small></h5>${rows}<div class="hr"></div><div class="env-s"><span>涨停 <b class="up num">${M.limitUp}</b></span><span>跌停 <b class="down num">${M.limitDown}</b></span><span>两市成交 <b class="num">${yi(M.amt)}</b></span></div><div class="nt" style="margin-top:6px">${hit != null ? '高亮行为当前指数所在市场。' : '该指数是跨市场的成分指数,不单独统计家数,显示全市场广度。'}</div></div>`;
  };
  const linkPanel = (id) => {
    const ids = ['gDJIA', 'gIXIC', 'gSPX', 'hkHSI', 'gN225', 'gKS11', 'gDAX'].filter((x) => x !== id);
    return `<div class="panel dx"><h5>全球联动<small>新浪 · 腾讯</small></h5>${ids.map((x) => `<div class="envrow click" data-act="selectItem" data-arg="${x}"><span>${SY(x).name}</span>${TD.qtext(x, 'price')}${TD.qtext(x, 'pct')}</div>`).join('')}<div class="nt" style="margin-top:6px">各市场开收盘时间不同,已收盘的指数显示上一交易日收盘数据。</div></div>`;
  };
  const exchangeNote = () => `<div class="panel dx"><h5>相关数据<small>暂无</small></h5><div class="nt">期货没有资金流向;可在「看板 → 大宗商品」里对比其它品种。</div></div>`;
  TD.detailExtra = (id) => {
    const s = SY(id); if (!s || ST().viewState === 'empty') return '';
    let a, b;
    if (s.kind === 'stock' || s.kind === 'etf') { a = flowPanel(id); b = envPanel(id); }
    else if (s.kind === 'cnindex') { a = breadthPanel(id); b = envPanel(id); }
    else if (s.kind === 'gindex') { a = linkPanel(id); b = envPanel(id); }
    else { a = linkPanel(id); b = envPanel(id); } // 期货没有资金流向:不放空面板,直接用全球联动 + 大盘环境两块填满
    return `<div class="dextra">${a}${b}</div>`;
  };

  /* ---------- 设置:整窗布局(左导航 + 右内容,滚动时高亮) ---------- */
  const curSec = () => ST().setSec || 'sec-look';
  TD.settingsWindow = (o = {}) => {
    const st = ST(); const cur = curSec(); const upd = st.update.s === 'available'; const h = o.height ? `height:${o.height}px;` : '';
    const nav = TD.settingsNav.map((g) => `<div class="sn-g">${g.g}</div>` + g.items.map((it) => `<div class="sn-i ${cur === it.id ? 'on' : ''}" data-sn="${it.id}" data-act="setSec" data-arg="${it.id}">${I(it.ic, 15)}<span>${it.t}</span>${it.id === 'sec-update' && upd ? '<i class="reddot"></i>' : ''}</div>`).join('')).join('');
    const name = (TD.settingsNav.flatMap((g) => g.items).find((x) => x.id === cur) || {}).t || '';
    return `<div class="mainwin lay-settings" style="${h}"><aside class="sw-nav"><div class="tlbar"><div class="tl"><i></i><i></i><i></i></div></div>
      <div class="sw-top"><button class="ibtn sw-back tip" data-tip="返回 (Esc)" data-act="toggleSettings">${I('chevl', 16)}</button><b>偏好设置</b></div>
      <div class="sw-search"><label class="field">${I('search')}<input data-bind="setQuery" placeholder="搜索设置" value="${TD.esc(st.setQuery || '')}">${st.setQuery ? `<span class="clr" data-act="set" data-k="setQuery" data-v="">${I('x')}</span>` : ''}</label></div>
      <div class="sw-list">${nav}<div class="sw-empty" data-sw-empty style="display:none">没有匹配的设置</div></div>
      <div class="sw-foot"><span>TrendDash ${TD.version}</span><span class="spacer"></span><kbd>⌘,</kbd></div></aside>
      <section class="sw-main"><div class="sw-bar"><span class="crumb">偏好设置<i>›</i><b data-crumb>${name}</b></span></div><div class="mw-scroll sw-scroll" id="mwScroll">${TD.settingsHtml()}</div></section>${TD.modalHtml('main')}</div>`;
  };
  let spyLock = 0;
  const secEls = (sc) => [...sc.querySelectorAll('.fsec')].filter((e) => e.style.display !== 'none');
  const paintNav = (id, host) => { const root = host || document; ST().setSec = id; root.querySelectorAll('.sn-i').forEach((e) => e.classList.toggle('on', e.dataset.sn === id)); const nm = (TD.settingsNav.flatMap((g) => g.items).find((x) => x.id === id) || {}).t; root.querySelectorAll('[data-crumb]').forEach((e) => (e.textContent = nm || '')); };
  const spy = (sc) => {
    if (Date.now() < spyLock) return; const els = secEls(sc); if (!els.length) return; const top = sc.getBoundingClientRect().top + 24; let cur = els[0];
    els.forEach((e) => { if (e.getBoundingClientRect().top <= top) cur = e; }); paintNav(cur.id, sc.closest('.lay-settings'));
  };
  document.addEventListener('scroll', (e) => { const t = e.target; if (t && t.id === 'mwScroll' && ST().settings) spy(t); }, true);
  TD.actions.setSec = (el) => {
    const id = el.dataset.arg; const sc = TD.$('#mwScroll'); const sec = sc && sc.querySelector('#' + id); if (!sec) return;
    spyLock = Date.now() + 700; paintNav(id, el.closest('.lay-settings')); sc.scrollTo({ top: sec.offsetTop - 8, behavior: 'smooth' });
  };
  // 搜索设置:只显示命中的行 / 分区(DOM 过滤,不改数据)
  const applyFilter = () => {
    const st = ST(); if (!st.settings) return; const root = TD.$('.lay-settings'); if (!root) return; const q = (st.setQuery || '').trim().toLowerCase(); let any = false;
    root.querySelectorAll('.fsec').forEach((sec) => {
      const titleHit = !q || sec.querySelector('h4').textContent.toLowerCase().includes(q); let vis = 0;
      sec.querySelectorAll('.fgrp > .frm, .fgrp > .prov, .fgrp > .notes-box').forEach((r) => { const hit = titleHit || r.textContent.toLowerCase().includes(q); r.style.display = hit ? '' : 'none'; if (hit) vis++; });
      sec.querySelectorAll('.fgrp > div[data-prov-list], .fgrp > div[data-upd]').forEach((r) => { const hit = titleHit || r.textContent.toLowerCase().includes(q); r.style.display = hit ? '' : 'none'; if (hit) vis++; });
      sec.style.display = vis || titleHit ? '' : 'none'; if (sec.style.display === '') any = true;
      const nav = root.querySelector(`.sn-i[data-sn="${sec.id}"]`); if (nav) nav.style.opacity = sec.style.display === 'none' ? '.3' : '';
    });
    const em = root.querySelector('[data-sw-empty]'); if (em) em.style.display = any ? 'none' : '';
    const sc = TD.$('#mwScroll'); const end = sc && sc.querySelector('.set-end'); if (sc && end) end.style.height = Math.max(40, sc.clientHeight - 220) + 'px';
    if (sc) spy(sc);
  };
  const pq = TD.paintQuotes; TD.paintQuotes = function () { if (pq) pq.apply(this, arguments); applyFilter(); };
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && ST().settings && !ST().modal && !ST().addOpen && !(e.target.closest && e.target.closest('input'))) { ST().settings = false; TD.render(); } });
  // 嵌入多个窗口状态时临时覆盖状态(只用于渲染静态预览)
  TD.withState = (over, fn) => {
    const st = ST(); const keep = {}; Object.keys(over).forEach((k) => { keep[k] = st[k]; st[k] = k === 'prefs' ? Object.assign({}, st.prefs, over.prefs) : over[k]; });
    try { return fn(); } finally { Object.keys(keep).forEach((k) => (st[k] = keep[k])); }
  };

  /* ======================================================================
     待确认页面
     ====================================================================== */
  const sec = TD.sec;
  // 表格单元格里的 `代码` 记法转成 <code>
  const mdc = (v) => (typeof v === 'string' ? v.replace(/`([^`]+)`/g, '<code class="k">$1</code>') : v);
  const tbl = (h, rows, ...r) => TD.tbl(h, rows.map((row) => row.map(mdc)), ...r);
  const tag = (t, c) => `<span class="tag ${c || ''}">${t}</span>`;

  /* ---------- ③ 数据源盘点与替换 ---------- */
  TD.reg({
    id: 'datasrc', group: G, title: '③ 数据源盘点与替换', h1: '数据源:现状盘点、东财替换与新数据的来源',
    lead: '先回答你的三个问题:<b>现在用了哪些源</b>(5 个)· <b>哪个更好</b>(腾讯、新浪最稳,东财已不可用)· <b>资金流向、大盘数据从哪来</b>(新浪的资金流接口 + 全市场榜单,不需要东财)。下面的探测结果都是我在你这台机器上实际请求得到的(2026-12-12 15:2x),不是推测。',
    render() {
      const ok = tag('可用', 'ok'); const bad = tag('不可用', 'bad'); const warn = tag('受限', 'warn');
      return sec('1. 现状:代码里实际用了 5 个源', '路由器 `NewDefaultRouter` 装配的五源;每个能力(行情 / 分时 / K 线 / 搜索 / 期货)按「延迟 × (1 + 5 × 失败率)」排序,失败熔断。', tbl(['数据源', '现在承担什么', '接口域名', '本机实测(连续 3 次)', '结论'], [
        ['<b>腾讯</b>', 'A 股 / ETF / 指数行情、分时、日周月 K、搜索;港股、美股指数行情与 K 线', 'qt.gtimg.cn · web.ifzq.gtimg.cn · smartbox.gtimg.cn', `${ok} 200 · 110 – 150 ms`, tag('保留 · 主源', 'ok')],
        ['<b>新浪</b>', '行情、5/15/30/60 分钟 K、国内外期货、全球指数(日经、KOSPI、台湾、欧洲…)、搜索', 'hq.sinajs.cn · quotes.sina.cn · stock2.finance.sina.com.cn · suggest3.sinajs.cn', `${ok} 200 · 90 – 110 ms`, tag('保留 · 主源,并新增资金流 / 榜单', 'ok')],
        ['<b>东方财富</b>', 'A 股行情 / 分时 / 搜索(与腾讯、新浪重复);期货与外盘的主要来源', 'push2.eastmoney.com · push2his · searchapi', `${bad} 连接直接失败(curl exit 7,没有任何响应)`, tag('移除', 'bad')],
        ['<b>雅虎财经</b>', '全球指数 / 期货的行情、分时、K 线', 'query1 / query2.finance.yahoo.com', `${warn} HTTP 429(限流;这是不带 Cookie / UA 的裸请求,代码里的请求头待复测)`, tag('降为末位兜底(只管日韩 K 线)', 'warn')],
        ['<b>TradingView</b>', '现货黄金、部分外盘品种', 'scanner.tradingview.com · cn.tradingview.com', `${ok} 200 · 320 – 630 ms`, tag('保留 · 外盘兜底', 'ok')],
      ]) + '<div class="hint" style="margin-top:8px">公开接口没有 SLA,探测只能说明「此刻、此处」可用。所以方案仍然是多源 + 熔断 + 自动切换,而不是押某一家。</div>') +
        sec('2. 每一类数据:换成谁、备份是谁', '「已验证」= 我用真实请求拿到了数据并核对过;「待验证」= 接口存在但需要在交易时段再确认。', tbl(['数据', '主源', '备份', '怎么取', '状态'], [
          ['A 股 / ETF / 指数 实时行情', '腾讯', '新浪', '`qt.gtimg.cn/q=` 一次请求批量取(看板 9 个指数 1 次请求)', tag('已验证', 'ok')],
          ['分时 / 日周月 K', '腾讯', '新浪', '`web.ifzq.gtimg.cn/appstock/app/fqkline/get`;新浪 `getKLineData`', tag('已验证', 'ok')],
          ['5/15/30/60 分钟 K', '新浪', '—', '`scale=5/15/30/60`;只有 A 股、ETF、指数', tag('已验证', 'ok')],
          ['搜索', '腾讯 smartbox', '新浪 suggest3', '去掉东财 searchapi', tag('已验证', 'ok')],
          ['国内 / 外盘期货', '新浪', 'TradingView · 腾讯', '`nf_` / `hf_` 代码;27 个预设里<b>没有一个只靠东财</b>(已逐条核对)', tag('已验证', 'ok')],
          ['全球指数行情', '新浪', '腾讯(美 / 港)', '`znb_NKY / znb_KOSPI / znb_TWJQ / znb_DAX / znb_UKX / znb_CAC / gb_$dji / gb_ixic / gb_inx`;德 / 英 / 法 / 纳指 100 原本没配新浪代码,可以补上,减少对雅虎的依赖', tag('已验证', 'ok')],
          ['全球指数 K 线', '腾讯(美 / 港)', '新浪(美)· TradingView · 雅虎(日韩)', '`fqkline/get?param=us.DJI` 与 `hkHSI` 已验证;日韩台暂无免费稳定接口,走兜底', tag('美 / 港已验证', 'ok')],
          ['<b>个股 / ETF 资金流向</b>(分档、近 N 日)', '新浪', '—(无备源,失败时面板显示「暂无」)', '`MoneyFlow.ssl_qsfx_zjlrqs`(日序列)· `ssl_qsfx_lscjfb`(超大 / 大 / 中 / 小单)。已核对:各档净额之和 = 总净额', tag('已验证(收盘数据)', 'ok')],
          ['<b>行业 / 概念资金榜</b>', '新浪', '—', '`MoneyFlow.ssl_bkzj_bk`:行业(fenlei=0)已验证;概念、地域参数实现时再验证', tag('行业已验证', 'ok')],
          ['<b>个股主力资金榜</b>', '新浪', '—', '`MoneyFlow.ssl_bkzj_ssggzj`;榜单里会混入 ETF,需按代码段过滤', tag('已验证', 'ok')],
          ['<b>涨跌家数 / 涨停跌停 / 涨跌分布 / 分板块广度</b>', '新浪全市场榜单(本地统计)', '同花顺 `d.10jqka.com.cn/v2/realhead`(上证 / 深证 / 创业板各一次请求,含涨跌家数;无 SLA,需 Referer)', '`Market_Center.getHQNodeData?node=hs_a`,每页最多 100 条,全市场约 55 页并发取;我用它核对过:上证 2317 只,涨 1270 / 跌 973 / 平 74,与同花顺的 1293 / 989 基本一致', tag('已验证', 'ok')],
          ['两市成交额', '腾讯', '—', '上证 + 深证 指数行情里的成交额字段相加,不需要额外请求', tag('已验证', 'ok')],
          ['北向资金', '不做', '—', '交易所 2024 年 8 月调整后不再披露实时 / 日度净买入,免费接口拿不到可靠数据,做出来也是错的', tag('不做', 'warn')],
        ])) +
        sec('3. 请求预算:只在看得见的时候请求', '', tbl(['场景', '请求', '频率', '说明'], [
          ['看板可见', '指数 1 次(腾讯)+ 海外 1 – 2 次(新浪 / 腾讯)', '随主刷新(3 / 5 / 10 秒);已收盘的市场降频或停止', '与菜单栏 / Popover 共用同一份指数请求,不重复'],
          ['看板可见 · 情绪与资金', '全市场榜单 ≈ 55 次(并发 6)+ 资金榜 2 – 3 次', '默认 60 秒(设置里 30 秒 / 60 秒 / 2 分钟)', '约 1 – 2 秒完成;盘后只拉一次并缓存'],
          ['打开某只个股', '资金流向 2 次(日序列 + 分档)', '60 秒', '切走即停;休市只请求一次'],
          ['窗口关闭 / 看板不可见', '0', '—', '与现在「盘后与夜间不后台轮询」的规则一致'],
        ])) +
        sec('4. 风险与取舍(请你知道)', '', `<div class="grid g2"><div class="card"><b>为什么不继续用东财</b><p class="muted" style="font-size:12px;margin:6px 0 0">你已经遇到限流,我这边连接都建立不起来。它的优势是字段全,但代价是随时被限。腾讯 + 新浪覆盖了行情、K 线、期货、全球指数,资金流和榜单新浪也有,所以没有必要保留。</p></div>
          <div class="card"><b>资金流向的口径</b><p class="muted" style="font-size:12px;margin:6px 0 0">新浪按成交额把单子分成超大 / 大 / 中 / 小四档,「主力」我定义为超大 + 大。各家(东财、同花顺、券商)口径不同,数字<b>不会一致</b>,界面上会写明「新浪口径」。</p></div>
          <div class="card"><b>非官方接口的风险</b><p class="muted" style="font-size:12px;margin:6px 0 0">字段、限流、Referer 要求都可能变。对策:每个接口有独立的解析测试与样本;失败时只让对应模块显示「暂无」,不影响行情主流程;熔断沿用现有机制。</p></div>
          <div class="card"><b>兼容性</b><p class="muted" style="font-size:12px;margin:6px 0 0">期货标的 ID 目前沿用东财 secid 的写法(如 <code class="k">113.cum</code>),它只是内部标识、用户的自选里已经存了,<b>不改</b>,只是不再请求东财。设置里数据源列表去掉东财,旧数据不受影响。</p></div></div>`) +
        sec('5. 确认后的实现顺序', '', tbl(['步骤', '内容'], [['1', '移除 Eastmoney provider、路由权重、设置与文案里的「东财」;补上德 / 英 / 法 / 纳指 100 的新浪代码'], ['2', '新增 market 数据层:指数批量、全市场榜单统计(涨跌家数 / 分布 / 涨停跌停)、资金流(个股 / 行业 / 个股榜),各带解析测试与样本'], ['3', '看板页、个股资金流向与大盘环境面板、设置页整窗化、紧凑窗口按钮'], ['4', '在交易时段实测一遍资金流刷新与榜单耗时(收盘后只能验证到收盘数据)']]));
    },
  });

  /* ---------- ④ 首页看板 + 个股新数据 ---------- */
  const win = (over, prefs, h) => TD.withState(Object.assign({ prefs: prefs || {} }, over), () => TD.mainWindow({ height: h || 720 }));
  TD.reg({
    id: 'board', group: G, title: '④ 首页看板与个股新数据', h1: '首页看板 + 个股页新增「资金流向」「大盘环境」',
    lead: '看板是主窗口的一个入口:分类栏最上面的「看板」(不是某个分类,所以和「全部」分开)。选中它时,标的列表让位,整个右侧给大盘信息;点任一指数 / 个股卡片进入详情,详情页下方新增两块面板。下面是可操作的真窗口。',
    render() {
      const st = ST();
      return `<div class="row wrap" style="margin-bottom:12px;gap:14px"><span class="muted">当前视图</span>${TD.seg('view', [['board', '看板'], ['list', '标的详情']])}<span class="muted" style="margin-left:10px">详情品种</span><div class="seg">${[['sh600519', 'A 股'], ['sh588000', 'ETF'], ['sh000001', 'A 股指数'], ['gDJIA', '全球指数'], ['fuGC00Y', '期货']].map(([id, t]) => `<button class="${st.sel === id && st.view === 'list' ? 'on' : ''}" data-act="selectItem" data-arg="${id}">${t}</button>`).join('')}</div></div>
        <div class="row wrap" style="margin-bottom:14px;gap:14px"><span class="muted">图表状态</span>${TD.seg('viewState', [['normal', '交易中'], ['closed', '周末休市'], ['holiday', '节假日休市']])}</div>
        ${TD.mainWindow({ height: 820 })}` +
        sec('设计说明', '', tbl(['区域', '设计', '为什么这样做'], [
          ['入口', '分类栏最顶部「看板」,图标 + 一行摘要(上证涨跌 · 涨跌家数)。窄轨道 / 胶囊条 / 标题下拉里同样有「看板」入口', '它是「页面」不是「分类」,所以与「全部」之间用分隔线隔开;摘要让你不点开也能瞄一眼大盘'],
          ['打开时先显示', '设置 → 主窗口 →「打开时先显示」:看板(默认)/ 上次的标的', '默认看板符合「首页」的想法;习惯直接看自选的可以改回去'],
          ['A 股主要指数', '8 个卡片(可选 9 个候选,最多 8):现价、涨跌额 / 幅、分时走势、成交额;点击进详情,右键同自选(固定到菜单栏 / 加入悬浮窗 / 加入自选)', '一次腾讯请求;卡片复用自选里的行情组件,涨跌色、闪色、摸鱼模式全部一致'],
          ['市场情绪', '上涨 / 平盘 / 下跌家数 + 比例条;涨停 / 跌停;13 档涨跌分布柱图;右侧两市成交额(较昨日放量 / 缩量)与 5 个板块的涨跌广度', '涨跌家数是最常看的「赚钱效应」指标;分布图能看出是普涨、普跌还是分化'],
          ['资金流向', '全市场主力净额(大数字 + 超大 / 大 / 中 / 小四档对称条)+ 近 5 日;板块榜(行业 / 概念 × 净流入 / 净流出)+ 个股主力榜', '对称条一眼看出资金往哪边流;主力口径写在副标题里,避免被当成「官方数字」'],
          ['海外与港股', '港股、美股、日韩、欧洲、其他亚太,每组一个小标题 + 开收盘状态;顶部分段可只看一个市场', '日韩台这几天波动大,单独成组;已收盘的显示上一交易日收盘,不假装实时'],
          ['大宗商品与 A50', '纽约金 / 银 / 原油、沪金、COMEX 铜、富时 A50 期货,迷你卡片', '期货夜盘与 A 股明早开盘的联动,是「看板」的常见需求'],
          ['自定义', '看板右上角「自定义」勾选模块;设置 → 看板 选指数、选海外市场、看板刷新频率', '关掉的模块不发请求,省流量也省被限流的风险'],
          ['个股新面板', '详情下方两列:<b>资金流向</b>(今日 / 5 日 / 10 日,四档流入 / 流出 / 净额 + 近 10 日主力柱图)、<b>大盘环境</b>(其余两大指数、涨跌家数、涨停跌停、相对沪深 300 强弱)', 'A 股 / ETF 才有资金流向;指数显示「市场广度」;外盘 / 期货显示「全球联动」;没有数据的面板整块不出现,不放空表格'],
        ])) +
        tips2(['点分类栏最上面的「看板」→ 全宽看板;点任一指数卡片 → 详情,再点分类栏「全部」回到列表', '看板右上角「自定义」勾掉几个模块,看布局如何收拢', '在「资金榜」里切换 行业 / 概念、净流入 / 净流出', '切到「周末休市」:看板头部变为「休市 · 下次开盘…」,数据保留最后一次', '到 偏好设置 → 看板,选 A 股指数与海外市场']);
    },
  });
  function tips2(arr) { return `<div class="card" style="margin-top:12px"><b>试一试</b><ul style="margin:8px 0 0;padding-left:18px;line-height:1.9">${arr.map((t) => `<li>${t}</li>`).join('')}</ul></div>`; }

  /* ---------- ⑤ 设置页整窗化 ---------- */
  TD.reg({
    id: 'settingsux', group: G, title: '⑤ 设置页重设计', h1: '设置:整窗显示,左侧分类导航 + 右侧内容',
    enter() { ST().settings = true; ST().setSec = 'sec-look'; },
    lead: '原先设置只占主窗口右侧,左边还留着分类栏和标的列表,没有意义。现在点设置后<b>整个窗口都是设置</b>:左边是分类导航(分三组:显示 / 行情与数据 / 系统),右边是当前分区的内容;向下滚动时左侧高亮跟着变,点左侧会平滑滚动到对应分区。',
    render() {
      const st = ST(); const open = st.settings;
      return `<div class="row wrap" style="margin-bottom:12px;gap:14px"><button class="btn ${open ? '' : 'primary'}" data-act="toggleSettings">${open ? '关闭设置窗口(回到主窗口)' : '打开设置窗口'}</button><span class="muted">也可以在设置窗口里按 Esc 或点左上「返回」</span></div>
        ${TD.mainWindow({ height: 760 })}` +
        sec('设计说明', '', tbl(['区域', '设计', '细节'], [
          ['整体', '设置打开后替换整个主窗口:左 208pt 导航(毛玻璃底色)+ 右侧内容;最小 860 × 560', '不再保留分类栏 / 标的列表;「返回」回到进入设置前的状态(看板或某只标的)'],
          ['左上角', '红黄绿按钮 → 「‹ 返回」+「偏好设置」标题 → 搜索框', '返回放在最显眼的位置;窗口按钮已缩小(见「⑥ 窗口按钮」)'],
          ['导航', '12 个分区分三组:显示(外观 / 主窗口 / 看板 / 菜单栏 / 悬浮迷你窗)· 行情与数据(刷新 / 数据源 / 交易日历 / 提醒)· 系统(通用 / 备份与迁移 / 软件更新 / 关于)', '每项 15pt 线性图标 + 名称;有新版本时「软件更新」右上角红点'],
          ['高亮', '右侧滚动时,<b>最靠近顶部的分区</b>对应的导航项高亮,顶部面包屑同步显示「偏好设置 › 当前分区」', '点导航项:平滑滚动到该分区并立即高亮(滚动期间锁定 0.7 秒,不会闪过中间项);最后两个分区下方留出空白,保证也能滚到顶部并高亮'],
          ['搜索设置', '左侧搜索框按「分区名 + 设置项名称与说明」过滤右侧内容,没有命中的分区在导航里变淡', '例如搜「东财」「通知」「快捷键」「红涨」'],
          ['内容区', '最大宽度 640pt 居中;分区标题 15pt 半粗体;分组圆角卡片沿用 macOS grouped form', '宽窗口下不会把一行拉得太长,开关 / 分段控件始终靠右对齐'],
          ['不透明键盘', 'Esc 关闭设置;⌘, 打开 / 关闭;←→ 不占用', '与系统 App 的偏好设置习惯一致'],
          ['新增 / 调整的项', '主窗口:打开时先显示;看板:模块 / 指数 / 海外市场 / 刷新;通用:窗口左上角按钮(紧凑 / 系统原生);数据源:去掉东财', '见 ⑥ 与 ③'],
        ])) + tips2(['在搜索框输入「通知」「快捷键」「数据源」看过滤效果', '点左侧「数据源」「关于」,看高亮与平滑滚动', '滚动右侧,观察左侧高亮与顶部面包屑一起变化', '浅色 / 深色都看一眼(顶栏切换外观)']);
    },
  });

  /* ---------- ⑥ 窗口按钮紧凑化 ---------- */
  const lightsDemo = (mode) => `<div class="lights-demo" data-lights-demo="${mode}"><div class="tl"><i></i><i></i><i></i></div></div>`;
  TD.reg({
    id: 'winchrome', group: G, title: '⑥ 窗口左上角按钮', h1: '窗口按钮:缩小,并把标题栏压低',
    lead: 'macOS 原生的红黄绿按钮直径 12pt、间距 8pt,配合 52pt 高的标题栏,在窄侧栏里显得很占地方。新方案:按钮 10pt、间距 6pt,标题栏高度 40pt(省出 12pt 纵向空间),悬停时才显示 × − ⤢ 符号。',
    render() {
      const L = P().lights;
      return sec('1. 对比', '', `<div class="grid g2"><div class="card"><b>系统原生(现状)</b><div class="lights-box" data-lights="system">${lightsDemo('system')}<span class="muted">标题栏 52pt · 按钮 12pt · 间距 8pt</span></div></div><div class="card"><b>紧凑(推荐,默认)</b><div class="lights-box" data-lights="compact">${lightsDemo('compact')}<span class="muted">标题栏 40pt · 按钮 10pt · 间距 6pt</span></div></div></div>
        <div class="row" style="margin-top:12px;gap:12px"><span class="muted">当前设置</span>${TD.seg('prefs.lights', [['compact', '紧凑'], ['system', '系统原生']])}<span class="hint">切换后下面的真窗口和全站所有窗口同步变化</span></div>`) +
        sec('2. 在真窗口里看', '', TD.mainWindow({ height: 520 })) +
        sec('3. 怎么实现(含代价)', '', tbl(['', '做法', '好处', '代价 / 风险'], [
          [tag('推荐', 'ok') + ' 紧凑', 'MyGO 窗口选项 <code class="k">HideWindowButtons: true</code> 隐藏系统按钮,界面自己画 10pt 的三个圆点,点击调用 <code class="k">Close / Minimize / Maximize</code>;标题栏高度由我们自己的工具栏决定(40pt)', '真正变小;和侧栏、工具栏对齐;悬停符号可控', '失去系统原生的辅助功能标注(需手动补 accessibility label)和「按住 ⌥ 点绿色 = 缩放 / 全屏」这类细节;全屏时需自己隐藏按钮'],
          ['系统原生', '保留 <code class="k">TitleBarHiddenInset</code>;只用 <code class="k">TrafficLightPosition</code> 把按钮上移 / 左移,标题栏同样压到 40pt', '完全原生行为', '按钮本身<b>不能缩小</b>(AppKit 固定 12pt),只能挪位置与压低标题栏'],
        ])) + `<div class="note"><b>建议:</b>默认「紧凑」,设置 → 通用 → 「窗口左上角的按钮」可改回「系统原生」。我没法在原型里验证 macOS 对自绘按钮的全部系统行为(全屏、Stage Manager、辅助功能),实现时会逐项实测;如果有硬伤,就退回「系统原生 + 压低标题栏」。</div>`;
    },
  });

  /* ---------- ⑦ 综合检查 ---------- */
  TD.reg({
    id: 'review', group: G, title: '⑦ 综合检查(请确认)', h1: '综合检查:这一轮改了什么、哪些要你拍板',
    lead: '我把整套原型从头过了一遍(菜单栏 / Popover / 主窗口 / 看板 / 设置 / 悬浮窗),按「布局是否合理、信息是否重复、不同窗口宽度是否会挤坏」逐项检查,下面是结论与需要你确认的决定。',
    render() {
      return sec('1. 本轮改动一览', '', tbl(['项', '改动', '状态'], [
        ['数据源', '移除东财;腾讯 + 新浪为主,TradingView / 雅虎只做外盘 K 线兜底;新增资金流 / 全市场榜单数据来自新浪', tag('待你确认(见 ③)', 'warn')],
        ['看板', '分类栏最顶部入口;8 个指数卡片、市场情绪、资金流向、板块 / 个股榜、海外与港股、大宗商品', tag('待你确认(见 ④)', 'warn')],
        ['个股页', '新增资金流向、大盘环境;指数显示市场广度;外盘 / 期货显示全球联动', tag('待你确认(见 ④)', 'warn')],
        ['设置', '整窗化 + 左导航滚动高亮 + 搜索;新增看板、窗口按钮、打开时先显示', tag('待你确认(见 ⑤)', 'warn')],
        ['窗口按钮', '10pt、间距 6pt、标题栏 40pt,可切回系统原生', tag('待你确认(见 ⑥)', 'warn')],
        ['顶部工具栏', '主窗口右侧顶栏由 52pt 压到 40pt;分类栏 / 列表栏标题随之对齐', tag('已调整', 'ok')],
      ])) + sec('2. 我检查出并已处理的布局问题', '', tbl(['问题', '处理'], [
        ['设置页挤在右侧,左边还有两栏(分类 + 列表)却与设置无关', '整窗化,左导航 + 右内容'],
        ['设置页顶部「快速跳转」12 个胶囊挤成两行,滚动时不知道在哪', '换成左侧导航 + 滚动高亮 + 面包屑'],
        ['窗口左上角按钮 + 52pt 标题栏浪费纵向空间,窄轨道里按钮还要缩放', '紧凑按钮 + 40pt 标题栏,轨道里不再需要缩放'],
        ['看板入口放哪:与「全部」同级会被误认为一个分类', '放在分类栏最上面,与分类之间用分隔线隔开;其它三种样式里同样有入口'],
        ['看板在窄窗口(窄轨道 / 胶囊样式)下:指数卡片一行放不下', '卡片网格自适应:4 列 → 3 列 → 2 列;分类栏收起时看板更宽'],
        ['个股页新增两块面板后,窄窗口下两列会挤', '≥ 760pt 两列并排,更窄时上下堆叠'],
        ['原型里数据源仍写着「东财」(设置、搜索结果、指数概览、示例品种来源标注)', '已全部替换为腾讯 / 新浪'],
      ])) + sec('3. 需要你拍板的 5 件事', '', `<div class="grid g2">
        <div class="card"><b>① 数据源</b><p class="muted" style="font-size:12px;margin:6px 0 0">同意去掉东财、以腾讯 + 新浪为主吗?雅虎是否直接降到最后一位(我倾向保留作日韩 K 线兜底)?</p></div>
        <div class="card"><b>② 看板默认打开</b><p class="muted" style="font-size:12px;margin:6px 0 0">打开主窗口默认先看「看板」,还是仍然回到上次的标的?(设置里可改,这里问的是默认值)</p></div>
        <div class="card"><b>③ 窗口按钮</b><p class="muted" style="font-size:12px;margin:6px 0 0">接受自绘的紧凑按钮吗?它会失去 ⌥ 点绿色等细节;不接受就用「系统原生 + 压低标题栏」。</p></div>
        <div class="card"><b>④ 资金流向口径</b><p class="muted" style="font-size:12px;margin:6px 0 0">主力 = 超大单 + 大单(新浪口径),界面里标注「新浪口径」。可以接受与其它软件数字不一致吗?</p></div>
        <div class="card"><b>⑤ 看板刷新</b><p class="muted" style="font-size:12px;margin:6px 0 0">情绪与资金榜默认 60 秒一次(约 55 个并发请求,1–2 秒完成)。担心限流的话改 2 分钟,或只在看板可见时请求(已是这样)。</p></div></div>`) +
        sec('4. 我没法验证的', '', `<ul style="line-height:1.9;margin:0;padding-left:18px"><li>资金流向 / 榜单接口在<b>交易时段</b>的实时更新频率(现在是周六,只能验证到周五收盘数据)</li><li>自绘红黄绿按钮在 macOS 全屏 / Stage Manager / 辅助功能下的表现</li><li>雅虎 429 是否因为请求头;需要在代码里的真实请求头下再测一次</li><li>原型里所有数字是模拟值(取数口径与字段已用真实接口核对)</li></ul>`);
    },
  });
})();
