/* ==========================================================
   core.js — 原型核心:全局状态、模拟行情、数据源路由模拟、
   右键菜单 / Toast / 动作分发等基础设施
   ========================================================== */
(function () {
  'use strict';
  const TD = (window.TD = { pages: {}, actions: {}, nav: [], ctxMenus: {}, mounts: [] });

  // 注册页面:{id, group, title, h1, lead, render(), mount(root), enter()}
  TD.reg = (p) => { TD.pages[p.id] = p; TD.nav.push(p); };

  /* ---------- 基础工具 ---------- */
  TD.$ = (s, r = document) => r.querySelector(s);
  TD.$$ = (s, r = document) => [...r.querySelectorAll(s)];
  TD.esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  const hash = (str) => { let h = 2166136261; for (const c of str) { h ^= c.charCodeAt(0); h = Math.imul(h, 16777619); } return h >>> 0; };
  const rng = (seed) => { let t = seed >>> 0; return () => { t += 0x6d2b79f5; let r = Math.imul(t ^ (t >>> 15), 1 | t); r ^= r + Math.imul(r ^ (r >>> 7), 61 | r); return ((r ^ (r >>> 14)) >>> 0) / 4294967296; }; };
  TD.hash = hash; TD.rng = rng;

  /* ---------- 内联图标(SF Symbols 风格的线性简化版) ---------- */
  const IC = {
    minus: '<path d="M5 12h14"/>',
    bell: '<path d="M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 1.5h-15zM10 20.5a2 2 0 0 0 4 0"/>',
    plus: '<path d="M12 5v14M5 12h14"/>', search: '<circle cx="11" cy="11" r="6.5"/><path d="m20 20-4.2-4.2"/>', x: '<path d="M6 6l12 12M18 6 6 18"/>',
    sliders: '<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>',
    gear: '<circle cx="12" cy="12" r="3"/><path d="M12 2.5v3M12 18.5v3M2.5 12h3M18.5 12h3M5.3 5.3l2.1 2.1M16.6 16.6l2.1 2.1M18.7 5.3l-2.1 2.1M7.4 16.6l-2.1 2.1"/>',
    sidebar: '<rect x="3" y="4.5" width="18" height="15" rx="3"/><path d="M9.5 4.5v15"/>',
    foldergear: '<path d="M3 7.5a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M12 11v5M9.5 13.5h5"/>',
    folder: '<path d="M3 7.5a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
    pin: '<path d="M9 4h6l-1 5 3 3H7l3-3zM12 12v8"/>', window: '<rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="M3 9.5h18"/>',
    windows: '<rect x="8" y="8" width="13" height="11" rx="2"/><path d="M5 15V7a2 2 0 0 1 2-2h8"/>',
    star: '<path d="m12 3.5 2.6 5.4 5.9.8-4.3 4.1 1 5.9L12 17l-5.2 2.7 1-5.9-4.3-4.1 5.9-.8z"/>',
    chevr: '<path d="m9 6 6 6-6 6"/>', chevl: '<path d="m15 6-6 6 6 6"/>', chevd: '<path d="m6 9 6 6 6-6"/>', check: '<path d="m5 12.5 4.5 4.5L19 7.5"/>',
    trash: '<path d="M4 7h16M9 7V4.5h6V7M6.5 7l1 13h9l1-13"/>', grip: '<path d="M5 8h14M5 12h14M5 16h14"/>',
    link: '<path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"/>',
    antenna: '<circle cx="12" cy="12" r="1.5"/><path d="M8.5 8.5a5 5 0 0 0 0 7M15.5 8.5a5 5 0 0 1 0 7"/>',
    lock: '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
    eyeoff: '<path d="M3 3l18 18M10.6 5.2A9.5 9.5 0 0 1 21 12a14 14 0 0 1-3 3.8M6.6 6.7A14 14 0 0 0 3 12c1.8 3.6 5.2 6 9 6a9 9 0 0 0 3.2-.6"/>',
    refresh: '<path d="M20 11a8 8 0 0 0-14-4.5L4 9M4 4v5h5M4 13a8 8 0 0 0 14 4.5L20 15M20 20v-5h-5"/>',
    download: '<path d="M12 4v11M7.5 11 12 15.5 16.5 11M5 19.5h14"/>', upload: '<path d="M12 15V4M7.5 8 12 3.5 16.5 8M5 19.5h14"/>',
    chart: '<path d="M4 19V5M4 19h16M8 15l3-4 3 2.5 4-6"/>', bolt: '<path d="M13 3 5 14h6l-1 7 8-11h-6z"/>',
    moon: '<path d="M20 14.5A8.5 8.5 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5z"/>', sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2.5M12 19v2.5M2.5 12H5M19 12h2.5M5.3 5.3l1.8 1.8M16.9 16.9l1.8 1.8M18.7 5.3l-1.8 1.8M7.1 16.9l-1.8 1.8"/>',
    grid: '<rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8v.1"/>', warn: '<path d="M12 4 2.8 19.5h18.4z"/><path d="M12 10v4.5M12 17v.1"/>',
    wifi: '<path d="M3 9.5a14 14 0 0 1 18 0M6 13a9.5 9.5 0 0 1 12 0M9 16.5a5 5 0 0 1 6 0M12 20v.1"/>', battery: '<rect x="3" y="8" width="16" height="9" rx="2.5"/><path d="M21 11v3"/>',
    keyboard: '<rect x="2.5" y="6" width="19" height="12" rx="2.5"/><path d="M6 10h.1M9.5 10h.1M13 10h.1M16.5 10h.1M7 14.5h10"/>',
    cursor: '<path d="m5 3 14 8-6 1.6L10 19z"/>', fish: '<path d="M3 12c3-5 9-6 14-2l4-3v10l-4-3c-5 4-11 3-14-2z"/><path d="M15 11.5h.1"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>', db: '<ellipse cx="12" cy="6" rx="7" ry="3"/><path d="M5 6v6c0 1.7 3.1 3 7 3s7-1.3 7-3V6M5 12v6c0 1.7 3.1 3 7 3s7-1.3 7-3v-6"/>',
    news: '<path d="M5 5h11v14H7a2 2 0 0 1-2-2zM16 9h3v8a2 2 0 0 1-2 2M8 9h5M8 12h5M8 15h3"/>', rank: '<path d="M5 20v-7h4v7M10 20V5h4v15M15 20v-10h4v10"/>', tag: '<path d="M4 12V4h8l8 8-8 8z"/><circle cx="8.5" cy="8.5" r="1"/>', trend: '<path d="M4 17l5-5 3 3 7-8M15 7h4v4"/>', help: '<circle cx="12" cy="12" r="9"/><path d="M9.5 9.500a2.500 2.500 0 1 1 3.500 2.300c-.7.4-1 .9-1 1.700M12 17v.1"/>',
    shield: '<path d="M12 3 4.5 6v6c0 4.5 3 7.5 7.5 9 4.5-1.500 7.5-4.500 7.5-9V6z"/>', box: '<path d="m12 3 8.5 4.5v9L12 21l-8.5-4.5v-9zM12 12l8.5-4.5M12 12v9M12 12 3.5 7.5"/>',
  };
  TD.icon = (n, size) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"${size ? ` style="width:${size}px;height:${size}px"` : ''}>${IC[n] || ''}</svg>`;

  /* ---------- 品种数据(取自 README 的覆盖品种,数值为模拟) ---------- */
  // 横轴:segs = [起点分钟, 持续分钟] 的连续交易时段,与 ARCHITECTURE 中 MinuteAxis 一致
  const AXES = {
    cn: { n: 240, segs: [[570, 120], [780, 120]], ticks: [[0, '09:30'], [60, '10:30'], [120, '11:30/13:00'], [180, '14:00'], [239, '15:00']], sess: ['09:30 – 11:30', '13:00 – 15:00'] },
    hk: { n: 330, segs: [[570, 150], [780, 180]], ticks: [[0, '09:30'], [75, '11:00'], [150, '12:00/13:00'], [240, '14:30'], [329, '16:00']], sess: ['09:30 – 12:00', '13:00 – 16:00(香港时间)'] },
    us: { n: 390, segs: [[570, 390]], ticks: [[0, '09:30'], [130, '11:40'], [260, '13:50'], [389, '16:00']], sess: ['09:30 – 16:00(交易所当地时间)'] },
    asia: { n: 360, segs: [[540, 360]], ticks: [[0, '09:00'], [120, '11:00'], [240, '13:00'], [359, '15:00']], sess: ['09:00 – 15:00(交易所当地时间)'] },
    gfut: { n: 1380, segs: [[360, 1380]], ticks: [[0, '06:00'], [360, '12:00'], [720, '18:00'], [1080, '00:00'], [1379, '05:00']], sess: ['06:00 – 05:00(次日)'] },
    cnfut: { n: 555, segs: [[1260, 330], [540, 75], [630, 60], [810, 90]], ticks: [[0, '21:00'], [120, '23:00'], [330, '09:00'], [405, '10:30'], [465, '13:30'], [554, '15:00']], sess: ['21:00 – 02:30', '09:00 – 10:15', '10:30 – 11:30', '13:30 – 15:00'] },
  };
  TD.AXES = AXES;
  TD.timeAt = (ax, i) => { let t = i; for (const [s, l] of ax.segs) { if (t < l) { const m = (s + t) % 1440; return String(Math.floor(m / 60)).padStart(2, '0') + ':' + String(m % 60).padStart(2, '0'); } t -= l; } return '--:--'; };

  // [id, 名称, 代码, 市场标签, 类型, 横轴, 昨收/昨结, 涨跌幅%, 小数位, 拼音首字母, 附加]
  const SYM_DEF = [
    ['sh600519', '贵州茅台', '600519', 'SH', 'stock', 'cn', 1286.0, 2.1, 2, 'GZMT', { vol: '5.77万手', amt: '75.38亿', turn: '0.46%', src: '新浪' }],
    ['sh000001', '上证指数', '000001', 'SH', 'cnindex', 'cn', 3767.4, -1.59, 2, 'SZZS', { vol: '3.21亿手', amt: '5382亿', src: '腾讯' }],
    ['sz399001', '深证成指', '399001', 'SZ', 'cnindex', 'cn', 12110.2, -2.43, 2, 'SZCZ', { vol: '4.87亿手', amt: '7106亿', src: '腾讯' }],
    ['sz399006', '创业板指', '399006', 'SZ', 'cnindex', 'cn', 2867.0, -2.92, 2, 'CYBZ', { vol: '1.62亿手', amt: '3128亿', src: '腾讯' }],
    ['sh000300', '沪深300', '000300', 'SH', 'cnindex', 'cn', 4217.9, -1.23, 2, 'HS300', { vol: '1.04亿手', amt: '2896亿', src: '腾讯' }],
    ['sh588170', '科创半导体', '588170', 'SH', 'etf', 'cn', 0.84, -0.24, 3, 'KCBDT', { vol: '82.4万手', amt: '6.9亿', turn: '3.20%', src: '腾讯' }],
    ['fuGC00Y', '纽约金', 'GC00Y', 'COMEX', 'future', 'gfut', 4107.9, 1.69, 1, 'NYJ', { vol: '--', oi: '--', src: '新浪', fill: 0.8, ex: 'COMEX' }],
    ['fuXAU', '伦敦金', 'XAU', 'LME', 'future', 'gfut', 4098.4, 1.52, 1, 'LDJ', { vol: '--', src: '新浪', fill: 0.8, ex: '伦敦' }],
    ['fuSI00Y', '纽约银', 'SI00Y', 'COMEX', 'future', 'gfut', 54.82, 2.31, 3, 'NYY', { vol: '--', src: '新浪', fill: 0.8, ex: 'COMEX' }],
    ['fuXAG', '伦敦银', 'XAG', 'LME', 'future', 'gfut', 54.1, 2.05, 3, 'LDY', { vol: '--', src: '新浪', fill: 0.8, ex: '伦敦' }],
    ['fuAU0', '沪金主连', 'AU0', 'SHFE', 'future', 'cnfut', 962.38, 0.86, 2, 'HJZL', { vol: '31.2万手', oi: '19.6万手', src: '新浪', fill: 1, ex: '上期所' }],
    ['fuAG0', '沪银主连', 'AG0', 'SHFE', 'future', 'cnfut', 12340, 1.21, 0, 'HYZL', { vol: '88.7万手', oi: '61.0万手', src: '新浪', fill: 1, ex: '上期所' }],
    ['tvXAU', '现货黄金', 'XAU/USD', 'TV', 'future', 'gfut', 4101.2, 1.58, 2, 'XHHJ', { vol: 'tick量', src: 'TradingView', fill: 0.8, ex: 'TradingView' }],
    ['gDJIA', '道琼斯', 'DJIA', '美股', 'gindex', 'us', 51621.48, 0.89, 2, 'DQS', { vol: '2.98亿股', src: '新浪', fill: 0.62 }],
    ['gIXIC', '纳斯达克', 'IXIC', '美股', 'gindex', 'us', 24310.5, 1.24, 2, 'NSDK', { vol: '49.7亿股', src: '新浪', fill: 0.62 }],
    ['gSPX', '标普500', 'SPX', '美股', 'gindex', 'us', 7102.3, 0.76, 2, 'BP500', { vol: '27.1亿股', src: '新浪', fill: 0.62 }],
    ['gN225', '日经225', 'N225', '日本', 'gindex', 'asia', 49210.6, -0.58, 2, 'RJ225', { vol: '9.4亿股', src: '新浪' }],
    ['gKS11', '韩国KOSPI', 'KS11', '韩国', 'gindex', 'asia', 4120.5, 0.32, 2, 'KOSPI', { vol: '--', src: '新浪' }],
    ['gKQ11', '韩国KOSDAQ', 'KQ11', '韩国', 'gindex', 'asia', 962.4, -0.41, 2, 'KOSDAQ', { vol: '--', src: '新浪' }],
    ['fuCU0', '沪铜', 'CU0', 'SHFE', 'future', 'cnfut', 98760, 0.62, 0, 'HT', { vol: '24.8万手', oi: '19.1万手', src: '新浪', ex: '上期所' }],
    ['fuLCPT', '伦铜', 'LCPT', 'LME', 'future', 'gfut', 12650, 0.41, 1, 'LT', { vol: '--', src: '新浪', fill: 0.8, ex: 'LME' }],
    ['fuHG00Y', 'COMEX铜', 'HG00Y', 'COMEX', 'future', 'gfut', 5.842, 0.55, 3, 'COMEXT', { vol: '--', src: '新浪', fill: 0.8, ex: 'COMEX' }],
    ['fuJM0', '焦煤', 'JM0', 'DCE', 'future', 'cnfut', 1320.5, -0.88, 1, 'JM', { vol: '112.6万手', oi: '58.2万手', src: '新浪', ex: '大商所' }],
    ['fuJ0', '焦炭', 'J0', 'DCE', 'future', 'cnfut', 1910.0, -0.52, 1, 'JT', { vol: '18.4万手', oi: '4.2万手', src: '新浪', ex: '大商所' }],
    // 以下为旧版(StockMenuBar)自选里有、当前版本补进来的标的
    ['sz000001', '平安银行', '000001', 'SZ', 'stock', 'cn', 11.62, 0.43, 2, 'PAYH', { vol: '98.3万手', amt: '11.4亿', turn: '0.51%', src: '腾讯' }],
    ['sh510300', '沪深300ETF', '510300', 'SH', 'etf', 'cn', 4.452, -1.18, 3, 'HS300ETF', { vol: '312.6万手', amt: '13.9亿', turn: '1.02%', src: '腾讯' }],
    ['sz159915', '创业板ETF', '159915', 'SZ', 'etf', 'cn', 2.331, -2.71, 3, 'CYBETF', { vol: '286.4万手', amt: '6.7亿', turn: '2.30%', src: '腾讯' }],
    ['sh518880', '黄金ETF华安', '518880', 'SH', 'etf', 'cn', 9.108, 1.46, 3, 'HJETFHA', { vol: '74.1万手', amt: '6.8亿', turn: '3.65%', src: '腾讯' }],
    ['sh601168', '西部矿业', '601168', 'SH', 'stock', 'cn', 23.74, 1.92, 2, 'XBKY', { vol: '36.5万手', amt: '8.7亿', turn: '1.53%', src: '腾讯' }],
    ['sh588000', '科创50ETF华夏', '588000', 'SH', 'etf', 'cn', 1.386, -1.52, 3, 'KC50ETFHX', { vol: '402.8万手', amt: '5.6亿', turn: '2.88%', src: '腾讯' }],
    ['sh600584', '长电科技', '600584', 'SH', 'stock', 'cn', 41.86, -0.86, 2, 'CDKJ', { vol: '21.7万手', amt: '9.1亿', turn: '1.21%', src: '腾讯' }],
    ['sz002396', '星网锐捷', '002396', 'SZ', 'stock', 'cn', 52.31, 0.77, 2, 'XWRJ', { vol: '9.8万手', amt: '5.1亿', turn: '1.66%', src: '腾讯' }],
    ['sh516310', '银行ETF易方达', '516310', 'SH', 'etf', 'cn', 1.567, 0.32, 3, 'YHETFYFD', { vol: '58.2万手', amt: '0.9亿', turn: '2.11%', src: '腾讯' }],
    ['sh515220', '煤炭ETF国泰', '515220', 'SH', 'etf', 'cn', 1.894, -0.42, 3, 'MTETFGT', { vol: '63.4万手', amt: '1.2亿', turn: '2.40%', src: '腾讯' }],
    ['sz159949', '创业板50ETF华安', '159949', 'SZ', 'etf', 'cn', 1.352, -2.58, 3, 'CYB50ETFHA', { vol: '91.7万手', amt: '1.2亿', turn: '3.02%', src: '腾讯' }],
    ['sz000823', '超声电子', '000823', 'SZ', 'stock', 'cn', 13.28, 3.05, 2, 'CSDZ', { vol: '24.9万手', amt: '3.3亿', turn: '5.84%', src: '腾讯' }],
    // 以下为"可搜索添加"的目录(默认不在自选里)
    ['sz300750', '宁德时代', '300750', 'SZ', 'stock', 'cn', 268.4, 1.2, 2, 'NDSD', { vol: '18.2万手', amt: '49.3亿', turn: '0.41%', src: '腾讯' }],
    ['sh600036', '招商银行', '600036', 'SH', 'stock', 'cn', 42.15, 0.34, 2, 'ZSYH', { vol: '42.6万手', amt: '18.0亿', turn: '0.17%', src: '腾讯' }],
    ['sz002594', '比亚迪', '002594', 'SZ', 'stock', 'cn', 312.8, -0.72, 2, 'BYD', { vol: '21.4万手', amt: '66.9亿', turn: '0.74%', src: '腾讯' }],
    ['sh601318', '中国平安', '601318', 'SH', 'stock', 'cn', 58.9, 0.51, 2, 'ZGPA', { vol: '38.1万手', amt: '22.4亿', turn: '0.35%', src: '腾讯' }],
    ['sz000858', '五粮液', '000858', 'SZ', 'stock', 'cn', 121.4, 1.05, 2, 'WLY', { vol: '12.9万手', amt: '15.7亿', turn: '0.34%', src: '腾讯' }],
    ['gDAX', '德国DAX30', 'DAX30', '德国', 'gindex', 'asia', 24850.1, 0.28, 2, 'DGDAX30', { vol: '--', src: '新浪' }],
    ['gUKX', '英国富时100', 'UKX', '英国', 'gindex', 'asia', 9120.7, -0.12, 2, 'YGFS100', { vol: '--', src: '新浪' }],
    ['gCAC', '法国CAC40', 'CAC40', '法国', 'gindex', 'asia', 8210.3, 0.09, 2, 'FGCAC40', { vol: '--', src: '新浪' }],
    // 看板用的指数(默认不在自选里;点击看板卡片可查看详情,并可一键加入自选)
    ['sh000688', '科创50', '000688', 'SH', 'cnindex', 'cn', 1387.14, -2.82, 2, 'KC50', { vol: '1.69亿手', amt: '1692亿', src: '腾讯' }],
    ['sh000905', '中证500', '000905', 'SH', 'cnindex', 'cn', 6561.45, -1.14, 2, 'ZZ500', { vol: '1.80亿手', amt: '2236亿', src: '腾讯' }],
    ['sh000852', '中证1000', '000852', 'SH', 'cnindex', 'cn', 6188.10, -0.84, 2, 'ZZ1000', { vol: '2.27亿手', amt: '3024亿', src: '腾讯' }],
    ['sh000016', '上证50', '000016', 'SH', 'cnindex', 'cn', 2822.84, -0.83, 2, 'SZ50', { vol: '5912万手', amt: '1180亿', src: '腾讯' }],
    ['bj899050', '北证50', '899050', 'BJ', 'cnindex', 'cn', 823.76, -1.58, 2, 'BZ50', { vol: '575万手', amt: '176亿', src: '腾讯' }],
    ['hkHSI', '恒生指数', 'HSI', '港股', 'gindex', 'hk', 22424.43, -0.88, 2, 'HSZS', { vol: '2.14亿股', src: '腾讯' }],
    ['hkHSTECH', '恒生科技', 'HSTECH', '港股', 'gindex', 'hk', 3549.10, 0.31, 2, 'HSKJ', { vol: '7395万股', src: '腾讯' }],
    ['gTWII', '台湾加权', 'TWII', '台湾', 'gindex', 'asia', 38880.12, -5.31, 2, 'TWJQ', { vol: '--', src: '新浪' }],
    ['gSTI', '新加坡海峡时报', 'STI', '新加坡', 'gindex', 'asia', 4909.15, -2.69, 2, 'XJPST', { vol: '--', src: '新浪' }],
    ['gSENSEX', '印度孟买SENSEX', 'SENSEX', '印度', 'gindex', 'asia', 83839.77, 0.91, 2, 'YDSENSEX', { vol: '--', src: '新浪' }],
    ['fuCHA50', '富时A50期货', 'CHA50', 'SGX', 'future', 'gfut', 12657.0, 0.41, 1, 'A50', { vol: '--', src: '新浪', fill: 0.9, ex: '新加坡' }],
    ['fuCL00Y', '纽约原油', 'CL00Y', 'NYMEX', 'future', 'gfut', 68.42, -1.1, 2, 'NYYY', { vol: '--', src: '新浪', fill: 0.8, ex: 'NYMEX' }],
  ];
  TD.symbols = {};
  SYM_DEF.forEach((d) => { TD.symbols[d[0]] = { id: d[0], name: d[1], code: d[2], mkt: d[3], kind: d[4], axis: d[5], prev: d[6], pct0: d[7], dec: d[8], py: d[9], ...d[10] }; });
  TD.kindTag = (s) => ({ etf: 'ETF', cnindex: '指数', gindex: '指数', future: '期货' }[s.kind] || '');
  TD.defaultGroups = () => ([
    { id: 'g1', name: '自选A', items: ['sh600519', 'sh000001', 'sz399001', 'sz399006', 'sh000300', 'sh588170', 'sz000001', 'sz300750'] },
    { id: 'g2', name: '贵金属', items: ['fuGC00Y', 'fuXAU', 'fuSI00Y', 'fuXAG', 'fuAU0', 'fuAG0', 'tvXAU'] },
    { id: 'g3', name: '全球指数', items: ['gDJIA', 'gIXIC', 'gSPX', 'gN225', 'gKS11', 'gKQ11'] },
    { id: 'g4', name: '期货', items: ['fuCU0', 'fuLCPT', 'fuHG00Y', 'fuJM0', 'fuJ0', 'gN225'] },
    { id: 'g5', name: '大盘', items: ['sh000001', 'sz399001', 'sz399006', 'sh000300'] },
    { id: 'g6', name: 'ETF', items: ['sh510300', 'sz159915', 'sh518880', 'sh601168', 'sh588000', 'sh600584', 'sz002396', 'sh516310', 'sh588170', 'sh515220', 'sz159949', 'sz000823'] },
  ]);

  /* ---------- 全局状态(持久化到 localStorage,便于反复评审) ---------- */
  const defaults = () => ({
    theme: 'system', redUp: true, stealth: false, live: true, page: 'overview',
    prefs: {
      refresh: 3, label: 'none', trayContent: 'symbol', traySymbol: 'sh000001', trayMetric: 'price_pct', trayArrow: false, trayTint: false,
      pinned: ['sh000001', 'sh600519'], popoverMinimal: false,
      floatingVisible: true, floatingStyle: 'list', floatingSymbols: ['sh000001', 'sz399001', 'sz399006', 'sh000300', 'sh588170'], floatingGroup: null,
      opacity: 85, fade: true, clickThrough: false, autoUpdate: true, launchAtLogin: true,
      catStyle: 'full', catCollapsedStyle: 'rail', catCollapsed: false, catSummary: 'full', smartCats: true,
      alertsOn: true, alertQuietClosed: true, alertSound: true, kInd: 'vol', kAdj: 'qfq', sessionMark: true, calendarAuto: true,
      homeView: 'board', lights: 'compact',
      kAuction: true, tagShow: 2, tagOff: ['trend'], newsAlert: true, newsScope: 'important', newsKeywords: '降息,回购,立案', newsSrcs: ['cls', 'sina', 'ths', 'wscn'], newsQuiet: true, newsRefresh: 30, histAuto: true,
      boardMods: { sentiment: true, aidx: true, flow: true, rank: true, global: true, commodity: true },
      boardAIdx: ['sh000001', 'sz399001', 'sz399006', 'sh000688', 'sh000300', 'sh000905', 'sh000852', 'bj899050'],
      boardGlobal: ['hkHSI', 'hkHSTECH', 'gDJIA', 'gIXIC', 'gSPX', 'gN225', 'gKS11', 'gKQ11', 'gTWII', 'gDAX', 'gUKX', 'gCAC'],
    },
    groups: TD.defaultGroups(),
    sel: 'sh600519', settings: false, filter: '', chartMode: 'minute', viewState: 'normal', addOpen: false, modal: null, menuIdx: 0, popOpen: true,
    pop: { query: '', expanded: null, groupId: 'g1' }, float: { cycle: 0, catOpen: false, open: null }, addGroupId: 'g1', addQuery: '',
    update: { s: 'idle', p: 0 }, backupMsg: null, sceneFloat: true,
    mainLayout: 'tri', histMode: 'ok', histPct: 40, newsTab: 'all', newsSrc: 'all', newsFresh: 0, lhbTab: 'all', limitTab: 'up', lhbSel: 0, view: 'board', boardTab: 'ind', flowTab: 'in', stockTab: 'in', globalTab: 'all', flowRange: 5, setQuery: '', setSec: 'sec-look', boardEdit: false, mainGroup: 'all', sortBy: 'custom', sortOpen: false, votes: {}, styleOpen: false, catMenuOpen: false, recent: [], batch: { text: '', target: 'g1' },
    alerts: [{ id: 'a1', sym: 'sh600519', kind: 'price_ge', value: 1600, repeat: 'once', on: true }, { id: 'a2', sym: 'sh000001', kind: 'pct_le', value: -2, repeat: 'daily', on: true }, { id: 'a3', sym: 'fuAU0', kind: 'price_le', value: 780, repeat: 'once', on: false }],
  });
  const KEY = 'td-proto-v5';
  let saved = {};
  try { saved = JSON.parse(localStorage.getItem(KEY) || '{}'); } catch (e) { /* 忽略 */ }
  TD.state = Object.assign(defaults(), saved.persist || {});
  TD.state.prefs = Object.assign(defaults().prefs, (saved.persist || {}).prefs || {});
  TD.state.view = TD.state.prefs.homeView === 'board' ? 'board' : 'list';
  TD.save = () => {
    const s = TD.state; const persist = { theme: s.theme, redUp: s.redUp, stealth: s.stealth, live: s.live, prefs: s.prefs, groups: s.groups, mainLayout: s.mainLayout, mainGroup: s.mainGroup, sortBy: s.sortBy, votes: s.votes, alerts: s.alerts, recent: s.recent };
    try { localStorage.setItem(KEY, JSON.stringify({ persist })); } catch (e) { /* 忽略 */ }
  };
  TD.reset = () => { try { localStorage.removeItem(KEY); } catch (e) { /* 忽略 */ } location.reload(); };
  const setPath = (o, path, v) => { const ks = path.split('.'); let t = o; ks.slice(0, -1).forEach((k) => (t = t[k])); t[ks[ks.length - 1]] = v; };
  const getPath = (o, path) => path.split('.').reduce((t, k) => (t == null ? t : t[k]), o);
  TD.get = (path) => getPath(TD.state, path);
  // 外观:system 跟随系统(prefers-color-scheme),与原生 Appearance 偏好("" / light / dark)一一对应。
  const mq = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
  TD.resolvedTheme = () => (TD.state.theme === 'system' ? (mq && mq.matches ? 'dark' : 'light') : TD.state.theme);
  if (mq && mq.addEventListener) mq.addEventListener('change', () => { if (TD.state.theme === 'system') { TD.applyBody(); TD.render(); } });
  TD.applyBody = () => {
    const b = document.body, s = TD.state;
    b.dataset.theme = TD.resolvedTheme(); b.dataset.redup = String(s.redUp); b.dataset.stealth = String(s.stealth); b.dataset.lights = s.prefs.lights || 'compact';
    document.documentElement.style.setProperty('--float-opacity', s.prefs.opacity / 100);
  };
  // 设置值:silent 时不触发整页重绘(例如拖动滑块)
  TD.set = (path, v, silent) => {
    const apply = () => {
      setPath(TD.state, path, v); TD.save(); TD.applyBody();
      if (path === 'prefs.refresh' || path === 'live') TD.restartTicker();
      if (!silent) TD.render();
    };
    // 切换外观时整页交叉淡化,避免「一半先变」的闪烁(不支持 View Transition 或要求减弱动态效果时直接切换)。
    const reduce = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (path === 'theme' && document.startViewTransition && !reduce) document.startViewTransition(apply); else apply();
  };
  TD.render = () => TD._render && TD._render();
  const parse = (v) => (v === 'true' ? true : v === 'false' ? false : v === 'null' ? null : v !== '' && !isNaN(v) ? Number(v) : v);
  TD.parse = parse;

  /* ---------- 品牌图形:应用图标 + 菜单栏图标(Go 侧 scripts/genicon 与 internal/app/trayicon.go 使用同一组坐标) ---------- */
  let uid = 0;
  // 应用图标(1024 画布,深靛蓝圆角板 + 白色上行折线 + 红色端点 + 虚线「昨收基线」)。
  TD.logo = (size, o = {}) => {
    const u = 'lg' + (++uid); const shadow = o.shadow !== false;
    return `<svg class="logo-svg" width="${size}" height="${size}" viewBox="0 0 1024 1024" role="img" aria-label="TrendDash 应用图标"><defs>
      <linearGradient id="${u}p" x1="100" y1="100" x2="924" y2="924" gradientUnits="userSpaceOnUse"><stop offset="0" stop-color="#2A3C72"/><stop offset="1" stop-color="#0A1128"/></linearGradient>
      <linearGradient id="${u}s" x1="0" y1="100" x2="0" y2="430" gradientUnits="userSpaceOnUse"><stop offset="0" stop-color="#fff" stop-opacity=".14"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></linearGradient>
      <linearGradient id="${u}l" x1="236" y1="0" x2="772" y2="0" gradientUnits="userSpaceOnUse"><stop offset="0" stop-color="#fff" stop-opacity=".7"/><stop offset="1" stop-color="#fff"/></linearGradient>
      <clipPath id="${u}c"><rect x="100" y="100" width="824" height="824" rx="185"/></clipPath>
      <mask id="${u}m"><rect width="1024" height="1024" fill="#fff"/><circle cx="772" cy="292" r="76" fill="#000"/></mask>
      <filter id="${u}f" x="-20%" y="-20%" width="140%" height="150%"><feDropShadow dx="0" dy="14" stdDeviation="14" flood-color="#000" flood-opacity=".35"/></filter></defs>
      <rect x="100" y="100" width="824" height="824" rx="185" fill="url(#${u}p)" ${shadow ? `filter="url(#${u}f)"` : ''}/>
      <rect x="100" y="100" width="824" height="330" fill="url(#${u}s)" clip-path="url(#${u}c)"/>
      <g stroke="#fff" stroke-opacity=".3" stroke-width="22" stroke-linecap="round"><path d="M273 735H303M361 735H391M449 735H479M537 735H567M625 735H655M713 735H743"/></g>
      <polyline mask="url(#${u}m)" points="236,626 390,486 498,566 646,382 772,292" fill="none" stroke="url(#${u}l)" stroke-width="56" stroke-linecap="round" stroke-linejoin="round"/>
      <circle cx="772" cy="292" r="64" fill="#FF5468"/></svg>`;
  };
  // 菜单栏图标(18pt 网格,模板图标:只用 alpha,颜色由系统/CSS currentColor 决定)。
  TD.glyph = (size, o = {}) => {
    const u = 'gl' + (++uid); const c = o.color || 'currentColor';
    return `<svg class="glyph-svg" width="${size}" height="${size}" viewBox="0 0 18 18" role="img" aria-label="TrendDash 菜单栏图标"><defs><mask id="${u}m"><rect width="18" height="18" fill="#fff"/><circle cx="14.8" cy="4" r="3" fill="#000"/></mask></defs>
      <polyline mask="url(#${u}m)" points="2.6,11.4 6.2,8 8.8,10 12.2,5.8 14.8,4" fill="none" stroke="${c}" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/>
      <circle cx="14.8" cy="4" r="2" fill="${c}"/><path d="M3.2 15H4.4M7 15H8.2M10.8 15H12M14.6 15H15.8" stroke="${c}" stroke-width="1.2" stroke-linecap="round" fill="none"/></svg>`;
  };

  /* ---------- 自选操作 ---------- */
  TD.allItems = () => TD.state.groups.flatMap((g) => g.items);
  TD.groupOf = (id) => TD.state.groups.find((g) => g.items.includes(id));
  TD.removeItem = (id) => { TD.state.groups.forEach((g) => (g.items = g.items.filter((x) => x !== id))); const p = TD.state.prefs; p.pinned = p.pinned.filter((x) => x !== id); if (!p.pinned.includes(p.traySymbol)) p.traySymbol = p.pinned[0] || ''; p.floatingSymbols = p.floatingSymbols.filter((x) => x !== id); if (TD.state.sel === id) TD.state.sel = TD.allItems()[0] || null; TD.save(); };
  TD.match = (kw, s) => { kw = kw.trim().toLowerCase(); if (!kw) return true; return s.name.toLowerCase().includes(kw) || s.code.toLowerCase().includes(kw) || s.py.toLowerCase().includes(kw); };
  TD.MAX_PIN = 5;
  // 固定 = 加入菜单栏标的列表(轮播池);「指定标的」模式下新固定的那一只立即成为显示对象;
  // 指定值必须在列表里,取消固定后回落到第一只。
  TD.togglePin = (id) => {
    const p = TD.state.prefs;
    if (p.pinned.includes(id)) p.pinned = p.pinned.filter((x) => x !== id);
    else { p.pinned.push(id); while (p.pinned.length > TD.MAX_PIN) p.pinned.shift(); if (p.trayContent === 'symbol') p.traySymbol = id; }
    if (!p.pinned.includes(p.traySymbol)) p.traySymbol = p.pinned[0] || '';
    TD.save();
  };
  TD.toggleFloat = (id) => { const p = TD.state.prefs; if (p.floatingSymbols.includes(id)) p.floatingSymbols = p.floatingSymbols.filter((x) => x !== id); else p.floatingSymbols.push(id); TD.save(); };
  // 悬浮窗实际展示的标的:分类 null=默认(手动勾选,否则跟随分组);'all'=全部;其余=分组 id
  TD.floatSymbols = () => {
    const p = TD.state.prefs; let ids;
    if (p.floatingGroup === 'all') ids = TD.allItems();
    else if (p.floatingGroup) ids = (TD.state.groups.find((g) => g.id === p.floatingGroup) || { items: [] }).items;
    else ids = p.floatingSymbols.length ? p.floatingSymbols : (TD.state.groups[0] ? TD.state.groups[0].items.slice(0, 6) : []);
    return [...new Set(ids)].slice(0, 8);
  };

  /* ---------- 模拟行情:分时序列 / K 线 / 实时跳动 ---------- */
  TD.q = {}; const seriesCache = {}; const klCache = {};
  function genSeries(sym) {
    const ax = AXES[sym.axis]; const r = rng(hash(sym.id)); const n = ax.n; const filled = Math.max(30, Math.round(n * (sym.fill || 1)));
    const price = sym.prev * (1 + sym.pct0 / 100); const open = sym.prev * (1 + (r() - 0.45) * 0.008); const amp = sym.prev * (sym.kind === 'future' ? 0.0022 : 0.003);
    // 布朗桥:起点 open,终点 price,中间随机波动
    let w = 0; const walk = [0]; for (let i = 1; i < filled; i++) { w += (r() - 0.5) * 2.1 - w * 0.03; walk.push(w); }
    const end = walk[filled - 1]; const pts = []; const vol = []; const avg = [];
    let sum = 0;
    for (let i = 0; i < filled; i++) {
      const t = i / (filled - 1); const bridge = walk[i] - end * t; const p = open + (price - open) * (1 - Math.pow(1 - t, 1.6)) + bridge * amp * 0.55;
      pts.push(i === filled - 1 ? price : p); sum += pts[i]; avg.push(sum / (i + 1));
      const base = (i < 6 ? 6 : i > filled - 8 ? 3.2 : 1) * (0.4 + r());
      vol.push(base * 100);
    }
    return { n, filled, pts, avg, vol, ax, open: pts[0], high: Math.max(...pts), low: Math.min(...pts), price };
  }
  TD.series = (id) => seriesCache[id] || (seriesCache[id] = genSeries(TD.symbols[id]));
  Object.keys(TD.symbols).forEach((id) => {
    const s = TD.symbols[id]; const se = TD.series(id);
    TD.q[id] = { price: se.price, prev: s.prev, open: se.open, high: se.high, low: se.low, last: se.price, flash: 0 };
  });
  TD.trend = (v) => (v > 1e-9 ? 'up' : v < -1e-9 ? 'down' : 'flat');
  TD.fmt = {
    price: (v, d) => Number(v).toFixed(d),
    chg: (v, d) => (v >= 0 ? '+' : '') + Number(v).toFixed(d),
    pct: (v) => (v >= 0 ? '+' : '') + Number(v).toFixed(2) + '%',
    clock: (d = new Date()) => d.toTimeString().slice(0, 8),
  };
  TD.val = (id, k) => {
    const s = TD.symbols[id], q = TD.q[id], d = s.dec;
    switch (k) {
      case 'price': return TD.fmt.price(q.price, d);
      case 'chg': return TD.fmt.chg(q.price - q.prev, d);
      case 'pct': return TD.fmt.pct((q.price / q.prev - 1) * 100);
      case 'open': return TD.fmt.price(q.open, d);
      case 'high': return TD.fmt.price(q.high, d);
      case 'low': return TD.fmt.price(q.low, d);
      case 'prev': return TD.fmt.price(q.prev, d);
      case 'amp': return (((q.high - q.low) / q.prev) * 100).toFixed(2) + '%';
      default: return '';
    }
  };
  TD.cls = (id, k) => {
    const q = TD.q[id];
    if (k === 'high' || k === 'low' || k === 'open') return TD.trend(q[k] - q.prev);
    return TD.trend(q.price - q.prev);
  };
  // 渲染一个会跟随行情更新的文本节点
  TD.qtext = (id, k, extra = '') => `<span class="num ${TD.cls(id, k)} ${extra}" data-q="${k}:${id}">${TD.val(id, k)}</span>`;
  TD.paintQuotes = () => {
    TD.$$('[data-q]').forEach((el) => {
      const [k, id] = el.dataset.q.split(':'); if (!TD.q[id]) return;
      const t = TD.val(id, k); const c = TD.cls(id, k);
      if (el.textContent !== t) {
        el.textContent = t;
        const row = el.closest('.srow, .prow, .frow, .sum, .big-wrap') || el;
        if (k === 'price' && !TD.state.stealth) { const f = TD.q[id].flash > 0 ? 'flash-up' : 'flash-down'; row.classList.remove('flash-up', 'flash-down'); void row.offsetWidth; row.classList.add(f); }
      }
      el.classList.remove('up', 'down', 'flat'); el.classList.add(c);
      if (el.classList.contains('badge-chg')) { el.classList.remove('up', 'down', 'flat'); el.classList.add(c); }
    });
    TD.$$('[data-clock]').forEach((el) => (el.textContent = TD.fmt.clock()));
  };
  let ticker = null;
  TD.tick = () => {
    Object.keys(TD.q).forEach((id) => {
      const q = TD.q[id]; const s = TD.symbols[id]; const step = (Math.random() - 0.5) * 0.0011 * q.prev;
      const np = Math.max(q.prev * 0.5, q.price + step); q.flash = np - q.price; q.price = np; q.high = Math.max(q.high, np); q.low = Math.min(q.low, np);
      void s;
    });
    TD.provTick(); TD.paintQuotes(); TD.paintProviders();
  };
  TD.restartTicker = () => { clearInterval(ticker); if (TD.state.live) ticker = setInterval(TD.tick, TD.state.prefs.refresh * 1000); };

  /* ---------- K 线(日 / 周 / 月)模拟 ---------- */
  // 模拟「本地已合并好的完整历史」:日 K 约 21 年、周 K 约 21 年、月 K 约 21 年;分钟 K 受数据源限制只有近 600 根
  const HIST_N = { day: 5200, week: 1100, month: 252 };
  TD.kline = (id, period) => {
    const key = id + period; if (klCache[key]) return klCache[key];
    const s = TD.symbols[id]; const r = rng(hash(key)); const isMin = /^m\d/.test(period); const N = isMin ? 600 : HIST_N[period];
    const vol0 = { day: 0.012, week: 0.028, month: 0.06, m5: 0.0025, m15: 0.0042, m30: 0.006, m60: 0.0085 }[period];
    const end = new Date(2026, 11, 11); const dates = [];
    if (isMin) { // 分钟 K:A 股 9:30–11:30、13:00–15:00,按周期倒推
      const step = Number(period.slice(1)); const slots = []; for (let m = 9 * 60 + 30 + step; m <= 11 * 60 + 30; m += step) slots.push(m); for (let m = 13 * 60 + step; m <= 15 * 60; m += step) slots.push(m);
      const day = new Date(end); const out = [];
      while (out.length < N) { if (day.getDay() !== 0 && day.getDay() !== 6) { for (let k = slots.length - 1; k >= 0; k--) { const t = new Date(day); t.setHours(Math.floor(slots[k] / 60), slots[k] % 60, 0, 0); out.push(t); } } day.setDate(day.getDate() - 1); }
      out.length = N; out.reverse(); out.forEach((t) => dates.push(t));
    } else { const d = new Date(end); for (let i = 0; i < N; i++) { dates.push(new Date(d)); if (period === 'day') { do { d.setDate(d.getDate() - 1); } while (d.getDay() === 0 || d.getDay() === 6); } else if (period === 'week') d.setDate(d.getDate() - 7); else d.setMonth(d.getMonth() - 1); } dates.reverse(); }
    // 长期走势:从较低的起点按几何漂移走向最新价,再叠加随机波动(翻到最早的数据也是连续的)
    const bars = []; const p0 = isMin ? s.prev * (1 - 0.04 + r() * 0.02) : s.prev * (0.18 + r() * 0.25); let p = p0; const mu = isMin ? 0 : Math.log(s.prev / p0) / N; const mean = isMin ? (s.prev - p0) / N : 0;
    for (let i = 0; i < N; i++) {
      const o = p; const c = isMin ? o * (1 + (r() - 0.5) * vol0 * 2) + mean + (s.prev - o) * 0.02 : o * Math.exp(mu + (r() - 0.5) * vol0 * 2); const hi = Math.max(o, c) * (1 + r() * vol0 * 0.5); const lo = Math.min(o, c) * (1 - r() * vol0 * 0.5);
      bars.push({ o, h: hi, l: lo, c, v: (0.5 + r()) * 100 * (1 + Math.abs(c - o) / o * 40) * (isMin ? 1 : 1 + i / N), t: dates[i] }); p = c;
    }
    // 日/周/月:用「布朗桥」修正整条走势,使倒数第二根收盘恰好等于昨收,避免末根出现突兀的跳空长阳
    if (!isMin && N > 2) { const k = Math.log(s.prev / bars[N - 2].c); for (let i = 0; i < N - 1; i++) { const f = Math.exp(k * (i + 1) / (N - 1)); const b = bars[i]; b.o *= f; b.h *= f; b.l *= f; b.c *= f; } const lb = bars[N - 1]; lb.o = s.prev; lb.h = s.prev * (1 + vol0 * 0.4); lb.l = s.prev * (1 - vol0 * 0.4); }
    // 末根收于最新价,保证与实时行情一致
    bars[N - 1].c = TD.q[id].price; bars[N - 1].h = Math.max(bars[N - 1].h, bars[N - 1].c); bars[N - 1].l = Math.min(bars[N - 1].l, bars[N - 1].c);
    const ma = (k) => { const out = []; let sum = 0; bars.forEach((b, i) => { sum += b.c; if (i >= k) sum -= bars[i - k].c; out.push(i < k - 1 ? null : sum / k); }); return out; };
    return (klCache[key] = { bars, ma5: ma(5), ma10: ma(10), ma20: ma(20), isMin });
  };

  /* ---------- 迷你走势线 ---------- */
  TD.spark = (id, o = {}) => {
    const se = TD.series(id), q = TD.q[id]; const w = o.w || 38, h = o.h || 16, fill = o.fill, lw = o.lw || 1;
    const stepN = Math.max(1, Math.floor(se.pts.length / 60)); const pts = se.pts.filter((_, i) => i % stepN === 0 || i === se.pts.length - 1);
    const lo = Math.min(...pts, q.prev), hi = Math.max(...pts, q.prev), rg = hi - lo || 1;
    // 横向按完整交易日铺满:未走完的品种右侧留白
    const span = se.filled / se.n;
    const xy = pts.map((p, i) => [(i / (pts.length - 1)) * 100 * span, 36 - ((p - lo) / rg) * 34 - 1]);
    const d = xy.map((p, i) => (i ? 'L' : 'M') + p[0].toFixed(1) + ',' + p[1].toFixed(1)).join('');
    const cls = TD.cls(id, 'price'); const col = cls === 'flat' ? 'var(--t2)' : `var(--${cls})`;
    const by = 36 - ((q.prev - lo) / rg) * 34 - 1;
    return `<svg viewBox="0 0 100 36" preserveAspectRatio="none" style="width:${w}${typeof w === 'number' ? 'px' : ''};height:${h}px;display:block;overflow:visible">` +
      (o.base ? `<line x1="0" x2="100" y1="${by}" y2="${by}" stroke="var(--t3)" stroke-dasharray="2 2" stroke-width="1" vector-effect="non-scaling-stroke"/>` : '') +
      (fill ? `<path d="${d}L${xy[xy.length - 1][0]},36L0,36Z" fill="${col}" opacity=".13"/>` : '') +
      `<path d="${d}" fill="none" stroke="${col}" stroke-width="${lw}" vector-effect="non-scaling-stroke" stroke-linejoin="round"/></svg>`;
  };

  /* ---------- 数据源路由模拟(熔断 / 对冲 / 健康评分) ---------- */
  TD.prov = [
    { id: 'tencent', name: '腾讯', lat: 86, ok: 0.998, n: 1284, fail: false, br: 'closed', cons: 0, err: '', at: 0 },
    { id: 'sina', name: '新浪', lat: 112, ok: 0.991, n: 1190, fail: false, br: 'closed', cons: 0, err: '', at: 0 },
    { id: 'yahoo', name: '雅虎财经', lat: 305, ok: 0.972, n: 402, fail: false, br: 'closed', cons: 0, err: '', at: 0, only: '仅日韩 K 线兜底' },
    { id: 'tv', name: 'TradingView', lat: 188, ok: 0.995, n: 233, fail: false, br: 'closed', cons: 0, err: '', at: 0, only: '现货黄金 · 外盘 K 线' },
  ];
  TD.provTick = () => {
    const now = Date.now();
    TD.prov.forEach((p) => {
      p.n += 2 + Math.floor(Math.random() * 4);
      if (p.br === 'open' && now - p.at > 30000) p.br = 'half';
      if (p.fail) { p.cons++; p.ok = Math.max(0.2, p.ok - 0.05); p.err = '请求超时(1.2s)'; p.lat = Math.min(1200, p.lat + 120); if (p.cons >= 3 && p.br !== 'open') { p.br = 'open'; p.at = now; } }
      else { if (p.br === 'half') { p.br = 'closed'; } p.cons = 0; p.ok = Math.min(0.999, p.ok + 0.012); p.lat = Math.max(60, p.lat + (Math.random() - 0.5) * 14); }
    });
  };
  // 路由:能力过滤 → 排除熔断 → 按 latency×(1+5×failureRate) 升序
  TD.activeSrc = () => { const c = TD.prov.filter((p) => p.br !== 'open' && !p.only).sort((a, b) => a.lat * (1 + 5 * (1 - a.ok)) - b.lat * (1 + 5 * (1 - b.ok))); return c[0] ? c[0].name : '无可用源'; };
  TD.provHtml = () => TD.prov.map((p) => {
    const col = p.br === 'open' ? 'bad' : p.ok < 0.8 ? 'warn' : 'ok'; const cur = TD.activeSrc() === p.name;
    return `<div class="prov"><div class="a"><span class="dot ${col}"></span><b>${p.name}</b>${cur ? '<span class="pill">当前</span>' : ''}${p.br === 'open' ? '<span class="pill red">熔断中 30s</span>' : p.br === 'half' ? '<span class="pill">半开探测</span>' : ''}${p.only ? `<span class="faint" style="font-size:11px">${p.only}</span>` : ''}
      <button class="btn sm plain" data-act="toggleFail" data-arg="${p.id}" style="margin-left:6px">${p.fail ? '恢复' : '模拟故障'}</button></div>
      <div class="b">延迟 ${Math.round(p.lat)} ms · 成功率 ${Math.round(p.ok * 100)}% · 请求 ${p.n} 次</div>${p.fail && p.err ? `<div class="e">最近错误:${p.err}</div>` : ''}</div>`;
  }).join('');
  TD.paintProviders = () => TD.$$('[data-prov-list]').forEach((el) => (el.innerHTML = TD.provHtml()));
  TD.actions.toggleFail = (el) => { const p = TD.prov.find((x) => x.id === el.dataset.arg); p.fail = !p.fail; if (!p.fail) { p.cons = 0; p.br = 'closed'; } TD.toast(p.fail ? `已让「${p.name}」持续失败,观察熔断与自动切换` : `「${p.name}」已恢复`); TD.paintProviders(); };

  /* ---------- 右键菜单 / Toast ---------- */
  TD.menuHtml = (items) => items.map((it) => {
    if (it.sep) return '<div class="sep"></div>';
    const act = it.act ? ` data-act="${it.act}" data-arg="${it.arg ?? ''}"${it.k ? ` data-k="${it.k}" data-v="${it.v}"` : ''}` : '';
    const sub = it.sub ? `<div class="ctx">${TD.menuHtml(it.sub)}</div>` : '';
    return `<div class="it${it.danger ? ' danger' : ''}${it.off ? ' off' : ''}${it.sub ? ' sub' : ''}"${act}>${it.ck ? `<span class="ck">✓</span>` : ''}${it.t}${it.sc ? `<span class="sc">${it.sc}</span>` : ''}${it.sub ? '<span class="sc">▸</span>' : ''}${sub}</div>`;
  }).join('');
  TD.closeMenu = () => TD.$$('.ctx.float-menu').forEach((m) => m.remove());
  TD.openMenu = (x, y, items) => {
    TD.closeMenu(); const m = document.createElement('div'); m.className = 'ctx float-menu'; m.innerHTML = TD.menuHtml(items); document.body.appendChild(m);
    const w = m.offsetWidth, h = m.offsetHeight; m.style.left = Math.min(x, innerWidth - w - 8) + 'px'; m.style.top = Math.min(y, innerHeight - h - 8) + 'px';
  };
  let toastTimer;
  TD.toast = (msg) => { TD.$$('.toast').forEach((t) => t.remove()); const t = document.createElement('div'); t.className = 'toast'; t.textContent = msg; document.body.appendChild(t); clearTimeout(toastTimer); toastTimer = setTimeout(() => t.remove(), 2600); };

  /* ---------- 动作分发(data-act)与绑定(data-bind) ---------- */
  document.addEventListener('click', (e) => {
    const inMenu = e.target.closest('.float-menu');
    const el = e.target.closest('[data-act]');
    if (el && !el.closest('.it.off')) { const fn = TD.actions[el.dataset.act]; if (fn) fn(el, e); }
    if (inMenu || !e.target.closest('.sub')) { if (!e.target.closest('.it.sub')) TD.closeMenu(); }
  });
  // 双击:执行元素上的 data-dact(悬浮窗行双击 → 打开主窗口并定位到该标的)
  document.addEventListener('dblclick', (e) => {
    const el = e.target.closest('[data-dact]'); if (!el) return; const fn = TD.actions[el.dataset.dact]; if (fn) fn(el, e);
  });
  document.addEventListener('contextmenu', (e) => {
    const el = e.target.closest('[data-ctx]'); if (!el) return; e.preventDefault();
    const [type, arg] = el.dataset.ctx.split(':'); const fn = TD.ctxMenus[type]; if (fn) TD.openMenu(e.clientX, e.clientY, fn(arg));
  });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') { TD.closeMenu(); if (TD.state.modal || TD.state.addOpen) { TD.state.modal = null; TD.state.addOpen = false; TD.render(); } } });
  document.addEventListener('input', (e) => {
    const el = e.target; const key = el.dataset && el.dataset.bind; if (!key) return;
    const v = el.type === 'range' ? Number(el.value) : el.value; TD.set(key, v, !!el.dataset.live);
    if (el.dataset.live) TD.$$(`[data-val="${key}"]`).forEach((o) => (o.textContent = v + (el.dataset.unit || '')));
  });
  TD.actions.set = (el) => TD.set(el.dataset.k, parse(el.dataset.v));
  TD.actions.toggle = (el) => TD.set(el.dataset.k, !TD.get(el.dataset.k));
  TD.actions.toast = (el) => TD.toast(el.dataset.arg);
  TD.actions.noop = () => {};
  TD.actions.closeModal = () => { TD.state.modal = null; TD.state.addOpen = false; TD.render(); };
})();
