/* ==========================================================
   pages_news.js — 本轮新增(设计稿):
   · 指标提示窗(悬停名称 → 作用 + 怎么参考)
   · 个股技术标签(由日 K 指标判定,列表 / 详情均可见,可按 #标签 过滤)
   · 集合竞价面板(结果 + 近 5 日对比;图表区段可开关)
   · 快讯(财联社等电报,带系统提醒)、龙虎榜
   · 设置分区:历史数据 / 快讯 / 技术标签
   · 待确认页:⑧ K 线与历史 ⑨ 快讯与龙虎榜 ⑩ 分类栏与按钮
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon; const ST = () => TD.state; const SY = (id) => TD.symbols[id]; const P = () => TD.state.prefs; const A = TD.actions;
  const G = '待确认'; const sec = TD.sec;
  const mdc = (v) => (typeof v === 'string' ? v.replace(/`([^`]+)`/g, '<code class="k">$1</code>') : v);
  const tbl = (h, rows, ...r) => TD.tbl(h, rows.map((row) => row.map(mdc)), ...r);
  const tag = (t, c) => `<span class="tag ${c || ''}">${t}</span>`;
  const hashOf = (s) => { let h = 7; for (const c of String(s)) h = (h * 31 + c.charCodeAt(0)) >>> 0; return h; };
  const cls = (v) => (v > 0 ? 'up' : v < 0 ? 'down' : 'flat');
  const pct = (v) => (v >= 0 ? '+' : '') + v.toFixed(2) + '%';
  const idByName = (n) => Object.keys(TD.symbols).find((i) => SY(i).name === n);

  /* ======================================================
     一、指标提示窗
     ====================================================== */
  const H = (t, what, how, warn) => ({ t, what, how, warn });
  TD.HINTS = {
    '换手率': H('换手率', '一段时间内成交的股数 ÷ 流通股数,衡量股票「换手」有多活跃。', ['< 1%:冷清;1%–5%:正常;5%–10%:活跃;> 10%:非常活跃(常见于题材炒作)。', '放量上涨 + 高换手,常见于主力进场;高位高换手要警惕出货。'], '大盘股换手天然低,小盘股天然高,要和自己的历史比,别跨股票比。'),
    '量比': H('量比', '当前每分钟平均成交量 ÷ 过去 5 日同一时刻的每分钟均量,反映「今天比平时放量还是缩量」。', ['> 1:比平时活跃;> 2:明显放量;> 5:异常放量,要看原因。', '< 0.8 为缩量,多空都不积极。'], '开盘前几分钟样本少,量比容易失真;建议 10:00 之后再看。'),
    '市盈率(动)': H('市盈率(动)', '股价 ÷ 按当前季度业绩折算全年的每股收益,通俗说是「按现在的赚钱速度多少年回本」。', ['同行业内比较才有意义:越低越便宜,但也可能代表增长差。', '亏损公司没有市盈率(显示 --)。'], '周期股在盈利高点时市盈率最低,反而可能是顶部;只能做参考。'),
    '市净率': H('市净率', '股价 ÷ 每股净资产,看股价是净资产的几倍。', ['银行、保险、钢铁等重资产行业常用;< 1 称为「破净」。', '轻资产、高成长公司的市净率天然偏高。'], '净资产会受会计口径影响,不要单独使用。'),
    '总市值': H('总市值', '股价 × 总股本,公司全部股份按当前价格的价值。', ['大致分级:> 1000 亿为大盘;100–1000 亿为中盘;< 100 亿为小盘。'], '总市值包含限售股,真正能交易的部分看「流通市值」。'),
    '流通市值': H('流通市值', '股价 × 流通股本,市场上实际可以交易的那部分价值。', ['流通市值越小,同样的资金越容易拉动股价,波动也越大。'], '限售股解禁后流通市值会突然变大,价格容易承压。'),
    '涨停价': H('涨停价', '今天允许的最高成交价 = 昨收 × (1 + 涨跌幅限制),四舍五入到分。', ['主板 / 中小板 10%,创业板 / 科创板 20%,ST 为 5%;北交所 30%。', '价格触及涨停价后只能挂在买一,看买一量与封单变化判断强弱。'], '新股上市前 5 个交易日无涨跌幅限制。'),
    '跌停价': H('跌停价', '今天允许的最低成交价 = 昨收 × (1 − 涨跌幅限制)。', ['离跌停越近,抛压越重;跌停价上的卖单量越大,说明越难卖出。'], '不同板块限制不同,与涨停价同理。'),
    '折溢价率': H('折溢价率', 'ETF 的二级市场价格相对于基金净值(IOPV)高出或低出的百分比。', ['溢价 > 0.5% 时追高要谨慎,可能买贵了;折价较大时存在套利力量,往往会收敛。', '跨境 ETF、商品 ETF 的溢价波动更大。'], '净值是估算值,盘中会有延迟。'),
    '振幅': H('振幅', '(最高价 − 最低价) ÷ 昨收价,反映当天价格摆动的幅度。', ['振幅大 + 成交放大 = 多空分歧剧烈;振幅小 + 成交萎缩 = 变盘前的蓄势。'], '一字涨停的股票振幅为 0,不代表不活跃。'),
    '今开': H('今开', '今天集合竞价结束后的第一笔成交价,即开盘价。', ['和昨收比较得到「高开 / 低开」幅度,代表隔夜消息和资金情绪。'], '开盘价只代表 09:25 的竞价结果,不等于全天走势。'),
    '昨收': H('昨收', '上一个交易日的收盘价,涨跌幅、涨跌停都以它为基准。', ['除权除息日,昨收会按分红送股调整为「除权参考价」。'], ''),
    '昨结': H('昨结', '期货上一个交易日的结算价(而不是收盘价),期货涨跌幅以它为基准。', ['结算价是当日成交量加权平均价,比收盘价更稳定。'], ''),
    '成交额': H('成交额', '当天已成交的金额,单位通常是亿元。', ['比成交量更适合跨股票比较;全市场成交额衡量市场的整体热度。'], ''),
    '委比': H('委比', '(买盘委托总量 − 卖盘委托总量) ÷ (买盘 + 卖盘),范围 −100% 到 +100%。', ['接近 +100%:买盘厚;接近 −100%:卖盘厚。'], '委托可以随时撤单,庄家也会挂「假单」,只能作为短线情绪参考。'),
    'MA': H('MA 均线', '最近 N 根 K 线收盘价的平均值。图上 MA5 / MA10 / MA20 分别是 5 / 10 / 20 根周期的均线。', ['价格站上均线、均线向上,偏强;跌破均线、均线向下,偏弱。', 'MA5 > MA10 > MA20 叫「多头排列」,反之叫「空头排列」。', '短期均线上穿长期均线为「金叉」,下穿为「死叉」。'], '均线滞后,横盘时来回穿越会产生很多假信号。'),
    '成交量': H('成交量', '当天(或每根 K 线)已成交的数量,A 股单位是「手」(1 手 = 100 股);副图以柱子显示,红(涨色)表示收涨,绿(跌色)表示收跌,红(涨色)表示收涨,绿(跌色)表示收跌。', ['价涨量增、价跌量缩是比较健康的走势。', '低位突然放大量(地量后放量)常是转折信号。'], '指数、外盘品种没有统一口径的成交量,可能不显示。'),
    'MACD': H('MACD(12,26,9)', '由 DIF(快线 = EMA12 − EMA26)、DEA(慢线 = DIF 的 9 日 EMA)和柱状图(= 2×(DIF − DEA))组成,衡量趋势的强弱与转折。', ['DIF 上穿 DEA(金叉)且在零轴上方:偏多;下穿(死叉)且在零轴下方:偏空。', '柱子由绿(负)转红(正)并放大,说明上涨动能增强;顶 / 底背离(价格新高而 MACD 不创新高)是转折预警。'], '震荡行情里 MACD 会反复金叉死叉,需要结合均线和成交量过滤。'),
    'KDJ': H('KDJ(9,3,3)', '随机指标:K、D 反映价格在最近 9 根 K 线高低区间内的位置,J = 3K − 2D 更灵敏。', ['K、D > 80 为超买区(容易回落),< 20 为超卖区(容易反弹)。', 'K 上穿 D 为金叉,下穿为死叉;J > 100 / J < 0 属于极端值。'], '强势股会长期停留在超买区(钝化),不能看到超买就卖。'),
    'RSI': H('RSI(14)', '相对强弱指标:最近 14 根 K 线里,上涨幅度占总波动的比例,范围 0–100。', ['> 70 超买,< 30 超卖;50 上方偏强,下方偏弱。', '价格创新高而 RSI 没有,是顶背离,提示上涨乏力。'], '趋势特别强时 RSI 会长时间在 70 以上,同样会钝化。'),
    'BOLL': H('BOLL(20,2)', '布林带:中轨 = 20 周期均线,上下轨 = 中轨 ± 2 倍标准差,约 95% 的价格落在带内。', ['价格触及上轨偏强但也容易回落,触及下轨偏弱但可能反弹。', '带口收窄(波动变小)后常出现方向选择;带口张开说明趋势在加速。'], '单边行情中价格会沿着上轨或下轨运行,不是见到轨道就反转。'),
    '竞价': H('集合竞价', '09:15–09:25 的开盘集合竞价,在 09:25 撮合出开盘价和竞价成交量。图中左侧灰色区段是竞价过程。', ['开盘价相对昨收的幅度叫「高开 / 低开」,竞价成交额占昨日成交的比例叫「竞价量比」,高开 + 竞价放量常表示资金抢筹。', '09:20 之后的委托不能撤单,所以 09:20–09:25 的匹配价更接近真实意图。'], '竞价过程曲线需要你在盘前打开 TrendDash 才能记录;历史日只保留竞价结果。'),
  };
  // 个股标签的说明在生成标签时附带(见 tagsOf)
  const hintHtml = (key) => {
    let h;
    if (key.startsWith('tag:')) { const [, id, tk] = key.split(':'); const t = (TD.tagsOf(id) || []).find((x) => x.k === tk); if (!t) return ''; h = { t: t.label, what: t.why, how: [t.how], warn: '标签由本机根据日 K 数据计算,仅做定位用途,不构成投资建议。' }; }
    else h = TD.HINTS[key]; if (!h) return '';
    return `<div class="hp-t">${h.t}</div><div class="hp-w">${h.what}</div><div class="hp-h"><b>怎么参考</b><ul>${h.how.map((x) => `<li>${x}</li>`).join('')}</ul></div>${h.warn ? `<div class="hp-n">⚠ ${h.warn}</div>` : ''}`;
  };
  let hintEl = null, hintCur = null, hintTimer = null;
  const hideHint = () => { clearTimeout(hintTimer); hintCur = null; if (hintEl) hintEl.style.display = 'none'; };
  const showHint = (el) => {
    const html = hintHtml(el.dataset.hint); if (!html) return; if (!hintEl) { hintEl = document.createElement('div'); hintEl.className = 'hintpop'; document.body.appendChild(hintEl); }
    hintEl.innerHTML = html; hintEl.style.display = 'block'; const r = el.getBoundingClientRect(); const w = hintEl.offsetWidth, h = hintEl.offsetHeight;
    let x = Math.min(window.innerWidth - w - 10, Math.max(10, r.left + r.width / 2 - w / 2)); let y = r.bottom + 8; if (y + h > window.innerHeight - 8) y = Math.max(8, r.top - h - 8);
    hintEl.style.left = x + 'px'; hintEl.style.top = y + 'px';
  };
  document.addEventListener('mouseover', (e) => {
    const el = e.target.closest ? e.target.closest('[data-hint]') : null; if (!el) { if (hintCur) hideHint(); return; }
    if (el === hintCur) return; hideHint(); hintCur = el; hintTimer = setTimeout(() => showHint(el), 260);
  });
  document.addEventListener('mouseout', (e) => { const el = e.target.closest ? e.target.closest('[data-hint]') : null; if (el && !el.contains(e.relatedTarget)) hideHint(); });
  document.addEventListener('click', hideHint, true); document.addEventListener('scroll', hideHint, true);

  /* ======================================================
     二、详情页补充指标(量比 / 估值 / 市值 / 涨跌停价)
     ====================================================== */
  TD.fundCells = (id) => {
    const s = SY(id); const q = TD.q[id]; const h = hashOf(id); const limit = /^(sz300|sz301|sh688)/.test(id) ? 0.2 : s.kind === 'etf' ? 0.1 : 0.1; const zt = (q.prev * (1 + limit)).toFixed(s.dec), dt = (q.prev * (1 - limit)).toFixed(s.dec);
    if (s.kind === 'etf') return [['折溢价率', pct(((h % 40) - 18) / 100), ''], ['涨停价', zt, 'up'], ['跌停价', dt, 'down']];
    const mcap = 300 + (h % 9000); const fm = mcap * (0.55 + (h % 40) / 100);
    return [['量比', (0.6 + (h % 230) / 100).toFixed(2), ''], ['市盈率(动)', (8 + (h % 520) / 10).toFixed(2), ''], ['市净率', (0.8 + (h % 90) / 10).toFixed(2), ''], ['总市值', (mcap > 1e4 ? (mcap / 1e4).toFixed(2) + '万亿' : mcap.toFixed(0) + '亿'), ''], ['流通市值', fm.toFixed(0) + '亿', ''], ['涨停价', zt, 'up'], ['跌停价', dt, 'down']];
  };

  /* ======================================================
     三、个股技术标签:全部由本机日 K 计算
     ====================================================== */
  const RULES = [
    ['vol', '放量 / 缩量', '成交量 ÷ 前 5 日均量 > 1.8 为放量、< 0.6 为缩量;颜色按当日涨跌'], ['macd', 'MACD 金叉 / 死叉', '最近 3 根内 DIF 上穿 / 下穿 DEA'],
    ['kdj', 'KDJ 金叉 / 死叉 / 超买 / 超卖', '最近 3 根内 K 上穿 / 下穿 D;K > 80 且 J > 100 超买,K < 20 超卖'], ['macross', '均线金叉 / 死叉', '最近 3 根内 MA5 上穿 / 下穿 MA10'],
    ['ma', '均线多头 / 空头排列', 'MA5 > MA10 > MA20 且收盘价 > MA20(空头相反)'], ['ma20', '站上 / 跌破 20 日线', '最近 3 根内收盘价上穿 / 下穿 MA20'],
    ['high', '创新高 / 新低(60 日 / 250 日)', '收盘价创 60 日或 250 日新高 / 新低'], ['boll', '触及布林上轨 / 下轨', '收盘价突破 BOLL(20,2) 上轨 / 跌破下轨'], ['rsi', 'RSI 超买 / 超卖', 'RSI(14) > 70 / < 30'],
    ['limit', '涨停 / 跌停', '涨跌幅达到涨跌停限制'], ['streak', '连阳 / 连阴', '连续 ≥ 4 根阳线 / 阴线'], ['lhb', '近 5 日龙虎榜', '近 5 个交易日有龙虎榜记录'],
    ['trend', '趋势(上升 / 下降 / 震荡)', '收盘价与 MA20 的位置 + MA20 的斜率(只是位置描述,默认关闭)'],
  ];
  TD.TAG_RULES = RULES;
  const tagCache = {};
  TD.tagsOf = (id) => {
    const s = SY(id); if (!s || (s.kind !== 'stock' && s.kind !== 'etf')) return []; const key = id + '|' + Math.round(TD.q[id].price * 100) + '|' + P().tagOff.join(); if (tagCache[key]) return tagCache[key];
    const K = TD.klData(id, 'day'); const b = K.bars; const N = b.length; const IND = K.ind || (K.ind = TD.indicators(b)); const off = new Set(P().tagOff); const out = [];
    const add = (rule, k, label, tone, why, how) => { if (!off.has(rule)) out.push({ rule, k, label, tone, why, how }); };
    const c = b.map((x) => x.c); const last = c[N - 1]; const m5 = K.ma5[N - 1], m10 = K.ma10[N - 1], m20 = K.ma20[N - 1]; const m20p = K.ma20[N - 6];
    const trend = last > m20 && m20 > m20p ? 'up' : last < m20 && m20 < m20p ? 'down' : 'flat';
    add('trend', 'trend', trend === 'up' ? '上升趋势' : trend === 'down' ? '下降趋势' : '震荡', trend, `收盘价 ${last.toFixed(2)} ${last > m20 ? '高于' : '低于'} MA20(${m20.toFixed(2)}),且 MA20 近 5 日${m20 > m20p ? '向上' : '向下'}。`, '趋势标签只是对当前位置的描述;顺势的信号更可靠。');
    if (m5 > m10 && m10 > m20 && last > m20) add('ma', 'ma', '多头排列', 'up', `MA5(${m5.toFixed(2)}) > MA10(${m10.toFixed(2)}) > MA20(${m20.toFixed(2)}),且收盘价在 MA20 上方。`, '多头排列时回踩 MA10 / MA20 不破,常被当作趋势延续的买点。');
    else if (m5 < m10 && m10 < m20 && last < m20) add('ma', 'ma', '空头排列', 'down', `MA5(${m5.toFixed(2)}) < MA10(${m10.toFixed(2)}) < MA20(${m20.toFixed(2)}),且收盘价在 MA20 下方。`, '空头排列时反弹到 MA10 / MA20 附近容易受压。');
    for (let k = 0; k < 3; k++) { const i = N - 1 - k; if (IND.DIF[i - 1] <= IND.DEA[i - 1] && IND.DIF[i] > IND.DEA[i]) { add('macd', 'macd', k ? `MACD金叉(${k}日前)` : 'MACD金叉', 'up', `DIF(${IND.DIF[i].toFixed(2)})在 ${k ? k + ' 个交易日前' : '今日'}上穿 DEA(${IND.DEA[i].toFixed(2)})。`, '零轴上方的金叉更有参考价值;横盘时容易是假信号。'); break; } if (IND.DIF[i - 1] >= IND.DEA[i - 1] && IND.DIF[i] < IND.DEA[i]) { add('macd', 'macd', k ? `MACD死叉(${k}日前)` : 'MACD死叉', 'down', `DIF(${IND.DIF[i].toFixed(2)})在 ${k ? k + ' 个交易日前' : '今日'}下穿 DEA(${IND.DEA[i].toFixed(2)})。`, '零轴下方的死叉说明空头动能更强;结合成交量确认。'); break; } }
    for (let k = 0; k < 3; k++) { const i = N - 1 - k; const a = IND.KDJ[i - 1], d = IND.KDJ[i]; if (!a || !d) break; if (a[0] <= a[1] && d[0] > d[1]) { add('kdj', 'kdjx', k ? `KDJ金叉(${k}日前)` : 'KDJ金叉', 'up', `K(${d[0].toFixed(1)})在 ${k ? k + ' 个交易日前' : '今日'}上穿 D(${d[1].toFixed(1)})。`, '低位(K < 30)的金叉更有参考价值;高位金叉容易钝化。'); break; } if (a[0] >= a[1] && d[0] < d[1]) { add('kdj', 'kdjx', k ? `KDJ死叉(${k}日前)` : 'KDJ死叉', 'down', `K(${d[0].toFixed(1)})在 ${k ? k + ' 个交易日前' : '今日'}下穿 D(${d[1].toFixed(1)})。`, '高位(K > 70)的死叉更值得警惕;低位死叉往往是下跌末段。'); break; } }
    for (let k = 0; k < 3; k++) { const i = N - 1 - k; if (!(K.ma5[i - 1] > 0) || !(K.ma10[i - 1] > 0)) break; if (K.ma5[i - 1] <= K.ma10[i - 1] && K.ma5[i] > K.ma10[i]) { add('macross', 'macx', k ? `均线金叉(${k}日前)` : '均线金叉', 'up', `MA5(${K.ma5[i].toFixed(2)})在 ${k ? k + ' 个交易日前' : '今日'}上穿 MA10(${K.ma10[i].toFixed(2)})。`, '短期均线上穿中期均线,说明短线转强;震荡市里假信号多。'); break; } if (K.ma5[i - 1] >= K.ma10[i - 1] && K.ma5[i] < K.ma10[i]) { add('macross', 'macx', k ? `均线死叉(${k}日前)` : '均线死叉', 'down', `MA5(${K.ma5[i].toFixed(2)})在 ${k ? k + ' 个交易日前' : '今日'}下穿 MA10(${K.ma10[i].toFixed(2)})。`, '短线转弱的提示,要结合 MA20 位置判断。'); break; } }
    const kd = IND.KDJ[N - 1]; if (kd[0] > 80 && kd[2] > 100) add('kdj', 'kdj', 'KDJ超买', 'down', `K ${kd[0].toFixed(1)}、J ${kd[2].toFixed(1)} 处于超买区。`, '超买是风险提示而不是卖出信号,强势股可能钝化。'); else if (kd[0] < 20) add('kdj', 'kdj', 'KDJ超卖', 'up', `K ${kd[0].toFixed(1)} 低于 20,处于超卖区。`, '超卖后需要看到止跌(如放量阳线)再考虑。');
    const rs = IND.RSI[N - 1]; if (rs > 70) add('rsi', 'rsi', 'RSI超买', 'down', `RSI(14) = ${rs.toFixed(1)},高于 70。`, '连续在 70 上方运行属于强势特征。'); else if (rs < 30) add('rsi', 'rsi', 'RSI超卖', 'up', `RSI(14) = ${rs.toFixed(1)},低于 30。`, '下跌趋势中 RSI 可以长期低于 30。');
    const bo = IND.BOLL[N - 1]; if (bo && last > bo[0]) add('boll', 'boll', '突破布林上轨', 'up', `收盘价 ${last.toFixed(2)} 高于上轨 ${bo[0].toFixed(2)}。`, '突破上轨伴随放量属于强势;缩量突破容易回落。'); else if (bo && last < bo[2]) add('boll', 'boll', '跌破布林下轨', 'down', `收盘价 ${last.toFixed(2)} 低于下轨 ${bo[2].toFixed(2)}。`, '跌破下轨是极端偏弱,但也可能出现反弹。');
    for (let k = 0; k < 3; k++) { const i = N - 1 - k; if (c[i - 1] < K.ma20[i - 1] && c[i] > K.ma20[i]) { add('ma20', 'ma20', k ? `站上20日线(${k}日前)` : '站上20日线', 'up', `收盘价在 ${k ? k + ' 个交易日前' : '今日'}上穿 MA20(${K.ma20[i].toFixed(2)})。`, '站上后能连续 2–3 天不跌回,有效性更高。'); break; } if (c[i - 1] > K.ma20[i - 1] && c[i] < K.ma20[i]) { add('ma20', 'ma20', k ? `跌破20日线(${k}日前)` : '跌破20日线', 'down', `收盘价在 ${k ? k + ' 个交易日前' : '今日'}下穿 MA20(${K.ma20[i].toFixed(2)})。`, '跌破后反抽无力,趋势才算转弱。'); break; } }
    const v5 = b.slice(N - 6, N - 1).reduce((a, x) => a + x.v, 0) / 5; const vr = b[N - 1].v / v5; const upDay = b[N - 1].c >= b[N - 1].o; if (vr > 1.8) add('vol', 'vol', upDay ? '放量上涨' : '放量下跌', upDay ? 'up' : 'down', `今日成交量是前 5 日均量的 ${vr.toFixed(2)} 倍。`, '放量上涨更健康;放量下跌 / 放量滞涨要小心。'); else if (vr < 0.6) add('vol', 'vol', '缩量', 'flat', `今日成交量仅为前 5 日均量的 ${vr.toFixed(2)} 倍。`, '缩量上涨说明追涨意愿不足;缩量回调往往是良性调整。');
    const hi60 = Math.max(...c.slice(N - 60)); const lo60 = Math.min(...c.slice(N - 60)); const hi250 = Math.max(...c.slice(N - 250)); const lo250 = Math.min(...c.slice(N - 250));
    if (last >= hi250 - 1e-9) add('high', 'h250', '250日新高', 'up', '收盘价创近 250 个交易日(约 1 年)新高。', '创新高意味着上方没有套牢盘,但需要成交量配合。'); else if (last >= hi60 - 1e-9) add('high', 'h60', '60日新高', 'up', '收盘价创近 60 个交易日(约 3 个月)新高。', '突破前期平台后回踩确认,是常见的观察点。'); else if (last <= lo250 + 1e-9) add('high', 'l250', '250日新低', 'down', '收盘价创近 250 个交易日新低。', '创新低说明趋势仍在向下,抄底需要等待企稳信号。'); else if (last <= lo60 + 1e-9) add('high', 'l60', '60日新低', 'down', '收盘价创近 60 个交易日新低。', '');
    const lim = /^(sz300|sz301|sh688)/.test(id) ? 0.2 : 0.1; const p = TD.q[id].price / TD.q[id].prev - 1; if (p >= lim - 0.001) add('limit', 'zt', '涨停', 'up', `今日涨幅 ${(p * 100).toFixed(2)}%,触及涨停价。`, '看封单量与是否反复打开(炸板)判断强弱。'); else if (p <= -lim + 0.001) add('limit', 'dt', '跌停', 'down', `今日跌幅 ${(p * 100).toFixed(2)}%,触及跌停价。`, '');
    let st = 0; for (let i = N - 1; i > 0 && b[i].c >= b[i].o; i--) st++; let sd = 0; for (let i = N - 1; i > 0 && b[i].c < b[i].o; i--) sd++; if (st >= 4) add('streak', 'st', `${st}连阳`, 'up', `最近连续 ${st} 个交易日收阳线(收盘 ≥ 开盘)。`, '连阳之后的缩量整理更稳;长上影线是减速信号。'); else if (sd >= 4) add('streak', 'sd', `${sd}连阴`, 'down', `最近连续 ${sd} 个交易日收阴线。`, '');
    if (TD.lhbHas && TD.lhbHas(id)) add('lhb', 'lhb', '龙虎榜', 'warn', `近 5 个交易日登上龙虎榜:${TD.lhbHas(id)}。`, '在「龙虎榜」页点开可以看买卖席位明细。');
    const order = { limit: 0, lhb: 1, vol: 2, macd: 3, kdj: 3, macross: 3, ma: 4, ma20: 5, high: 5, boll: 6, rsi: 7, streak: 8, trend: 9 }; out.sort((x, y) => (order[x.rule] ?? 9) - (order[y.rule] ?? 9)); return (tagCache[key] = out);
  };
  const tagChip = (id, t, mini) => `<span class="tg ${t.tone} ${mini ? 'mini' : ''}" data-hint="tag:${id}:${t.k}">${t.label}</span>`;
  // inline=true:名称/代码那一行后面的内联标签(不占单独一行);悬停整组显示「技术指标判定」提示,逐个标签悬停看规则。
  TD.tagsHtml = (id, inline) => {
    const all = TD.tagsOf(id); if (!all.length) return '';
    const st = ST(); const lim = inline ? 4 : 6; const max = st.tagMore ? 99 : lim; const shown = all.slice(0, max);
    return `<span class="tagrow ${inline ? 'inline' : ''}" title="技术指标判定 · 悬停看规则">${shown.map((t) => tagChip(id, t)).join('')}${all.length > lim ? `<button class="tg more" data-act="toggle" data-k="tagMore">${st.tagMore ? '收起' : `+${all.length - lim}`}</button>` : ''}</span>`;
  };

  /* ======================================================
     板块标签:主板 / 创业板 / 科创板 / 北交所(按代码段判断)
     ====================================================== */
  TD.boardByCode = (c) => { if (/^(688|689)/.test(c)) return ['科创板', 'kc', '科创']; if (/^(300|301|302)/.test(c)) return ['创业板', 'cy', '创业']; if (/^(8|4|920)/.test(c)) return ['北交所', 'bj', '北交']; if (/^60/.test(c)) return ['沪主板', 'zb', '主板']; return ['深主板', 'zb', '主板']; };
  TD.boardOf = (id) => { const s = SY(id); return s && s.kind === 'stock' ? TD.boardByCode(s.code) : null; };
  const chipOf = (b) => (b[1] === 'zb' ? '' : `<span class="bchip mini ${b[1]}" title="${b[0]}">${{ kc: '科', cy: '创', bj: '北' }[b[1]]}</span>`); // 主板不显示;科 / 创 / 北 作为名称后的小徽章
  TD.boardChip = (id, big) => { const b = TD.boardOf(id); return b ? chipOf(b, big) : ''; };
  TD.boardChipCode = (code) => chipOf(TD.boardByCode(code), false);
  TD.rowTags = (id) => { const n = P().tagShow; if (!n) return ''; const s = SY(id); if (s.kind !== 'stock' && s.kind !== 'etf') return ''; const ts = TD.tagsOf(id).filter((t) => t.rule !== 'trend').slice(0, n); return ts.map((t) => `<span class="mtg ${t.tone}">${t.label.replace(/\(.*\)/, '')}</span>`).join(''); };
  // 过滤框支持 #标签(例:#金叉、#放量)
  const match0 = TD.match; TD.match = (k, s) => { if (typeof k === 'string' && k.trim().startsWith('#')) { const q = k.trim().slice(1); return !q || TD.tagsOf(s.id).some((t) => t.label.includes(q)); } return match0(k, s); };

  /* ======================================================
     四、集合竞价面板 / 龙虎榜上榜记录(详情页下方)
     ====================================================== */
  const auctionPanel = (id) => {
    const AU = TD.auction(id); const s = SY(id); const days = TD.series5(id); const on = P().kAuction; const mx = Math.max(...days.map((d) => Math.abs(d.auction.gap)), 0.2);
    const bars = days.map((d) => `<div class="au-d"><div class="hcw">${`<div class="hc"><div class="t">${d.auction.gap > 0 ? `<i class="up" style="height:${Math.max(2, (Math.abs(d.auction.gap) / mx) * 22)}px"></i>` : ''}</div><div class="b">${d.auction.gap < 0 ? `<i class="down" style="height:${Math.max(2, (Math.abs(d.auction.gap) / mx) * 22)}px"></i>` : ''}</div></div>`}<span>${String(d.date.getMonth() + 1).padStart(2, '0')}-${String(d.date.getDate()).padStart(2, '0')}</span></div><em class="${cls(d.auction.gap)}">${pct(d.auction.gap)}</em></div>`).join('');
    return `<div class="panel dx"><h5><span class="hintable" data-hint="竞价">集合竞价</span><small>腾讯 5 日分时 · 结果可回溯 5 日</small></h5>
      <div class="au-top"><div><span class="lab">开盘价(竞价结果)</span><b class="big num ${cls(AU.gap)}">${AU.open.toFixed(s.dec)}</b></div><div class="au-gap"><span class="lab">较昨收</span><b class="num ${cls(AU.gap)}">${pct(AU.gap)}</b></div></div>
      <div class="envrow"><span>竞价成交量</span><b class="num">${AU.vol.toLocaleString()} 手</b><span></span></div><div class="envrow"><span>竞价成交额</span><b class="num">${(AU.amt / 1e4).toFixed(0)} 万</b><span></span></div><div class="envrow"><span>占昨日成交量</span><b class="num">${AU.ratio.toFixed(2)}%</b><span class="faint">竞价量比</span></div>
      <div class="hc-wrap"><div class="au-cap">近 5 日高开 / 低开幅度</div><div class="au-days">${bars}</div></div>
      <div class="au-sw"><span>在分时图显示竞价区段</span>${TD.sw('prefs.kAuction')}</div>
      <div class="nt" style="margin-top:6px">竞价过程曲线(09:15–09:25 虚拟匹配价)需要在盘前开着 TrendDash 才能记录,当日起本机累积;更早的日子只有竞价结果。盘中实时竞价尚未在交易时段验证。</div></div>`;
  };
  const lhbPanel = (id) => {
    const rec = TD.lhbHas && TD.lhbRows().filter((r) => r.id === id); if (!rec || !rec.length) return '';
    return `<div class="panel dx"><h5>龙虎榜 · 近期上榜<small>新浪</small></h5>${rec.map((r) => `<div class="envrow click" data-act="openLhb" data-arg="${r.idx}"><span>${r.date} · ${r.reason}</span><b class="num ${cls(r.net)}">${r.net >= 0 ? '净买' : '净卖'} ${Math.abs(r.net / 1e4).toFixed(2)}亿</b><span>${I('chevr', 12)}</span></div>`).join('')}<div class="nt" style="margin-top:6px">点击进入「龙虎榜」查看买卖前五席位。</div></div>`;
  };
  const extra0 = TD.detailExtra;
  TD.detailExtra = (id) => {
    const base = extra0 ? extra0(id) : ''; const s = SY(id); if (!s || (s.kind !== 'stock' && s.kind !== 'etf') || ST().viewState === 'empty') return base;
    const add = auctionPanel(id) + lhbPanel(id); return base ? base.replace(/<\/div>$/, add + '</div>') : `<div class="dextra">${add}</div>`;
  };

  /* ======================================================
     五、快讯(电报)
     ====================================================== */
  const SRC = { cls: ['财联社', 'cls'], sina: ['新浪 7×24', 'sina'], ths: ['同花顺', 'ths'], wscn: ['华尔街见闻', 'wscn'] };
  const nid = (n) => idByName(n);
  const mk = (hm, day, src, lv, title, body, names) => ({ hm, day, src, lv, title, body, ids: (names || []).map(nid).filter(Boolean) });
  const NEWS0 = [
    mk('17:52', 0, 'sina', 'A', '国家金融研究院吴晓求严正声明:停止传播不实误导内容', '国家金融研究院吴晓求 12 月 12 日发布严正声明:近期有微信公众号发布文章,伪称其观点,相关内容纯属虚构,已向有关部门举报。', []),
    mk('17:33', 0, 'cls', 'C', '', '财联社 12 月 12 日电,沙特民防部门发布警报,称法拉桑省可能存在危险。', []),
    mk('17:21', 0, 'wscn', 'B', '美联储官员:明年降息节奏取决于通胀数据', '美联储一位官员周六表示,是否继续降息将取决于未来几个月的通胀与就业数据,目前不预设路径。美元指数短线小幅走高。', []),
    mk('16:58', 0, 'cls', 'A', '宁德时代:与欧洲车企签署电池长期供货协议', '宁德时代公告,与欧洲某头部车企签署多年期动力电池供货协议,合作覆盖多个纯电平台,具体金额以后续订单为准。', ['宁德时代']),
    mk('16:40', 0, 'ths', 'B', '工信部:推动新型储能规模化应用', '工信部表示,将推动新型储能多场景规模化应用,完善标准体系与并网机制。', ['宁德时代', '比亚迪']),
    mk('16:12', 0, 'cls', 'B', '贵州茅台:控股股东增持计划实施完毕', '贵州茅台公告,控股股东增持计划已实施完毕,累计增持金额达到计划区间。', ['贵州茅台']),
    mk('15:47', 0, 'cls', 'C', '', '财联社 12 月 12 日电,央行今日开展逆回购操作,当日有部分逆回购到期,净回笼资金小幅。', []),
    mk('15:20', 0, 'sina', 'B', '国际金价周五收涨,周线连涨', '伦敦现货黄金周五收涨,本周累计上涨,避险需求与美元走弱共同推动。', ['伦敦金', '沪金主连']),
    mk('14:55', 0, 'wscn', 'C', '', '美股三大期指周六小幅波动,投资者等待下周通胀数据。', []),
    mk('14:31', 0, 'cls', 'A', '证监会:进一步规范上市公司股份回购', '证监会发布通知,进一步规范上市公司股份回购行为,强调回购资金来源与信息披露,严厉打击以回购为名的违规减持。', []),
    mk('13:45', 0, 'ths', 'C', '', '同花顺 12 月 12 日讯,本周北交所新增多家受理企业,涉及高端制造、新材料。', []),
    mk('12:18', 0, 'cls', 'B', '比亚迪:11 月新能源汽车销量同比增长', '比亚迪公布产销快报,11 月新能源汽车销量同比增长,海外销量继续创新高。', ['比亚迪']),
    mk('11:02', 0, 'wscn', 'B', '欧洲央行:通胀回落路径符合预期', '欧洲央行官员称,通胀回落路径符合预期,不排除继续调整政策利率。德国 DAX 指数周五收涨。', ['德国DAX30']),
    mk('10:15', 0, 'sina', 'C', '', '新浪财经讯,多家银行下调存款挂牌利率,中小银行跟进。', ['平安银行', '中国平安']),
    mk('15:12', 1, 'cls', 'A', '两市成交额 1.73 万亿元,较上一交易日放量', '截至收盘,沪指跌 1.67%,深证成指跌 2.31%,创业板指跌 2.96%,两市成交额 1.73 万亿元,放量 8.4%。', []),
    mk('14:06', 1, 'cls', 'B', '科创板:半导体设备板块午后走强', '半导体设备板块午后拉升,多只科创板个股涨幅居前,相关 ETF 成交额放大。', ['科创半导体']),
    mk('11:35', 1, 'wscn', 'B', '日经 225 周五收跌 0.5%', '日本股市周五收跌,出口类股票走弱,日元对美元小幅升值。', ['日经225']),
    mk('09:48', 1, 'cls', 'C', '', '财联社 12 月 11 日电,商务部:将继续扩大高水平对外开放,优化外资企业营商环境。', []),
  ];
  TD.newsItems = NEWS0.map((n, i) => Object.assign(n, { id: 'n' + i, unread: i < 3 })); TD.newsNew = new Set();
  TD.newsUnread = () => TD.newsItems.filter((n) => n.unread).length;
  const POOL = [
    ['cls', 'A', '工信部:将出台新能源汽车下乡新政', '工信部有关负责人表示,将出台新一轮新能源汽车下乡政策,支持农村充电设施建设。', ['比亚迪', '宁德时代']],
    ['cls', 'A', '贵州茅台:拟推出新一轮分红方案', '贵州茅台公告,董事会审议通过中期分红方案,拟每 10 股派现。', ['贵州茅台']],
    ['wscn', 'B', '美国 11 月 CPI 低于预期', '美国劳工部公布的数据显示,11 月 CPI 同比涨幅低于市场预期,美股期货拉升。', []],
    ['ths', 'C', '同花顺快讯:北向资金今日小幅净买入', '沪深股通今日合计净买入。', []],
  ];
  let poolI = 0;
  const dayName = { 0: '今天 12-12 周六', 1: '昨天 12-11 周五' };
  const watchIds = () => new Set(TD.allItems());
  const shouldAlert = (n) => { const p = P(); if (!p.newsAlert) return false; const kw = (p.newsKeywords || '').split(/[,，\s]+/).filter(Boolean); if (kw.some((k) => (n.title + n.body).includes(k))) return true; const imp = n.lv === 'A'; const watch = n.ids.some((i) => watchIds().has(i)); return p.newsScope === 'important' ? imp : p.newsScope === 'watch' ? watch : imp || watch; };
  TD.newsShouldAlert = shouldAlert;
  A.newsPush = () => {
    const st = ST(); const t = POOL[poolI++ % POOL.length]; const d = new Date(); const hm = String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0');
    const it = { id: 'p' + Date.now(), hm, day: 0, src: t[0], lv: t[1], title: t[2], body: t[3], ids: t[4].map(nid).filter(Boolean), unread: st.view !== 'news' }; TD.newsItems.unshift(it); TD.newsNew.add(it.id);
    if (shouldAlert(it)) TD.sysNotice(`${SRC[it.src][0]} · ${it.lv === 'A' ? '重要快讯' : '快讯'}`, `${it.title || it.body}`); else TD.toast('收到 1 条新快讯(不满足提醒规则,未弹系统通知)');
    TD.render();
  };
  A.newsToggle = (el) => { const st = ST(); st.newsOpen = st.newsOpen || {}; st.newsOpen[el.dataset.arg] = !st.newsOpen[el.dataset.arg]; TD.render(); };
  A.newsAllRead = () => { TD.newsItems.forEach((n) => (n.unread = false)); TD.newsNew.clear(); TD.render(); };
  A.toggleNewsSrc = (el) => { const a = P().newsSrcs; const k = el.dataset.arg; const i = a.indexOf(k); if (i >= 0) { if (a.length > 1) a.splice(i, 1); } else a.push(k); TD.save(); TD.render(); };
  TD.newsMarkRead = () => { TD.newsNew = new Set(TD.newsItems.filter((n) => n.unread).map((n) => n.id)); TD.newsItems.forEach((n) => (n.unread = false)); };
  const scopeText = () => { const p = P(); if (!p.newsAlert) return '提醒已关闭'; return ({ important: '仅重要(红色)', watch: '仅自选相关', both: '重要 + 自选相关' })[p.newsScope] + (p.newsKeywords ? ' + 关键词' : ''); };
  TD.newsHtml = () => {
    const st = ST(); const p = P(); 
    const q = (st.newsQ || '').trim(); const w = watchIds(); let list = TD.newsItems.filter((n) => p.newsSrcs.includes(n.src));
    if (st.newsTab === 'imp') list = list.filter((n) => n.lv === 'A'); else if (st.newsTab === 'watch') list = list.filter((n) => n.ids.some((i) => w.has(i)));
    if (st.newsSrc && st.newsSrc !== 'all') list = list.filter((n) => n.src === st.newsSrc); if (q) list = list.filter((n) => (n.title + n.body).includes(q));
    let lastDay = -1; const open = st.newsOpen || {};
    const rows = list.map((n) => {
      const hd = n.day !== lastDay ? `<div class="nw-day">${dayName[n.day]}</div>` : ''; lastDay = n.day; const isOpen = open[n.id]; const fresh = TD.newsNew.has(n.id);
      const stocks = n.ids.map((i) => `<span class="nw-st" data-act="openDetail" data-arg="${i}">${SY(i).name}<em class="${cls(TD.q[i].price - TD.q[i].prev)}" data-q="pct:${i}">${TD.val(i, 'pct')}</em></span>`).join('');
      const head = n.title ? `<b class="nw-ti">${n.title}</b>` : ''; const watch = n.ids.some((i) => w.has(i));
      return `${hd}<div class="nw-i lv${n.lv} ${fresh ? 'fresh' : ''} ${isOpen ? 'open' : ''}" data-act="newsToggle" data-arg="${n.id}"><div class="nw-t num">${n.hm}</div><div class="nw-d"><i></i></div><div class="nw-c"><div class="nw-m"><span class="nw-src ${SRC[n.src][1]}">${SRC[n.src][0]}</span>${n.lv === 'A' ? '<span class="nw-lv">重要</span>' : ''}${watch ? '<span class="nw-w">自选</span>' : ''}${fresh ? '<span class="nw-new">新</span>' : ''}</div><div class="nw-b ${isOpen ? '' : 'clamp'}">${head}${n.title ? ' ' : ''}${n.body}</div>${stocks ? `<div class="nw-s">${stocks}</div>` : ''}${isOpen ? `<div class="nw-a"><button class="btn sm" data-act="toast" data-arg="已复制">复制</button><button class="btn sm" data-act="toast" data-arg="已在浏览器打开原文">${I('link', 12)} 原文</button></div>` : ''}</div></div>`;
    }).join('') || '<div class="pop-empty">没有符合条件的快讯</div>';
    return `<div class="news">
      <div class="nw-head"><div><h2>快讯</h2><div class="sub"><span class="sesstag live"><i></i>实时</span><span>每 ${p.newsRefresh} 秒刷新 · 上次 ${TD.fmt.clock()}</span><span class="faint">·</span><span>${p.newsSrcs.map((k) => SRC[k][0]).join(' · ')}</span></div></div>
        <span class="spacer"></span><button class="btn sm ${p.newsAlert ? 'on' : ''} tip" data-tip="系统提醒:${scopeText()}" data-act="toggle" data-k="prefs.newsAlert">${I('bell', 13)} 提醒 ${p.newsAlert ? '开' : '关'}</button><button class="btn sm" data-act="gotoSec" data-arg="sec-news">提醒规则…</button></div>
      <div class="nw-bar">${TD.seg('newsTab', [['all', '全部'], ['imp', '重要'], ['watch', '自选相关']])}<label class="field" style="width:190px">${I('search')}<input data-bind="newsQ" placeholder="搜索快讯" value="${TD.esc(st.newsQ || '')}"></label>
        <select class="nw-sel" data-bind="newsSrc"><option value="all" ${st.newsSrc === 'all' ? 'selected' : ''}>全部来源</option>${p.newsSrcs.map((k) => `<option value="${k}" ${st.newsSrc === k ? 'selected' : ''}>${SRC[k][0]}</option>`).join('')}</select><span class="spacer"></span>
        <button class="btn sm plain" data-act="newsAllRead">全部已读</button><button class="btn sm tip" data-tip="原型演示:模拟收到一条新快讯,按当前提醒规则决定是否弹系统通知" data-act="newsPush">模拟新快讯</button></div>
      <div class="nw-list">${rows}</div>
      <div class="bd-foot">快讯来自公开网页接口(财联社 / 新浪 / 同花顺 / 华尔街见闻),同一事件多源转载时只保留一条(优先财联社)。「重要」对应财联社的加红电报(A 级)。以上为原型示例内容,非真实新闻。</div></div>`;
  };
  A.gotoSec = (el) => { const st = ST(); st.settings = true; st.setSec = el.dataset.arg; TD.render(); setTimeout(() => { const sc = TD.$('.sw-scroll'); const s2 = sc && sc.querySelector('#' + el.dataset.arg); if (sc && s2) sc.scrollTop = s2.offsetTop - 8; }, 60); };

  /* ======================================================
     六、龙虎榜
     ====================================================== */
  const SEAT = ['机构专用', '深股通专用', '沪股通专用', '中信证券股份有限公司上海分公司', '国泰君安证券股份有限公司成都北一环路证券营业部', '华泰证券股份有限公司深圳益田路荣超商务中心证券营业部', '东方财富证券股份有限公司拉萨团结路第二证券营业部', '招商证券股份有限公司深圳深南大道车公庙证券营业部', '中国银河证券股份有限公司绍兴证券营业部', '财通证券股份有限公司杭州上塘路证券营业部'];
  const R1 = '日涨幅偏离值达 7% 的证券', R2 = '日跌幅偏离值达 7% 的证券', R3 = '连续三个交易日内,涨幅偏离值累计达 20% 的证券', R4 = '日换手率达到 20% 的证券', R5 = '连续三个交易日内,跌幅偏离值累计达 20% 的证券';
  const LHB0 = [['宁德时代', 'sz300750', 268.4, 10.02, 66.3, R1, 4.82], ['比亚迪', 'sz002594', 312.8, -9.98, 58.1, R2, -3.1], ['华立股份', '603038', 12.44, -21.02, 20.97, R5, -0.82], ['富奥股份', '000030', 9.31, 12.89, 30.62, R3, 1.36], ['冰山冷热', '000530', 7.76, 20.40, 36.21, R3, 0.54], ['中国平安', 'sh601318', 58.9, 7.12, 41.5, R1, 2.05], ['科创半导体', 'sh588170', 0.838, 8.2, 12.3, R4, 0.31], ['深华发A', '000020', 14.52, 10.02, 8.3, R1, 0.22], ['国芯科技', '688262', 35.8, 15.6, 14.1, R4, -0.45], ['世纪华通', '002602', 8.91, 9.99, 52.4, R1, 2.77], ['天龙集团', '300063', 5.12, -19.9, 9.6, R5, -0.38], ['泰晶科技', '603738', 21.6, 10.0, 6.8, R1, 0.19]];
  TD.lhbRows = () => LHB0.map(([name, code, price, chg, amt, reason, net], idx) => { const id = SY(code) ? code : Object.keys(TD.symbols).find((i) => SY(i).name === name) || null; return { idx, name, code: id ? SY(id).code : code, id, price, chg, amt, reason, net: net * 1e4, date: '12-11' }; });
  TD.lhbHas = (id) => { const r = TD.lhbRows().find((x) => x.id === id); return r ? r.reason : ''; };
  const seatsOf = (r) => { const h = hashOf(r.name); const mk2 = (n, base) => Array.from({ length: n }, (_, i) => ({ s: SEAT[(h + i * 3) % SEAT.length], v: Math.round(base * (1 - i * 0.17) * (0.8 + ((h >> i) % 5) / 10)) })); const buy = mk2(5, Math.abs(r.net) / 1e4 * 2600 + 3200), sell = mk2(5, Math.abs(r.net) / 1e4 * 2000 + 2600); return { buy, sell }; };
  A.openLhb = (el) => { const st = ST(); st.view = 'lhb'; st.lhbSel = Number(el.dataset.arg) || 0; st.settings = false; TD.render(); };
  A.lhbOpen = (el) => { const id = el.dataset.sym; if (id) A.openDetail({ dataset: { arg: id } }); };
  A.lhbSel = (el) => { ST().lhbSel = Number(el.dataset.arg); TD.render(); };
  TD.lhbHtml = () => {
    const st = ST(); let rows = TD.lhbRows(); const w = watchIds();
    if (st.lhbTab === 'inst') rows = rows.filter((r) => seatsOf(r).buy.some((x) => x.s === '机构专用')); else if (st.lhbTab === 'watch') rows = rows.filter((r) => r.id && w.has(r.id));
    const sel = rows.find((r) => r.idx === st.lhbSel) || rows[0]; const days = ['12-11 周五', '12-10 周四', '12-09 周三', '12-08 周二', '12-05 周五'];
    const table = rows.map((r) => `<div class="lh-r ${sel && sel.idx === r.idx ? 'sel' : ''}" data-act="lhbSel" data-arg="${r.idx}" ${r.id ? `data-dact="lhbOpen" data-sym="${r.id}" title="单击看席位 · 双击或点名称查看行情"` : ''}><span class="nm"><span class="l1"><b class="${r.id ? 'lk' : ''}" ${r.id ? `data-act="lhbOpen" data-sym="${r.id}"` : ''}>${r.name}</b>${r.id && w.has(r.id) ? '<i class="nw-w">自选</i>' : ''}</span><small class="num">${r.code}${TD.boardChipCode(r.code)}</small></span><span class="num">${r.price}</span><span class="num ${cls(r.chg)}">${pct(r.chg)}</span><span class="num">${r.amt.toFixed(1)}亿</span><span class="num ${cls(r.net)}">${(r.net / 1e4).toFixed(2)}亿</span><span class="rs">${r.reason}</span></div>`).join('') || '<div class="pop-empty">没有符合条件的上榜记录</div>';
    let detail = '<div class="pop-empty">选择左侧一只股票查看买卖席位</div>';
    if (sel) { const sd = seatsOf(sel); const col = (arr, c) => arr.map((x, i) => `<div class="lh-s"><span class="no">${i + 1}</span><span class="sn ${x.s === '机构专用' ? 'inst' : ''}">${x.s}</span><b class="num ${c}">${x.v.toLocaleString()}万</b></div>`).join('');
      detail = `<div class="lh-dh"><div><b>${sel.name}</b> <span class="num muted">${sel.code}</span></div>${sel.id ? `<button class="btn sm" data-act="openDetail" data-arg="${sel.id}">查看行情</button>` : ''}</div><div class="nt">${sel.reason}</div>
        <div class="lh-sum"><div><span>龙虎榜净买入</span><b class="num ${cls(sel.net)}">${(sel.net / 1e4).toFixed(2)}亿</b></div><div><span>成交额</span><b class="num">${sel.amt.toFixed(1)}亿</b></div><div><span>涨跌幅</span><b class="num ${cls(sel.chg)}">${pct(sel.chg)}</b></div></div>
        <div class="lh-t up">买入前五席位</div>${col(sd.buy, 'up')}<div class="lh-t down">卖出前五席位</div>${col(sd.sell, 'down')}<div class="nt" style="margin-top:8px">数据来自新浪龙虎榜页面(收盘后 17:30 左右更新),席位名称与金额以交易所披露为准。</div>`; }
    return `<div class="lhb"><div class="nw-head"><div><h2>龙虎榜</h2><div class="sub"><span>每个交易日收盘后更新</span><span class="faint">·</span><span>新浪 · 备选同花顺</span><span class="faint">·</span><span>双击一行或点名称跳到行情</span></div></div></div>
      <div class="nw-bar"><div class="seg sm">${days.map((d, i) => `<button class="${i === 0 ? 'on' : ''}" data-act="toast" data-arg="原型仅演示 12-11 当日">${d}</button>`).join('')}</div><span class="spacer"></span>${TD.seg('lhbTab', [['all', '全部上榜'], ['inst', '有机构席位'], ['watch', '自选相关']])}</div>
      <div class="lh-cols"><div class="lh-list"><div class="lh-r th"><span>股票</span><span>收盘价</span><span>涨跌幅</span><span>成交额</span><span>净买入</span><span>上榜原因</span></div>${table}</div><div class="lh-det">${detail}</div></div>
      <div class="bd-foot">以上为原型示例数据。龙虎榜是交易所公开信息,仅在触发异常波动条件的个股上榜,不代表买卖建议。</div></div>`;
  };


  /* ======================================================
     涨跌停:涨停板 / 跌停板 / 炸板(新浪全市场榜单 + 涨跌停价计算,无需额外接口)
     ====================================================== */
  const LZ = [['深华发A', '000020', 14.52, 10.02, 8.3, 6.8, 11.2], ['世纪华通', '002602', 8.91, 9.99, 52.4, 9.7, 13.5], ['泰晶科技', '603738', 21.6, 10.0, 6.8, 7.4, 10.0], ['华映科技', '000536', 4.37, 10.08, 32.75, 12.3, 15.1], ['国芯科技', '688262', 35.8, 20.0, 14.1, 18.6, 21.4], ['金橙科技', '301288', 27.15, 20.0, 5.2, 21.2, 20.0], ['天通股份', '600330', 18.92, 10.0, 22.7, 8.9, 12.3], ['利欧股份', '002131', 3.52, 10.0, 18.9, 5.3, 10.0], ['新华传媒', '600825', 9.18, 10.04, 11.6, 14.2, 10.0], ['*ST九鼎', '600053', 6.33, 5.0, 0.5, 3.1, 5.0], ['北交示例', '832000', 12.4, 30.0, 0.9, 9.8, 30.0], ['中恒电气', '002364', 15.6, 10.03, 9.4, 11.6, 14.8]];
  const LD = [['天龙集团', '300063', 5.12, -19.9, 9.6, 12.4, 20.0], ['华立股份', '603038', 12.44, -10.0, 20.97, 9.1, 10.0], ['ST东时', '603377', 2.91, -5.0, 1.01, 2.8, 5.0], ['比亚迪示例', '002594', 212.8, -9.98, 58.1, 3.4, 12.1], ['创新医疗', '002173', 17.25, -10.01, 14.9, 10.2, 11.3], ['科创示例', '688100', 22.3, -20.0, 3.3, 15.9, 21.0]];
  const LB = [['东方海洋', '002086', 5.31, 6.12, 70.05, 22.4, 11.0, 10.0], ['捷荣技术', '002855', 13.11, 4.8, 18.7, 15.1, 9.8, 10.0], ['浙江东方', '600120', 4.76, 3.9, 29.06, 8.6, 8.2, 10.0], ['青海春天', '600381', 5.89, 2.2, 8.06, 12.0, 9.1, 10.0], ['四通股份', '603838', 14.15, 5.7, 12.88, 16.8, 8.8, 10.0], ['金徽酒', '603919', 18.92, 3.1, 9.95, 6.2, 7.4, 10.0], ['红太阳', '000525', 5.15, 7.4, 11.92, 19.0, 11.1, 10.0], ['科创炸板示例', '688010', 41.2, 8.4, 6.1, 14.3, 17.5, 20.0]];
  TD.limitHtml = () => {
    const st = ST(); const tab = st.limitTab || 'up'; const M = TD.mkt;
    const sealRate = Math.round((M.limitUp / (M.limitUp + LB.length * 3)) * 100);
    const stat = (t, v, c) => `<div class="lm-s"><span>${t}</span><b class="num ${c || ''}">${v}</b></div>`;
    const row = (r, kind) => { const [name, code, price, chg, amt, turn, amp, ex] = r; const id = Object.keys(TD.symbols).find((i) => SY(i).code === code); const last = kind === 'blast' ? `<span class="num up">+${(Number(ex) || 0).toFixed(2)}%</span>` : `<span class="num">${amp.toFixed(1)}%</span>`;
      return `<div class="lm-r" ${id ? `data-act="openDetail" data-arg="${id}"` : `data-act="toast" data-arg="原型里没有这只标的的详情"`} title="点击查看行情"><span class="nm"><b>${name}</b><small class="num">${code}${TD.boardChipCode(code)}</small></span><span class="num">${price}</span><span class="num ${cls(chg)}">${pct(chg)}</span>${last}<span class="num">${amt.toFixed(2)}亿</span><span class="num">${turn.toFixed(1)}%</span></div>`; };
    const lists = { up: LZ.map((r) => row(r)), down: LD.map((r) => row(r)), blast: LB.map((r) => row([r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7]], 'blast')) };
    const head = tab === 'blast' ? ['最高涨幅', '成交额'] : ['振幅', '成交额'];
    return `<div class="lm"><div class="nw-head"><div><h2>涨跌停</h2><div class="sub">${sessionNoteSafe()}<span>按各板块涨跌幅限制计算(主板 10% · 创业板 / 科创板 20% · 北交所 30% · ST 5%)</span><span class="faint">·</span><span>新浪全市场榜单</span></div></div></div>
      <div class="lm-stats">${stat('涨停', M.limitUp, 'up')}${stat('跌停', M.limitDown, 'down')}${stat('炸板', LB.length * 3, '')}${stat('封板率', sealRate + '%', '')}${stat('连板最高', '5 板', 'up')}</div>
      <div class="nw-bar">${TD.seg('limitTab', [['up', `涨停板 ${M.limitUp}`], ['down', `跌停板 ${M.limitDown}`], ['blast', `炸板 ${LB.length * 3}`]])}<span class="spacer"></span><span class="faint" style="font-size:11px">点击一行查看行情</span></div>
      <div class="lm-list"><div class="lm-r th"><span>股票</span><span>现价</span><span>涨跌幅</span><span>${head[0]}</span><span>成交额</span><span>换手率</span></div>${lists[tab].join('')}</div>
      <div class="bd-foot">炸板 = 盘中触及涨停价但收盘未封住。封板率 = 涨停 ÷ (涨停 + 炸板)。涨停价按前收盘与板块比例计算,可能与交易所有一个最小价位的误差。以上为原型示例数据。</div></div>`;
  };
  const sessionNoteSafe = () => { const vs = ST().viewState; return TD.sessTag(vs === 'normal' || !vs ? 'normal' : vs); };

  /* ======================================================
     七、设置分区:历史数据 / 快讯 / 技术标签
     ====================================================== */
  A.toggleTagRule = (el) => { const a = P().tagOff; const k = el.dataset.arg; const i = a.indexOf(k); if (i >= 0) a.splice(i, 1); else a.push(k); TD.save(); TD.render(); };
  A.histSync = () => { const st = ST(); st.histMode = 'syncing'; st.histPct = 5; TD.render(); const iv = setInterval(() => { st.histPct = Math.min(100, st.histPct + 19); if (st.histPct >= 100) { clearInterval(iv); st.histMode = 'ok'; TD.toast('历史 K 线补全完成,已保存到本机'); } TD.render(); }, 500); };
  TD.extraSettingsSecs = (frm, fsec, sw, seg) => {
    const p = P(); const chipSel = (arr, all, act, nm) => `<div class="chipsel">${all.map((k) => `<button class="chip ${arr.includes(k) ? 'on' : ''}" data-act="${act}" data-arg="${k}">${nm(k)}</button>`).join('')}</div>`;
    return fsec('sec-hist', '历史数据',
      frm('本地历史缓存', '日 / 周 / 月 K 线的全部历史保存在本机,下次只请求最新几根再合并,不重复下载。', '<span class="muted num">12 个标的 · 6.3 MB</span>') +
      frm('新加入标的时自动补全', '加入自选后在后台一次拉取上市以来的完整历史(同花顺一次一个请求;失败时用腾讯分页,间隔 ≥ 1 秒)。', sw('prefs.histAuto')) +
      frm('立即补全全部自选', '把还没补全的标的逐个补齐;已完整的会跳过。', '<button class="btn" data-act="histSync">开始补全</button>') +
      frm('存储方式', '保存「不复权」价格 + 复权因子;前复权 / 后复权在本机计算。因为分红送股会改变前复权的历史价格,直接保存前复权会和新数据对不上。', '<span class="muted">不复权 + 复权因子</span>') +
      frm('分钟 K 线', '数据源只提供最近约 600 根,不做本地累积(图表上会标注「近 600 根」)。', '<span class="muted">不保存</span>') +
      frm('清除本地历史', '清除后下次打开会重新补全。', '<button class="btn danger" data-act="toast" data-arg="原型演示:已清除">清除…</button>')) +
    fsec('sec-news', '快讯',
      frm('快讯来源', '同一事件多源转载时只保留一条(优先财联社)。至少保留一个来源。', chipSel(p.newsSrcs, ['cls', 'sina', 'ths', 'wscn'], 'toggleNewsSrc', (k) => SRC[k][0])) +
      frm('刷新间隔', '仅在快讯页可见、或开启提醒时轮询;休市夜间自动放缓。', seg('prefs.newsRefresh', [[15, '15 秒'], [30, '30 秒'], [60, '60 秒']])) +
      frm('系统提醒', '新快讯满足下面的规则时,通过 macOS 通知中心提醒,点击通知直接打开快讯页。', sw('prefs.newsAlert')) +
      frm('提醒范围', '「重要」= 财联社加红电报(A 级);「自选相关」= 快讯关联的个股在你的自选里。', seg('prefs.newsScope', [['important', '仅重要'], ['watch', '仅自选相关'], ['both', '重要 + 自选相关']])) +
      frm('关键词', '包含任一关键词的快讯一律提醒,用逗号分隔。', `<label class="field" style="width:230px"><input data-bind="prefs.newsKeywords" value="${TD.esc(p.newsKeywords)}" placeholder="例如:降息,回购,立案"></label>`) +
      frm('夜间免打扰', '23:00–07:00 只提醒「重要」,其余静默进入快讯列表。', sw('prefs.newsQuiet')) +
      frm('防刷屏', '同一小时内最多弹 6 条系统通知,超出的合并为「还有 N 条快讯」。', '<span class="muted">6 条 / 小时</span>') +
      frm('测试', '', '<button class="btn" data-act="newsPush">模拟一条新快讯</button>')) +
    fsec('sec-tags', '技术标签',
      frm('列表中显示标签', '在标的列表每一行代码后面显示最重要的几个标签;详情页总是显示全部。也可在过滤框输入「#金叉」「#放量」按标签筛选。', seg('prefs.tagShow', [[0, '不显示'], [1, '最多 1 个'], [2, '最多 2 个']])) +
      TD.TAG_RULES.map(([k, n, d]) => `<div class="frm"><div class="lb">${n}<small>${d}</small></div><div class="ct"><button class="switch ${p.tagOff.includes(k) ? '' : 'on'}" data-act="toggleTagRule" data-arg="${k}" role="switch" aria-checked="${!p.tagOff.includes(k)}"></button></div></div>`).join('') +
      frm('说明', '', '<span class="muted" style="text-align:right;max-width:340px;font-size:11.5px">标签全部由本机用日 K 数据计算,只用于快速定位,不构成投资建议。</span>'));
  };

  /* ======================================================
     八、待确认页面
     ====================================================== */
  const win = (h) => TD.mainWindow({ height: h });
  const ctl = (items) => `<div class="row wrap" style="gap:14px;margin-bottom:12px">${items.join('')}</div>`;
  const lab = (t) => `<span class="muted">${t}</span>`;
  const reset = (o) => () => { const st = ST(); st.settings = false; st.view = 'list'; Object.assign(st, o); };

  TD.reg({
    id: 'klinex', group: G, title: '⑧ K 线悬浮窗·全历史·5日·竞价', h1: 'K 线:跟随鼠标的悬浮窗、完整历史、5 日分时、集合竞价、指标提示与个股标签',
    lead: '日 / 周 / 月 K 线鼠标移到哪根,就在鼠标旁边弹出悬浮窗(开高低收、量额、振幅、当期涨跌幅、<b>自该根收盘至今的涨跌幅</b>)。历史数据一次补全并保存在本机,往前翻不再「断」。下面是可操作的真窗口。',
    enter: reset({ sel: 'sh600519', chartMode: 'kline_day', viewState: 'normal' }),
    render() {
      const st = ST();
      return ctl([lab('图表'), TD.seg('chartMode', [['minute', '分时'], ['kline_day', '日'], ['kline_week', '周'], ['kline_month', '月'], ['minute5', '5日'], ['k_m30', '30分']]), lab('历史数据状态'), TD.seg('histMode', [['ok', '已完整'], ['syncing', '首次补全中'], ['partial', '部分失败'], ['fail', '首页也失败']]), lab('竞价区段'), TD.sw('prefs.kAuction')]) +
        ctl([lab('标的'), `<div class="seg">${[['sh600519', '贵州茅台'], ['sz300750', '宁德时代'], ['sh588170', 'ETF'], ['sh000001', '上证指数']].map(([i, t]) => `<button class="${st.sel === i ? 'on' : ''}" data-act="set" data-k="sel" data-v="${i}">${t}</button>`).join('')}</div>`, `<span class="hint">鼠标在 K 线上移动看悬浮窗;拖动 / 触控板横滑往前翻;右上「全部」一屏看完 21 年;「竞价」开关控制分时左侧灰色区段</span>`]) + win(900) +
        sec('一、悬浮窗里有什么', '', tbl(['区块', '内容', '说明'], [
          ['标题', '日期 + 星期 + 周期(日K / 周K / 月K / 5分K…)', '周 K、月 K 显示该周 / 月最后一个交易日'],
          ['价格', '开盘、收盘、最高、最低(收盘按涨跌着色;最高 / 最低相对前收着色)', '涨跌色与全局「红涨绿跌」「摸鱼模式」一致'],
          ['量额', '成交量、成交额、振幅、换手率(股票 / ETF)', '指数 / 外盘没有换手率时显示前收'],
          ['当期涨跌', '涨跌额 + 涨跌幅(日K:当日;周K:当周;月K:当月)', '以上一根的收盘价为基准'],
          ['至今涨跌', '<b>从该根收盘价算到最新价</b>的涨跌幅,并注明隔了多少个交易日 / 周 / 月', '你要的「从当日算至今」。最新一根显示「最新一根」'],
          ['均线', 'MA5 / MA10 / MA20 在该根的数值', '颜色与图上的均线一致'],
          ['位置', '跟随鼠标,默认在右下;靠近右 / 下边缘时自动翻到另一侧', '不遮住十字光标'],
        ]))
        + sec('二、历史数据:一次补全,永久保存,合并展示', '', tbl(['问题', '现状', '改进'], [
          ['为什么翻不动', '现在每次只拉最近 600 根(约 2.4 年日 K),前面没有数据', '改为一次性拉全:日 K 约 21 年(茅台 6062 根,2001-08-27 起)、周 K 1276 根、月 K 304 根'],
          ['怎么拉', '腾讯接口单次最多 640 根;新浪最多约 1023 根且不能指定结束日期', '<b>同花顺 d.10jqka.com.cn/v6/line/hs_代码/01|11|21/all.js</b> 一个请求返回全部(日 K 约 196 KB);失败时用腾讯按「结束日期」分页(约 10 次,间隔 ≥ 1 秒)'],
          ['怎么存', '无本地存储', '按标的 + 周期保存「不复权」K 线 + 复权因子(JSON / SQLite 均可),放在应用支持目录'],
          ['怎么合并', '—', '每次打开只请求最新几十根,按日期去重合并;分红送股日会重新校验复权因子'],
          ['复权', '直接用接口的前复权', '<b>腾讯 / 同花顺的前复权在早期会出现负数</b>(茅台 2001 年前复权开盘 −125.5);改为本机用「不复权 + 因子」自己算前复权,不再出错'],
          ['分钟 K', '5/15/30/60 分钟', '数据源只有近 600 根,不做本地累积,图表角标写「近 600 根」'],
          ['展示', '一屏最多 300 根', '可缩放到「全部」;一屏根数太多时自动改画收盘价面积线(看长期趋势),放大后恢复蜡烛'],
        ]))
        + sec('三、补全过程的几种状态(顶部切换「历史数据状态」)', '', tbl(['状态', '图表表现', '用户能做什么'], [
          ['已完整', '角标「✓ 历史完整 · 5,200 根」,悬停显示起始日期与本地保存说明', '随便翻,随便缩放'],
          ['首次补全中', '图表上方横幅 + 进度条;已先给出最近一页(640 根)', '可以立即看最近 2.5 年,完成后自动合并,无需重开'],
          ['部分失败', '横幅「已保存 2,560 / 5,200 根」+「立即重试」', '已有数据正常使用,后台自动重试'],
          ['首页也失败', '同上,只有 640 根', '同「图表加载失败」的退避重试策略'],
        ]))
        + sec('四、5 日分时', '', tbl(['项', '设计'], [
          ['位置', '分时图右边新增「5日」页签(分时 · 5日 · 5分 · 15分 · …)'], ['内容', '连续 5 个交易日的分时,日期分隔竖线;基准为 5 日前的昨收,右轴涨幅 = 相对 5 日前', ],
          ['数据', '腾讯 `appstock/app/day/query?code=sh600519` 一次返回 5 天的分钟数据(已验证)'], ['适用', 'A 股个股 / ETF / A 股指数;期货、外盘暂不支持(按钮置灰)'],
        ]))
        + sec('五、集合竞价', '', tbl(['项', '设计 / 数据'], [
          ['能拿到什么', '<b>竞价结果</b>:腾讯分时每天第一根 09:30 的价 / 量 / 额就是集合竞价撮合结果(已验证:茅台 12-11 价 1538.68 × 866 手 = 1.3325 亿 = 该根成交额)'],
          ['拿不到什么', '09:15–09:25 的<b>虚拟匹配价过程曲线</b>:没有找到免费的历史接口。方案:盘前开着 TrendDash 时每 3 秒记录一次新浪 / 腾讯快照,当日起在本机累积(盘中实时竞价<b>尚未在交易时段验证</b>)'],
          ['图表', '分时图左侧多出一小段灰色「竞价」区(虚拟价曲线 + 匹配量柱 + 开盘价圆点);5 日图每天起点画一个空心点;图表工具栏「竞价」开关 + 设置里可永久关闭'],
          ['详情面板', '「集合竞价」:开盘价、高开 / 低开幅度、竞价成交量 / 额、占昨日成交量比例,以及近 5 日高开 / 低开柱图'],
          ['适用', '只对 A 股个股 / ETF 显示;指数、期货、外盘没有集合竞价,开关隐藏'],
        ]))
        + sec('六、指标提示窗', '', tbl(['入口', '内容'], [
          ['在哪里有', '详情页的统计格(量比 / 市盈率 / 市净率 / 市值 / 涨跌停价 / 换手率 / 振幅 / 委比…)、K 线副图的 MACD / KDJ / RSI / BOLL / 成交量、均线图例、竞价标题'],
          ['怎么触发', '鼠标停在名称上 0.26 秒出现(名称下有虚线下划线提示可悬停);移开或点击 / 滚动即消失'],
          ['写什么', '「是什么」一句话 + 「怎么参考」2–3 条经验阈值 + 「注意」一条局限;不给买卖结论'],
        ]))
        + sec('七、个股技术标签', '', tbl(['项', '设计'], [
          ['有哪些', '趋势(上升 / 下降 / 震荡)、多头 / 空头排列、MACD 金叉死叉、KDJ / RSI 超买超卖、布林突破、站上 / 跌破 20 日线、放量缩量、60 / 250 日新高新低、涨跌停、连阳连阴、近 5 日龙虎榜(共 12 类,设置里可逐项关闭)'],
          ['在哪里看', '详情页名称下方一排标签(最多 6 个,多的折叠);悬停显示「触发依据 + 怎么参考」;列表每行代码后可显示 0 / 1 / 2 个(设置)'],
          ['怎么定位', '过滤框输入 <code class="k">#金叉</code>、<code class="k">#放量</code> 即按标签筛选(在当前分类或「全部」内)'],
          ['颜色', '偏多 = 涨色、偏空 = 跌色、提示 = 橙色、中性 = 灰;遵守红涨绿跌 / 摸鱼模式'],
          ['口径', '全部由本机日 K 计算,使用上面保存的完整历史,所以 250 日新高等标签才可靠'],
        ]));
    },
  });

  TD.reg({
    id: 'newsx', group: G, title: '⑨ 快讯与龙虎榜', h1: '快讯(电报)· 龙虎榜:新入口、系统提醒与数据源',
    lead: '主窗口分类栏最上面的「市场」分组现在有三个入口:<b>看板 · 快讯 · 龙虎榜</b>。快讯聚合财联社等电报,满足规则时走 macOS 系统通知。',
    enter: reset({ view: 'news' }),
    render() {
      const st = ST();
      return ctl([lab('当前页'), TD.seg('view', [['board', '看板'], ['news', '快讯'], ['limit', '涨跌停'], ['lhb', '龙虎榜']]), lab('提醒范围'), TD.seg('prefs.newsScope', [['important', '仅重要'], ['watch', '仅自选相关'], ['both', '重要 + 自选相关']]), lab('系统提醒'), TD.sw('prefs.newsAlert'), `<button class="btn sm" data-act="newsPush">模拟一条新快讯</button>`]) + win(820)
        + sec('一、快讯怎么设计', '', tbl(['区域', '设计', '为什么'], [
          ['入口', '分类栏「市场」→「快讯」(带未读红点);窄轨道 / 分类条 / 标题下拉里同样有', '快讯是持续流动的信息,和「标的分类」不是一回事'],
          ['时间轴', '左侧时间 + 竖线,按「今天 / 昨天」分组;红色圆点 = 重要(财联社加红),粗体【标题】+ 正文两行折叠,点击展开全文', '常规电报产品(财联社 / 同花顺 7×24)的做法:时间优先、可快速扫读'],
          ['筛选', '全部 / 重要 / 自选相关 + 来源下拉 + 搜索;关联个股显示成可点击的小标签(带实时涨跌幅),点击进入该股详情', '把新闻和你持有的标的连起来,是最有用的部分'],
          ['未读', '分类栏出现红色数字角标,进入快讯页后清零,新到的几条前面保留「新」标记', '和邮件 / 消息类 App 一致'],
          ['去重', '同一事件多个来源转载只保留一条(优先财联社)', '财联社内容常被同花顺 / 新浪转载,否则会刷屏'],
        ]))
        + sec('二、系统提醒', '', tbl(['规则', '说明'], [
          ['开关', '快讯页右上「提醒」按钮 / 设置 → 快讯;关闭后只在列表里显示,不弹通知'],
          ['范围', '仅重要(A 级)· 仅自选相关 · 两者之一;另加「关键词」(如 降息、回购、立案)命中即提醒'],
          ['免打扰', '23:00–07:00 只提醒重要,其余静默;休市日的普通快讯不提醒'],
          ['防刷屏', '同一小时最多 6 条系统通知,超出合并成「还有 N 条快讯」'],
          ['点击通知', '打开主窗口并定位到这条快讯'],
          ['可行性', '走现有的「价格提醒」同一套 macOS 通知通道,不新增权限;需要保持应用在菜单栏运行(窗口全部关闭也可以)'],
        ]))
        + sec('三、数据源(已逐个实际请求验证,2026-12-12)', '', tbl(['来源', '接口', '结果', '字段 / 备注'], [
          ['财联社电报(主)', 'www.cls.cn/v1/roll/get_roll_list?…&sign=', tag('已验证', 'ok'), '需要 sign = md5(sha1(按字母排序的参数串));返回 <code class="k">level</code> A/B/C(A=加红重要)、<code class="k">ctime</code>、<code class="k">content</code>、<code class="k">subjects</code>、<code class="k">stock_list</code>(关联个股)。签名算法属网页端公开逻辑,可能变化 → 失败时降级到其它来源'],
          ['新浪 7×24', 'zhibo.sina.com.cn/api/zhibo/feed?zhibo_id=152', tag('已验证', 'ok'), '无需签名;含 <code class="k">rich_text</code>、<code class="k">create_time</code>、<code class="k">tag</code>、<code class="k">ext.stocks</code>(关联个股)。稳定,作为兜底'],
          ['同花顺 7×24', 'news.10jqka.com.cn/tapp/news/push/stock/', tag('已验证', 'ok'), '无需签名;内容大量转载财联社(正文末尾有「(财联社)」)→ 用于去重对照'],
          ['华尔街见闻', 'api-one-wscn.awtmt.com/apiv1/content/lives', tag('已验证', 'ok'), '无需签名;偏宏观 / 海外,有 channel 过滤'],
          ['金十数据', 'flash-api.jin10.com', tag('不可用', 'bad'), '请求返回 502,不采用'],
        ]))
        + sec('四、龙虎榜', '', tbl(['项', '设计 / 数据'], [
          ['入口', '分类栏「市场」→「龙虎榜」;个股详情下方,如果近期上过榜,会多一块「龙虎榜 · 近期上榜」,点进来直接定位'],
          ['布局', '左:当日上榜股票表(收盘价 / 涨跌幅 / 成交额 / 净买入 / 上榜原因);右:选中个股的买入前五 / 卖出前五席位;顶部切换最近 5 个交易日,筛选「全部 / 有机构席位 / 自选相关」'],
          ['数据', '新浪 <code class="k">vip.stock.finance.sina.com.cn/q/go.php/vInvestConsult/kind/lhb/index.phtml?tradedate=…</code>(GBK 网页,可解析出股票、收盘价、对应值、成交量额、上榜原因、买卖营业部)' + ' ' + tag('已验证可取', 'ok')],
          ['风险', '是 HTML 解析,页面改版会失效 → 单独的解析测试;备选同花顺 <code class="k">data.10jqka.com.cn/ifmarket/lhbggxq/report/日期/</code>(也是网页,已验证可取)'],
          ['时间', '收盘后约 17:30 之后才有当日数据;盘中显示「上一个交易日」并标注更新时间'],
          ['与标签联动', '近 5 日上榜的个股自动带「龙虎榜」标签;可选「龙虎榜出现自选股时系统提醒」(默认关)'],
        ]));
    },
  });

  TD.reg({
    id: 'catbtn', group: G, title: '⑩ 分类栏紧凑化与按钮', h1: '分类栏更紧凑、智能分类按类型、按钮统一成圆形',
    lead: '分类栏每行一行:图标 + 名称 + 右侧汇总(↑涨 ↓跌 与平均涨幅,不再写「均」,也不再占第二行)。智能分类新增 <b>个股 / ETF / 指数</b>。所有图标按钮去掉方形底,悬停 / 选中 / 按下都是圆形。',
    enter: reset({ sel: 'sh600519', chartMode: 'minute' }),
    render() {
      const p = P();
      return ctl([lab('展开时样式'), TD.seg('prefs.catStyle', TD.catStyles), lab('分类汇总'), TD.seg('prefs.catSummary', [['full', '涨跌家数 + 平均涨幅'], ['avg', '仅平均涨幅'], ['none', '不显示']]), lab('智能分类'), TD.sw('prefs.smartCats')]) + win(720)
        + sec('按钮状态(全部圆形)', '', `<div class="btn-gal">${[['默认', ''], ['悬停', 'hov'], ['选中', 'on'], ['按下', 'prs'], ['禁用', 'dis']].map(([n, c]) => `<div><button class="ibtn ${c === 'on' ? 'on' : ''} ${c === 'hov' ? 'hov' : ''} ${c === 'prs' ? 'prs' : ''}" ${c === 'dis' ? 'disabled style="opacity:.35"' : ''}>${I('plus')}</button><small>${n}</small></div>`).join('')}<div><button class="ibtn sm">${I('minus')}</button><small>小号 24</small></div><div><button class="ibtn">${I('sliders')}</button><small>标准 28</small></div></div>`)
        + sec('规则', '', tbl(['项', '规则'], [
          ['外观', '无底色、无方形轮廓;图标 15pt(小号 13pt);默认 28pt 圆(小号 24pt)'], ['悬停', '圆形浅灰底(与悬停背景一致)'], ['选中 / 开启', '圆形强调色浅底 + 图标强调色(原来的「开启」是方块)'],
          ['按下', '圆形稍深底 + 轻微缩放(0.94);键盘焦点显示圆形焦点环'], ['文字按钮', '保持圆角矩形(btn),只有「图标按钮」是圆的,避免和胶囊混淆'],
          ['范围', '分类栏顶部 / 底部、标的列表工具栏、详情页右上角、K 线缩放按钮、设置返回等所有图标按钮;不影响菜单栏状态项与悬浮窗的玻璃按钮(本来就是圆)'],
        ]))
        + sec('分类栏的行', '', tbl(['项', '设计'], [
          ['一行一类', '图标 · 名称 · 右侧汇总,行高 30pt(原来两行 40pt),同样的高度能多放 3–4 个分类'], ['右侧汇总', '「完整」:<span class="up">↑3</span> <span class="down">↓5</span> 与平均涨幅;「仅平均」:只有平均涨幅;「不显示」:改显示标的数'],
          ['去掉「均」和「平」', '涨跌家数里不再显示持平数量;「均」字删除,数字本身说明了含义;完整信息放到悬停提示(涨 / 跌 / 个数)'], ['市场入口', '分类栏最上面新增「市场」分组:看板 · 快讯 · 龙虎榜;和「全部」「我的分类」用分隔线隔开'],
          ['智能分类', '榜单类:已固定 / 涨幅榜 / 跌幅榜 / 最近查看;<b>类型类:个股 / ETF / 指数</b>(按标的类型自动归类,指数包含 A 股指数与全球指数)。总开关仍是「智能分类」'],
        ]))
        + sec('还有这些我建议考虑(请在底部「综合检查」里勾选)', '', tbl(['建议', '价值', '数据 / 难度'], [
          ['K 线上标注分红送转 / 除权日', '解释为什么价格「跳」了,也让复权更直观', '新浪 / 同花顺有分红送配接口(待验证);中'],
          ['导出 K 线 CSV', '我们已经把完整历史存在本机,顺手导出,方便做自己的分析', '无新数据源;小'],
          ['异动提醒(急涨急跌 / 放量 / 涨停炸板)', '复用快讯的系统通知通道,用技术标签作触发', '无新数据源;中'],
          ['公告 / 研报入口(个股详情)', '新闻之外最常看的两类信息', '新浪 / 巨潮有公告列表(待验证);中'],
          ['所属板块 / 概念标签', '给个股增加「行业 / 概念」标签,和技术标签一起用于过滤', '新浪 / 同花顺有板块成分接口(待验证);中'],
          ['盘后固定价格交易', '科创板 / 创业板 15:05–15:30 有盘后成交,新浪行情最后一个字段已带出(已见到 <code class="k">D|5100|7864200</code>)', '字段已有;小'],
          ['多标的叠加对比走势', '用同一基准看两只股票谁更强', '无新数据源;中'],
          ['北向资金', '2024 年 8 月后交易所不再披露实时数据,免费源只剩日度 → 先不做', '—'],
        ]));
    },
  });
})();
