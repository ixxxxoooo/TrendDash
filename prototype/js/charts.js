/* ==========================================================
   charts.js — 分时图 / K 线图(Canvas)。
   对应 MyGO 的 ui/chart + Element.Draw 自绘方案:数据变化时绘制一次,
   悬停只更新十字光标与提示框(与 1.5.0 的 AppKit 画布思路一致)。
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD;
  const css = (n) => getComputedStyle(document.body).getPropertyValue(n).trim();
  const FONT = '11px -apple-system, "PingFang SC", sans-serif';

  // 配色:每次绘制时读取,浅/深色与摸鱼模式切换后自动生效
  function palette() {
    return { up: css('--up'), down: css('--down'), t1: css('--t1'), t2: css('--t2'), t3: css('--t3'), sep: css('--sep'), warn: css('--warn'), accent: css('--accent'), win: css('--win'), glass: css('--glass') };
  }
  const trendColor = (P, v) => (v > 0 ? P.up : v < 0 ? P.down : P.t2);

  function setupCanvas(host) {
    const cv = document.createElement('canvas'); host.appendChild(cv);
    const tip = document.createElement('div'); tip.className = 'tipbox'; host.appendChild(tip);
    return { cv, tip };
  }
  function fit(cv, host) {
    const dpr = window.devicePixelRatio || 1; const w = host.clientWidth, h = host.clientHeight;
    cv.width = w * dpr; cv.height = h * dpr; const g = cv.getContext('2d'); g.setTransform(dpr, 0, 0, dpr, 0, 0); return { g, w, h };
  }

  // 提示框跟随鼠标:默认在指针右下,靠近边缘时翻到另一侧
  const placeTip = (ctx, w, h) => {
    const t = ctx.tip; t.style.display = 'block'; const tw = t.offsetWidth, th = t.offsetHeight; let x = (ctx.mx || 0) + 18, y = (ctx.my || 0) + 16;
    if (x + tw > w - 4) x = (ctx.mx || 0) - tw - 18; if (y + th > h - 4) y = h - th - 4; if (x < 4) x = 4; if (y < 4) y = 4; t.style.left = x + 'px'; t.style.top = y + 'px';
  };
  const f2 = (v, d = 2) => Number(v).toFixed(d);
  const bigNum = (v, unit) => (v >= 1e8 ? (v / 1e8).toFixed(2) + '亿' : v >= 1e4 ? (v / 1e4).toFixed(2) + '万' : Math.round(v)) + (unit || '');
  const dstr = (d) => d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
  const WK = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];

  /* ---------- 集合竞价(模拟数据;真实竞价结果来自腾讯 5 日分时每天第一根 09:30 的价 / 量 / 额) ---------- */
  TD.auction = (id) => {
    const sym = TD.symbols[id], se = TD.series(id); const prev = sym.prev; const open = se.open; const seq = []; let seed = 7; sym.id.split('').forEach((c) => (seed = (seed * 31 + c.charCodeAt(0)) % 9973));
    const vol = Math.round(8000 + (seed % 700) * 20); // 竞价成交量(手)
    for (let k = 0; k <= 10; k++) { const t = k / 10; const noise = Math.sin(seed + k * 1.7) * 0.0016 * prev * (1 - t); seq.push([`09:${String(15 + k).padStart(2, '0')}`, k === 10 ? open : prev + (open - prev) * (0.15 + 0.85 * t) + noise, Math.round(vol * (0.05 + 0.95 * Math.pow(t, 1.5)))]); }
    const prevVol = vol * (28 + (seed % 17)); const amt = vol * 100 * open;
    return { prev, open, gap: (open / prev - 1) * 100, vol, amt, ratio: (vol / prevVol) * 100, seq, prevVol };
  };
  // 5 个交易日的分时(每天 48 个 5 分钟点)+ 每日竞价结果:由日 K 的开高低收派生
  TD.series5 = (id) => {
    const K = TD.kline(id, 'day'); const bars = K.bars.slice(-5); const days = [];
    bars.forEach((b, di) => {
      const prev = di === 0 ? K.bars[K.bars.length - 6].c : bars[di - 1].c; let seed = di * 97 + id.length * 13; const r = () => { seed = (seed * 1103515245 + 12345) & 0x7fffffff; return seed / 0x7fffffff; };
      const M = 48; const pts = []; const vol = []; let p = b.o; for (let i = 0; i < M; i++) { const t = (i + 1) / M; const target = b.o + (b.c - b.o) * t; p = target + (r() - 0.5) * (b.h - b.l) * 0.5 * Math.sin(Math.PI * Math.min(1, t * 1.05)); p = Math.max(b.l, Math.min(b.h, p)); pts.push(i === M - 1 ? b.c : p); vol.push(b.v * (i < 4 || i > M - 5 ? 2.2 : 0.7) * (0.5 + r())); }
      days.push({ date: b.t, prev, open: b.o, pts, vol, auction: { open: b.o, gap: (b.o / prev - 1) * 100, vol: Math.round(8000 + r() * 9000) } });
    });
    return days;
  };

  /* ---------- 分时图 ---------- */
  function drawMinute(host, ctx, hover) {
    const { g, w, h } = fit(ctx.cv, host); const P = palette(); const id = host.dataset.sym;
    const sym = TD.symbols[id], q = TD.q[id], se = TD.series(id); const prev = q.prev, dec = sym.dec;
    const L = 54, R = 54, T = 8, priceH = Math.round(h * 0.70), volTop = priceH + 30, volBot = h - 4;
    const pw = w - L - R; g.clearRect(0, 0, w, h); g.font = FONT; g.textBaseline = 'middle';
    // 竞价区:开启「竞价」后,横轴左侧多出 09:15–09:25 一小段(只有 A 股个股 / ETF 有集合竞价)
    const hasAuc = sym.kind === 'stock' || sym.kind === 'etf'; const aucOn = hasAuc && TD.state.prefs.kAuction; const AU = aucOn ? TD.auction(id) : null; const aw = aucOn ? Math.round(pw * 0.085) : 0; ctx.aw = aw; ctx.L = L; ctx.pw = pw;
    const x0 = L + aw, pw2 = pw - aw;
    const dev = Math.max(Math.abs(se.high - prev), Math.abs(se.low - prev), prev * 0.002, ...(AU ? AU.seq.map((v) => Math.abs(v[1] - prev)) : [0])) * 1.1; const lo = prev - dev, hi = prev + dev;
    const X = (i) => x0 + (i / (se.n - 1)) * pw2; const Y = (p) => T + (1 - (p - lo) / (hi - lo)) * (priceH - T);

    // 网格:5 条横线 + 时段竖线
    g.strokeStyle = P.sep; g.lineWidth = 0.5; g.setLineDash([3, 3]);
    for (let k = 0; k <= 4; k++) { const y = T + ((priceH - T) * k) / 4; g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); }
    se.ax.ticks.forEach(([i]) => { g.beginPath(); g.moveTo(X(i), T); g.lineTo(X(i), priceH); g.stroke(); });
    g.setLineDash([]);
    // 竞价区底色 + 虚拟匹配价曲线
    if (AU) {
      g.fillStyle = 'rgba(128,128,128,.12)'; g.fillRect(L, T, aw, volBot - T); g.fillStyle = P.t3; g.textAlign = 'center'; g.textBaseline = 'top'; g.fillText('竞价', L + aw / 2, priceH + 6);
      g.beginPath(); AU.seq.forEach(([, p], k) => { const x = L + (k / (AU.seq.length - 1)) * (aw - 4) + 2; if (k) g.lineTo(x, Y(p)); else g.moveTo(x, Y(p)); }); g.strokeStyle = P.accent; g.lineWidth = 1.2; g.setLineDash([3, 2]); g.stroke(); g.setLineDash([]);
      const ex = L + aw - 2; g.fillStyle = P.accent; g.beginPath(); g.arc(ex, Y(AU.open), 3, 0, 7); g.fill();
      g.strokeStyle = P.accent + '88'; g.lineWidth = 0.8; g.setLineDash([2, 2]); g.beginPath(); g.moveTo(ex, Y(AU.open)); g.lineTo(X(0), Y(se.pts[0])); g.stroke(); g.setLineDash([]);
      const vm = AU.vol; AU.seq.forEach(([, , v], k) => { const x = L + (k / (AU.seq.length - 1)) * (aw - 4) + 2; const bh = (v / vm) * (volBot - volTop) * 0.8; g.fillStyle = P.accent + '88'; g.fillRect(x - 1.5, volBot - bh, 3, bh); });
      g.strokeStyle = P.sep; g.lineWidth = 0.8; g.beginPath(); g.moveTo(x0, T); g.lineTo(x0, volBot); g.stroke();
    }
    g.textBaseline = 'middle';
    // 左价格 / 右涨跌幅刻度
    for (let k = 0; k <= 4; k++) {
      const v = hi - ((hi - lo) * k) / 4; const y = T + ((priceH - T) * k) / 4; const c = Math.abs(v - prev) < 1e-9 ? P.t2 : trendColor(P, v - prev);
      g.fillStyle = c; g.textAlign = 'right'; g.fillText(v.toFixed(dec), L - 6, y); g.textAlign = 'left'; g.fillText(((v / prev - 1) * 100).toFixed(2) + '%', L + pw + 6, y);
    }
    // 昨收基准线(虚线)
    g.strokeStyle = P.t2; g.setLineDash([4, 3]); g.lineWidth = 0.8; g.beginPath(); g.moveTo(L, Y(prev)); g.lineTo(L + pw, Y(prev)); g.stroke(); g.setLineDash([]);
    // 分时线 + 渐变面积
    const col = trendColor(P, q.price - prev); const n = se.filled;
    const grad = g.createLinearGradient(0, T, 0, priceH); grad.addColorStop(0, col + '55'); grad.addColorStop(1, col + '05');
    g.beginPath(); g.moveTo(X(0), Y(se.pts[0])); for (let i = 1; i < n; i++) g.lineTo(X(i), Y(se.pts[i]));
    g.lineWidth = 1.4; g.strokeStyle = col; g.lineJoin = 'round'; g.stroke();
    g.lineTo(X(n - 1), priceH); g.lineTo(X(0), priceH); g.closePath(); g.fillStyle = grad; g.fill();
    // 均价线
    g.beginPath(); g.moveTo(X(0), Y(se.avg[0])); for (let i = 1; i < n; i++) g.lineTo(X(i), Y(se.avg[i])); g.strokeStyle = P.warn; g.lineWidth = 1; g.stroke();
    // 最新价圆点
    g.fillStyle = col; g.beginPath(); g.arc(X(n - 1), Y(se.pts[n - 1]), 3, 0, 7); g.fill();
    // 横轴时间标签
    g.fillStyle = P.t3; g.textBaseline = 'top'; se.ax.ticks.forEach(([i, t], k) => { g.textAlign = k === 0 ? 'left' : k === se.ax.ticks.length - 1 ? 'right' : 'center'; g.fillText(t, k === 0 ? x0 : X(i), priceH + 6); });
    // 成交量柱
    const vmax = Math.max(...se.vol); const bw = Math.max(1, pw2 / se.n * 0.8); g.textBaseline = 'middle';
    for (let i = 0; i < n; i++) { const up = i === 0 ? se.pts[0] >= prev : se.pts[i] >= se.pts[i - 1]; g.fillStyle = up ? P.up : P.down; const bh = (se.vol[i] / vmax) * (volBot - volTop); g.fillRect(X(i) - bw / 2, volBot - bh, bw, bh); }
    g.fillStyle = P.t3; g.textAlign = 'left'; g.textBaseline = 'top'; g.fillText(Math.round(vmax * 4) + (sym.kind === 'stock' || sym.kind === 'etf' ? ' 手' : ''), L + aw + 4, volTop);

    // 十字光标 + 跟随鼠标的提示框
    const t = ctx.tip;
    if (ctx.hA != null && AU) { // 悬停在竞价区
      const k = ctx.hA; const [tm, p, v] = AU.seq[k]; const x = L + (k / (AU.seq.length - 1)) * (aw - 4) + 2; const c = trendColor(P, p - prev);
      g.strokeStyle = P.t2; g.lineWidth = 0.6; g.setLineDash([3, 3]); g.beginPath(); g.moveTo(x, T); g.lineTo(x, volBot); g.moveTo(L, Y(p)); g.lineTo(L + pw, Y(p)); g.stroke(); g.setLineDash([]);
      t.innerHTML = `<div class="kt-h"><b>${tm}</b><em>集合竞价${k === 10 ? '(开盘价)' : ''}</em></div><div class="kt-r"><span>${k === 10 ? '开盘价' : '虚拟匹配价'}</span><b style="color:${c}">${p.toFixed(dec)}  ${TD.fmt.pct((p / prev - 1) * 100)}</b></div><div class="kt-r"><span>累计匹配量</span><b>${v} 手</b></div>${k === 10 ? `<div class="kt-m">竞价额 ${bigNum(AU.amt)} · 量比昨日成交 ${AU.ratio.toFixed(2)}%</div>` : '<div class="kt-m">09:20 后不可撤单;过程曲线由本机盘前记录</div>'}`; placeTip(ctx, w, h);
    } else if (hover != null && hover < n) {
      const x = X(hover), y = Y(se.pts[hover]); g.strokeStyle = P.t2; g.lineWidth = 0.6; g.setLineDash([3, 3]);
      g.beginPath(); g.moveTo(x, T); g.lineTo(x, volBot); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.setLineDash([]);
      g.fillStyle = col; g.beginPath(); g.arc(x, y, 3.5, 0, 7); g.fill(); g.strokeStyle = P.win; g.lineWidth = 1.5; g.stroke();
      const p = se.pts[hover]; const chg = p - prev; const c = trendColor(P, chg);
      t.innerHTML = `<div class="kt-h"><b>${TD.timeAt(se.ax, hover)}</b><em>分时</em></div><div class="kt-r"><span>价格</span><b style="color:${c}">${p.toFixed(dec)}  ${TD.fmt.pct((p / prev - 1) * 100)}</b></div><div class="kt-r"><span>涨跌额</span><b style="color:${c}">${TD.fmt.chg(chg, dec)}</b></div><div class="kt-r"><span>均价</span><b style="color:${P.warn}">${se.avg[hover].toFixed(dec)}</b></div><div class="kt-r"><span>成交</span><b>${Math.round(se.vol[hover])} 手</b></div>`; placeTip(ctx, w, h);
    } else t.style.display = 'none';
  }

  /* ---------- 5 日分时 ---------- */
  function drawMinute5(host, ctx, hover) {
    const { g, w, h } = fit(ctx.cv, host); const P = palette(); const id = host.dataset.sym; const sym = TD.symbols[id], dec = sym.dec; const days = TD.series5(id);
    const L = 54, R = 54, T = 8, priceH = Math.round(h * 0.70), volTop = priceH + 30, volBot = h - 4; const pw = w - L - R; g.clearRect(0, 0, w, h); g.font = FONT; g.textBaseline = 'middle';
    const M = days[0].pts.length; const total = M * days.length; const base = days[0].prev; const all = days.flatMap((d) => d.pts);
    const hasAuc = sym.kind === 'stock' || sym.kind === 'etf'; const aucOn = hasAuc && TD.state.prefs.kAuction;
    const dev = Math.max(Math.max(...all) - base, base - Math.min(...all), base * 0.004) * 1.1; const lo = base - dev, hi = base + dev;
    const X = (i) => L + (i / (total - 1)) * pw; const Y = (p) => T + (1 - (p - lo) / (hi - lo)) * (priceH - T);
    g.strokeStyle = P.sep; g.lineWidth = 0.5; g.setLineDash([3, 3]); for (let k = 0; k <= 4; k++) { const y = T + ((priceH - T) * k) / 4; g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); }
    days.forEach((d, di) => { if (di) { g.beginPath(); g.moveTo(X(di * M), T); g.lineTo(X(di * M), volBot); g.stroke(); } }); g.setLineDash([]);
    for (let k = 0; k <= 4; k++) { const v = hi - ((hi - lo) * k) / 4; const y = T + ((priceH - T) * k) / 4; const c = Math.abs(v - base) < 1e-9 ? P.t2 : trendColor(P, v - base); g.fillStyle = c; g.textAlign = 'right'; g.fillText(v.toFixed(dec), L - 6, y); g.textAlign = 'left'; g.fillText(((v / base - 1) * 100).toFixed(2) + '%', L + pw + 6, y); }
    g.strokeStyle = P.t2; g.setLineDash([4, 3]); g.lineWidth = 0.8; g.beginPath(); g.moveTo(L, Y(base)); g.lineTo(L + pw, Y(base)); g.stroke(); g.setLineDash([]);
    const last = all[all.length - 1]; const col = trendColor(P, last - base);
    const grad = g.createLinearGradient(0, T, 0, priceH); grad.addColorStop(0, col + '40'); grad.addColorStop(1, col + '05');
    g.beginPath(); all.forEach((p, i) => (i ? g.lineTo(X(i), Y(p)) : g.moveTo(X(i), Y(p)))); g.lineWidth = 1.3; g.strokeStyle = col; g.lineJoin = 'round'; g.stroke(); g.lineTo(X(total - 1), priceH); g.lineTo(X(0), priceH); g.closePath(); g.fillStyle = grad; g.fill();
    // 每天一个日期标签;竞价开启时在每天起点画一个空心点(= 当日竞价成交的开盘价)
    g.fillStyle = P.t3; g.textBaseline = 'top'; g.textAlign = 'center'; days.forEach((d, di) => { g.fillText(String(d.date.getMonth() + 1).padStart(2, '0') + '-' + String(d.date.getDate()).padStart(2, '0'), X(di * M + M / 2), priceH + 6); });
    if (aucOn) days.forEach((d, di) => { const x = X(di * M), y = Y(d.open); g.fillStyle = P.win; g.strokeStyle = P.accent; g.lineWidth = 1.4; g.beginPath(); g.arc(x + 1, y, 3, 0, 7); g.fill(); g.stroke(); });
    const vmax = Math.max(...days.flatMap((d) => d.vol)); const bw = Math.max(1, pw / total * 0.8); days.forEach((d, di) => d.vol.forEach((v, i) => { const idx = di * M + i; const up = d.pts[i] >= (i ? d.pts[i - 1] : d.open); g.fillStyle = up ? P.up : P.down; const bh = (v / vmax) * (volBot - volTop); g.fillRect(X(idx) - bw / 2, volBot - bh, bw, bh); }));
    if (hover != null && hover < total) {
      const di = Math.floor(hover / M), i = hover % M; const d = days[di]; const p = d.pts[i]; const x = X(hover), y = Y(p); const c = trendColor(P, p - d.prev);
      g.strokeStyle = P.t2; g.lineWidth = 0.6; g.setLineDash([3, 3]); g.beginPath(); g.moveTo(x, T); g.lineTo(x, volBot); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.setLineDash([]); g.fillStyle = col; g.beginPath(); g.arc(x, y, 3.5, 0, 7); g.fill();
      const mins = 9 * 60 + 30 + Math.round(((i + 1) / M) * 240) + (i + 1 > M / 2 ? 90 : 0); const hh = String(Math.floor(mins / 60)).padStart(2, '0'), mm = String(mins % 60).padStart(2, '0');
      const aucRow = aucOn && i === 0 ? `<div class="kt-m">竞价:开盘 ${d.auction.open.toFixed(dec)}(${TD.fmt.pct(d.auction.gap)}) · ${d.auction.vol} 手</div>` : '';
      ctx.tip.innerHTML = `<div class="kt-h"><b>${dstr(d.date)} ${hh}:${mm}</b><em>5日</em></div><div class="kt-r"><span>价格</span><b style="color:${c}">${p.toFixed(dec)}  ${TD.fmt.pct((p / d.prev - 1) * 100)}</b></div><div class="kt-r"><span>较5日前</span><b style="color:${trendColor(P, p - base)}">${TD.fmt.pct((p / base - 1) * 100)}</b></div><div class="kt-r"><span>成交</span><b>${Math.round(d.vol[i])} 手</b></div>${aucRow}`; placeTip(ctx, w, h);
    } else ctx.tip.style.display = 'none';
  }

  /* ---------- K 线图 ----------
     视图状态 = { off: 右侧被隐藏的根数(0 = 贴着最新), count: 一屏显示几根 };
     历史共 600 根:拖动 / 横向滚动向前翻看,⌘+滚轮 / 双指捏合 / ± 按钮缩放,双击或「回到最新」复位。
     均线用完整历史计算,翻到哪里都连续;纵轴只按当前可见的根数自适应。 */
  // 历史数据状态(原型里用于演示):ok=本地已有完整历史;syncing=首次补全中(先给最近一页);partial=更早的数据补全失败;fail=首页都没拿到
  const HIST_CAP = { syncing: 640, partial: 2560, fail: 640 };
  TD.klData = (id, period) => {
    const K = TD.kline(id, period); const mode = TD.state.histMode || 'ok'; const cap = K.isMin ? 0 : HIST_CAP[mode];
    if (!cap || K.bars.length <= cap) { K.total = K.bars.length; K.limited = false; return K; }
    const key = '_cap' + cap; if (K[key]) return K[key];
    const o = { bars: K.bars.slice(-cap), ma5: K.ma5.slice(-cap), ma10: K.ma10.slice(-cap), ma20: K.ma20.slice(-cap), isMin: K.isMin, total: K.bars.length, limited: true };
    o.ind = TD.indicators(o.bars); return (K[key] = o);
  };
  const KV = (TD.klView = TD.klView || {});
  const kvOf = (id, period) => KV[id + period] || (KV[id + period] = { off: 0, count: 90 });
  const KMIN = 20, KMAX = 9000;
  const kclamp = (v, n) => { v.count = Math.max(KMIN, Math.min(Math.min(KMAX, n), Math.round(v.count))); v.off = Math.max(0, Math.min(n - v.count, Math.round(v.off))); if (v.five && (v.count !== 40 || v.off !== 0)) v.five = false; };
  // 「5日」:最近 5 个交易日的 30 分钟 K 线(每天 8 根,共 40 根),其实就是把 30 分 K 线缩放到最近 40 根
  TD.actions.klFive = (el) => { const id = el.dataset.arg; KV[id + 'm30'] = { off: 0, count: 40, five: true }; TD.state.chartMode = 'k_m30'; TD.render(); };
  TD.klCtlHtml = (id, period) => {
    const v = kvOf(id, period); const KD = TD.klData(id, period); const n = KD.bars.length; kclamp(v, n);
    const first = dstr(KD.bars[0].t); const mode = TD.state.histMode || 'ok'; const isMin = KD.isMin;
    const badge = isMin ? `<span class="histbadge warn tip" data-tip="分钟 K 线只有近 600 根(数据源限制),不做本地累积">近 ${n} 根</span>`
      : mode === 'ok' ? `<span class="histbadge ok tip" data-tip="本地已保存 ${n.toLocaleString()} 根 · ${first} 起(上市以来完整)。每次打开只请求最新几根并合并。">${TD.icon('check', 11)} 历史完整 · ${n.toLocaleString()} 根</span>`
      : mode === 'syncing' ? `<span class="histbadge sync tip" data-tip="首次打开该标的,正在后台补全上市以来的全部历史">补全中 ${TD.state.histPct}%</span>` : `<span class="histbadge warn tip" data-tip="更早的历史补全失败,已有的数据不受影响;会自动重试">历史不完整</span>`;
    return `<span class="kctl"><button class="ibtn tip" data-tip="缩小(显示更多根)" data-act="klZoom" data-arg="${id}|${period}|1.6" ${v.count >= Math.min(KMAX, n) ? 'disabled' : ''}>${TD.icon('minus')}</button><button class="ibtn tip" data-tip="放大(显示更少根)" data-act="klZoom" data-arg="${id}|${period}|0.625" ${v.count <= KMIN ? 'disabled' : ''}>${TD.icon('plus')}</button>
      <button class="chip" data-act="klLatest" data-arg="${id}|${period}" ${v.off === 0 && v.count === 90 ? 'disabled style="opacity:.4;cursor:default"' : ''}>回到最新</button><button class="chip ${v.count >= n ? 'on' : ''}" data-act="klAll" data-arg="${id}|${period}" ${isMin ? 'disabled style="opacity:.4;cursor:default"' : ''}>全部</button></span>${badge}<span class="kinfo" data-kinfo></span>`;
  };
  TD.actions.klZoom = (el) => { const [id, period, f] = el.dataset.arg.split('|'); const v = kvOf(id, period); const n = TD.klData(id, period).bars.length; v.count *= Number(f); kclamp(v, n); TD.render(); };
  TD.actions.klAll = (el) => { const [id, period] = el.dataset.arg.split('|'); const v = kvOf(id, period); const n = TD.klData(id, period).bars.length; v.off = 0; v.count = n; kclamp(v, n); TD.render(); };
  TD.actions.klLatest = (el) => { const [id, period] = el.dataset.arg.split('|'); const v = kvOf(id, period); v.off = 0; v.count = 90; TD.render(); };


  // 历史数据横幅:补全中 / 部分失败时出现在图表上方;完整时不占位置
  TD.histBanner = (id, period) => {
    const st = TD.state; const m = st.histMode || 'ok'; const K = TD.kline(id, period); if (K.isMin || m === 'ok') return '';
    if (m === 'syncing') return `<div class="histbar"><span class="spinner"></span><div><b>正在补全 ${TD.symbols[id].name} 的全部历史 K 线</b><small>已可浏览最近 ${HIST_CAP.syncing} 根;完成后自动合并,无需重新打开。补全后会永久保存在本机。</small></div><div class="progress"><i style="width:${st.histPct}%"></i></div><span class="num muted">${st.histPct}%</span></div>`;
    return `<div class="histbar warn">${TD.icon('warn', 14)}<div><b>更早的历史暂未补全(已保存 ${HIST_CAP.partial.toLocaleString()} / ${K.bars.length.toLocaleString()} 根)</b><small>${m === 'fail' ? '数据源暂不可用,' : '同花顺请求失败,已切换腾讯分页补全,'}已有数据不受影响;稍后自动重试。</small></div><button class="btn sm" data-act="set" data-k="histMode" data-v="ok">立即重试</button></div>`;
  };

  /* ---------- 技术指标(与 Go 端 internal/gui/indicator.go 同一算法) ---------- */
  const emaArr = (a, k) => { let e = null; const f = 2 / (k + 1); return a.map((v) => (e = e == null ? v : v * f + e * (1 - f))); };
  TD.indicators = (bars) => {
    const c = bars.map((b) => b.c); const e12 = emaArr(c, 12), e26 = emaArr(c, 26); const DIF = c.map((_, i) => e12[i] - e26[i]); const DEA = emaArr(DIF, 9); const HIST = DIF.map((v, i) => (v - DEA[i]) * 2);
    let K = 50, D = 50; const KDJ = bars.map((b, i) => { const lo = Math.min(...bars.slice(Math.max(0, i - 8), i + 1).map((x) => x.l)); const hi = Math.max(...bars.slice(Math.max(0, i - 8), i + 1).map((x) => x.h)); const rsv = hi === lo ? 50 : ((b.c - lo) / (hi - lo)) * 100; K = (2 * K + rsv) / 3; D = (2 * D + K) / 3; return [K, D, 3 * K - 2 * D]; });
    let ag = 0, al = 0; const RSI = c.map((v, i) => { if (i === 0) return 50; const d = v - c[i - 1]; const g = Math.max(d, 0), l = Math.max(-d, 0); if (i <= 14) { ag += g / 14; al += l / 14; } else { ag = (ag * 13 + g) / 14; al = (al * 13 + l) / 14; } return al === 0 ? 100 : 100 - 100 / (1 + ag / al); });
    const BOLL = c.map((_, i) => { if (i < 19) return null; const w = c.slice(i - 19, i + 1); const m = w.reduce((a, b) => a + b, 0) / 20; const sd = Math.sqrt(w.reduce((a, b) => a + (b - m) * (b - m), 0) / 20); return [m + 2 * sd, m, m - 2 * sd]; });
    return { DIF, DEA, HIST, KDJ, RSI, BOLL };
  };

  function drawKline(host, ctx, hover) {
    const { g, w, h } = fit(ctx.cv, host); const P = palette(); const id = host.dataset.sym; const period = host.dataset.period;
    const sym = TD.symbols[id], dec = sym.dec; const K = TD.klData(id, period); const all = K.bars; const N = all.length;
    const V = kvOf(id, period); kclamp(V, N); const end = N - V.off, start = end - V.count; const bars = all.slice(start, end); const n = bars.length;
    const L = 8, R = 58, T = 26, MAPH = 10, priceBot = Math.round((h - MAPH) * 0.72), volTop = priceBot + 22, volBot = h - MAPH - 6; const pw = w - L - R; g.clearRect(0, 0, w, h); g.font = FONT;
    const mas = [K.ma5, K.ma10, K.ma20].map((a) => a.slice(start, end));
    const ind = TD.state.prefs.kInd || 'vol'; const IND = K.ind || (K.ind = TD.indicators(all)); const bollS = ind === 'boll' ? IND.BOLL.slice(start, end).filter(Boolean).flat() : [];
    const vals = [...bars.map((b) => b.h), ...bars.map((b) => b.l), ...mas.flat().filter((v) => v != null), ...bollS];
    const hi0 = Math.max(...vals), lo0 = Math.min(...vals); const pad = (hi0 - lo0) * 0.06; const hi = hi0 + pad, lo = lo0 - pad;
    const step = pw / n; const X = (i) => L + step * (i + 0.5); const Y = (p) => T + (1 - (p - lo) / (hi - lo)) * (priceBot - T);
    g.strokeStyle = P.sep; g.lineWidth = 0.5; g.setLineDash([3, 3]); g.textBaseline = 'middle';
    for (let k = 0; k <= 4; k++) { const y = T + ((priceBot - T) * k) / 4; g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.fillStyle = P.t2; g.textAlign = 'left'; g.fillText((hi - ((hi - lo) * k) / 4).toFixed(dec), L + pw + 6, y); }
    g.setLineDash([]);
    // 横轴:日 K 标月份、周 K 标月份、月 K 标年份;只在换月 / 换年处画一次,过密时自动稀疏
    const yearMode = !K.isMin && (period === 'month' || (period === 'week' && step * 4.3 < 38) || (period === 'day' && step * 21 < 38)); const yStep = yearMode ? Math.max(1, Math.ceil(40 / (step * (period === 'day' ? 243 : period === 'week' ? 52 : 12)))) : 1;
    g.fillStyle = P.t3; g.textBaseline = 'top'; g.textAlign = 'center'; let last = -1, lastX = -99;
    bars.forEach((b, i) => {
      const key = K.isMin ? b.t.getMonth() * 31 + b.t.getDate() : yearMode ? b.t.getFullYear() : b.t.getFullYear() * 12 + b.t.getMonth();
      if (key !== last) {
        if (last !== -1 && X(i) - lastX > 34 && i > 1 && i < n - 1 && (!yearMode || b.t.getFullYear() % yStep === 0)) { g.fillText(K.isMin ? String(b.t.getMonth() + 1).padStart(2, '0') + '-' + String(b.t.getDate()).padStart(2, '0') : yearMode ? b.t.getFullYear() + '' : (b.t.getMonth() === 0 ? b.t.getFullYear() + '' : b.t.getMonth() + 1 + '月'), X(i), priceBot + 4); lastX = X(i); }
        last = key;
      }
    });
    const bw = Math.max(1, Math.min(14, step * 0.68)); const dense = step < 1.6; // 一屏塞下太多根时画收盘价面积线,看长期趋势更清楚
    if (dense) { const lc = bars[n - 1].c >= bars[0].c ? P.up : P.down; const gr = g.createLinearGradient(0, T, 0, priceBot); gr.addColorStop(0, lc + '40'); gr.addColorStop(1, lc + '05'); g.beginPath(); bars.forEach((b, i) => (i ? g.lineTo(X(i), Y(b.c)) : g.moveTo(X(i), Y(b.c)))); g.lineWidth = 1.2; g.strokeStyle = lc; g.lineJoin = 'round'; g.stroke(); g.lineTo(X(n - 1), priceBot); g.lineTo(X(0), priceBot); g.closePath(); g.fillStyle = gr; g.fill(); }
    else bars.forEach((b, i) => {
      const up = b.c >= b.o; const c = up ? P.up : P.down; g.strokeStyle = c; g.fillStyle = c; g.lineWidth = 1;
      g.beginPath(); g.moveTo(X(i), Y(b.h)); g.lineTo(X(i), Y(b.l)); g.stroke(); const y1 = Y(Math.max(b.o, b.c)), y2 = Y(Math.min(b.o, b.c)); g.fillRect(X(i) - bw / 2, y1, bw, Math.max(1, y2 - y1));
    });
    const maCols = [P.warn, P.accent, '#af52de'];
    if (!dense) mas.forEach((arr, k) => { g.beginPath(); let s = false; arr.forEach((v, i) => { if (v == null) return; if (!s) { g.moveTo(X(i), Y(v)); s = true; } else g.lineTo(X(i), Y(v)); }); g.strokeStyle = maCols[k]; g.lineWidth = 1; g.stroke(); });
    if (ind === 'boll') { // 布林带叠加在主图
      [[0, P.t2], [1, P.warn], [2, P.t2]].forEach(([k, col]) => { g.beginPath(); let st = false; IND.BOLL.slice(start, end).forEach((v, i) => { if (!v) return; if (!st) { g.moveTo(X(i), Y(v[k])); st = true; } else g.lineTo(X(i), Y(v[k])); }); g.strokeStyle = col; g.lineWidth = 1; g.setLineDash(k === 1 ? [] : [4, 3]); g.stroke(); g.setLineDash([]); });
    }
    const subLine = (arr, col, lo2, hi2) => { g.beginPath(); let st = false; arr.forEach((v, i) => { const y = volBot - ((v - lo2) / (hi2 - lo2)) * (volBot - volTop); if (!st) { g.moveTo(X(i), y); st = true; } else g.lineTo(X(i), y); }); g.strokeStyle = col; g.lineWidth = 1; g.stroke(); };
    const subLabel = (txt, col) => { g.fillStyle = col || P.t2; g.textAlign = 'left'; g.textBaseline = 'middle'; g.fillText(txt, L, priceBot + 11); };
    const hi_ = hover != null ? Math.min(hover, n - 1) : n - 1;
    if (ind === 'vol' || ind === 'boll') { const vmax = Math.max(...bars.map((b) => b.v)); bars.forEach((b, i) => { g.fillStyle = b.c >= b.o ? P.up : P.down; const bh = (b.v / vmax) * (volBot - volTop); g.fillRect(X(i) - bw / 2, volBot - bh, bw, bh); }); subLabel(ind === 'boll' ? `BOLL(20,2) ${IND.BOLL[start + hi_] ? IND.BOLL[start + hi_].map((v) => v.toFixed(dec)).join(' / ') : ''}` : '成交量', P.t2); }
    else if (ind === 'macd') {
      const H = IND.HIST.slice(start, end), D1 = IND.DIF.slice(start, end), D2 = IND.DEA.slice(start, end); const m = Math.max(...H.map(Math.abs), ...D1.map(Math.abs), ...D2.map(Math.abs)) || 1; const zero = (volTop + volBot) / 2;
      g.strokeStyle = P.sep; g.lineWidth = .5; g.beginPath(); g.moveTo(L, zero); g.lineTo(L + pw, zero); g.stroke();
      H.forEach((v, i) => { g.fillStyle = v >= 0 ? P.up : P.down; const bh = (Math.abs(v) / m) * ((volBot - volTop) / 2); g.fillRect(X(i) - bw / 2, v >= 0 ? zero - bh : zero, bw, Math.max(1, bh)); });
      subLine(D1, P.warn, -m, m); subLine(D2, P.accent, -m, m); subLabel(`MACD(12,26,9)  DIF ${D1[hi_].toFixed(2)}  DEA ${D2[hi_].toFixed(2)}  MACD ${H[hi_].toFixed(2)}`);
    } else if (ind === 'kdj') {
      const S = IND.KDJ.slice(start, end); const all3 = S.flat(); const lo2 = Math.min(0, ...all3), hi2 = Math.max(100, ...all3);
      subLine(S.map((v) => v[0]), P.warn, lo2, hi2); subLine(S.map((v) => v[1]), P.accent, lo2, hi2); subLine(S.map((v) => v[2]), '#af52de', lo2, hi2); subLabel(`KDJ(9,3,3)  K ${S[hi_][0].toFixed(1)}  D ${S[hi_][1].toFixed(1)}  J ${S[hi_][2].toFixed(1)}`);
    } else if (ind === 'rsi') {
      const S = IND.RSI.slice(start, end); [30, 70].forEach((lv) => { const y = volBot - (lv / 100) * (volBot - volTop); g.strokeStyle = P.sep; g.lineWidth = .5; g.setLineDash([3, 3]); g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.setLineDash([]); });
      subLine(S, P.accent, 0, 100); subLabel(`RSI(14)  ${S[hi_].toFixed(1)}`);
    }
    // 总览条:整段历史里当前窗口的位置(像滚动条,可直接拖动)
    const my = h - MAPH + 2, mh = 5; g.fillStyle = P.sep; g.beginPath(); g.roundRect(L, my, pw, mh, 2.5); g.fill();
    const tx = L + (start / N) * pw, tw = Math.max(12, (V.count / N) * pw); g.fillStyle = V.off === 0 ? P.t3 : P.accent; g.beginPath(); g.roundRect(tx, my, tw, mh, 2.5); g.fill();
    ctx.mapRect = { x: L, w: pw, y: my - 4, h: mh + 8 };
    // 顶部信息条:悬停时显示该根 K 线开高低收、涨跌幅与均线值(默认可见区最后一根)
    const idx = hover != null ? Math.min(hover, n - 1) : n - 1; const b = bars[idx]; const gi = start + idx; const prevC = gi > 0 ? all[gi - 1].c : b.o; const pc = (b.c / prevC - 1) * 100;
    const ds = b.t.getFullYear() + '-' + String(b.t.getMonth() + 1).padStart(2, '0') + '-' + String(b.t.getDate()).padStart(2, '0') + (K.isMin ? ' ' + String(b.t.getHours()).padStart(2, '0') + ':' + String(b.t.getMinutes()).padStart(2, '0') : ''); g.textBaseline = 'middle'; g.textAlign = 'left'; let x = L;
    const seg = (txt, c) => { g.fillStyle = c; g.fillText(txt, x, 10); x += g.measureText(txt).width + 10; };
    seg(ds, P.t1); seg('开 ' + b.o.toFixed(dec), P.t2); seg('高 ' + b.h.toFixed(dec), P.t2); seg('低 ' + b.l.toFixed(dec), P.t2); seg('收 ' + b.c.toFixed(dec), trendColor(P, pc)); seg(TD.fmt.pct(pc), trendColor(P, pc));
    [[K.ma5, 'MA5', maCols[0]], [K.ma10, 'MA10', maCols[1]], [K.ma20, 'MA20', maCols[2]]].forEach(([a, nm, c]) => { if (a[gi] != null) seg(nm + ' ' + a[gi].toFixed(dec), c); });
    if (hover != null) { g.strokeStyle = P.t2; g.lineWidth = 0.6; g.setLineDash([3, 3]); g.beginPath(); g.moveTo(X(idx), T); g.lineTo(X(idx), volBot); const y = Y(b.c); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.setLineDash([]); g.fillStyle = P.accent; g.fillRect(L + pw + 2, y - 8, R - 4, 16); g.fillStyle = '#fff'; g.textAlign = 'left'; g.fillText(b.c.toFixed(dec), L + pw + 6, y); }
    // 跟随鼠标的悬浮窗:开高低收 / 当期涨跌幅 / 振幅 / 量额 / 均线 / 自该根收盘至今的涨跌幅
    if (hover != null) {
      const last = all[N - 1]; const per = period === 'week' ? '当周' : period === 'month' ? '当月' : K.isMin ? '本根' : '当日'; const unit = period === 'week' ? '周' : period === 'month' ? '个月' : K.isMin ? '根' : '个交易日'; const kn = { day: '日K', week: '周K', month: '月K' }[period] || period.replace('m', '') + '分K';
      const dayStr = K.isMin ? ds : ds + ' ' + WK[b.t.getDay()]; const chgv = b.c - prevC; const col = trendColor(P, chgv); const vol = b.v * 1000; const amt = vol * 100 * (b.o + b.h + b.l + b.c) / 4; const toNow = (last.c / b.c - 1) * 100; const gap = N - 1 - gi; const isStock = sym.kind === 'stock' || sym.kind === 'etf';
      const ma = (a, nm, c) => (a[gi] != null ? `<span style="color:${c}">${nm} ${a[gi].toFixed(dec)}</span>` : '');
      ctx.tip.innerHTML = `<div class="kt-h"><b>${dayStr}</b><em>${kn}</em></div>
        <div class="kt-g"><span>开盘</span><b>${b.o.toFixed(dec)}</b><span>收盘</span><b style="color:${col}">${b.c.toFixed(dec)}</b><span>最高</span><b style="color:${trendColor(P, b.h - prevC)}">${b.h.toFixed(dec)}</b><span>最低</span><b style="color:${trendColor(P, b.l - prevC)}">${b.l.toFixed(dec)}</b>
        <span>成交量</span><b>${bigNum(vol, sym.kind === 'gindex' ? '' : ' 手')}</b><span>成交额</span><b>${bigNum(amt)}</b><span>振幅</span><b>${(((b.h - b.l) / prevC) * 100).toFixed(2)}%</b>${isStock ? `<span>换手率</span><b>${(vol / (8e5 * (period === 'week' ? 0.2 : period === 'month' ? 0.05 : 1)) ).toFixed(2)}%</b>` : '<span>前收</span><b>' + prevC.toFixed(dec) + '</b>'}</div>
        <div class="kt-r"><span>${per}涨跌</span><b style="color:${col}">${TD.fmt.chg(chgv, dec)}  ${TD.fmt.pct(pc)}</b></div>
        <div class="kt-r"><span>至今涨跌</span><b style="color:${trendColor(P, toNow)}">${gap ? TD.fmt.pct(toNow) : '—'}</b>${gap ? `<small>${gap.toLocaleString()} ${unit}</small>` : '<small>最新一根</small>'}</div>
        <div class="kt-m">${ma(K.ma5, 'MA5', maCols[0])} ${ma(K.ma10, 'MA10', maCols[1])} ${ma(K.ma20, 'MA20', maCols[2])}</div>`;
      placeTip(ctx, w, h);
    } else ctx.tip.style.display = 'none';
    const f2 = (d) => String(d.getFullYear()).slice(2) + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
    const info = host.parentElement.querySelector('[data-kinfo]'); if (info) info.textContent = `${f2(bars[0].t)} ~ ${f2(bars[n - 1].t)} · ${n.toLocaleString()}/${N.toLocaleString()}${V.off ? ` · 距最新 ${V.off.toLocaleString()}` : ''}`;
    host.classList.toggle('pannable', true);
  }

  /* ---------- 挂载:扫描 [data-chart] ---------- */
  TD.mountCharts = (root) => {
    TD.$$('.chart[data-chart]', root).forEach((host) => {
      if (host._mounted) return; host._mounted = true; const kind = host.dataset.chart; const ctx = setupCanvas(host); let hover = null;
      const draw = () => (kind === 'kline' ? drawKline : kind === 'minute5' ? drawMinute5 : drawMinute)(host, ctx, hover);
      new ResizeObserver(draw).observe(host); draw();
      const kv = () => kvOf(host.dataset.sym, host.dataset.period); const kn = () => TD.klData(host.dataset.sym, host.dataset.period).bars.length;
      // 把 K 线交互后的状态同步回头部按钮(可用 / 禁用),不整页重绘,避免拖动中打断
      const syncCtl = () => { const el = host.parentElement.querySelector('.kctl'); if (el) { const t = document.createElement('div'); t.innerHTML = TD.klCtlHtml(host.dataset.sym, host.dataset.period); el.replaceWith(t.firstElementChild); } };
      let drag = null;
      ctx.cv.addEventListener('pointerdown', (e) => {
        if (kind !== 'kline') return; const r = ctx.cv.getBoundingClientRect(); const v = kv(); const m = ctx.mapRect; const inMap = m && e.clientY - r.top >= m.y;
        drag = { x: e.clientX, off: v.off, map: inMap }; host.classList.add('panning'); ctx.cv.setPointerCapture(e.pointerId);
      });
      ctx.cv.addEventListener('pointermove', (e) => {
        const r = ctx.cv.getBoundingClientRect(); const x = e.clientX - r.left; ctx.mx = x; ctx.my = e.clientY - r.top;
        if (kind === 'kline') {
          const v = kv(); const N = kn(); const L = 8, R = 58; const pw = r.width - L - R;
          if (drag) { const dx = e.clientX - drag.x; v.off = drag.map ? drag.off - (dx / pw) * N : drag.off + (dx / pw) * v.count; kclamp(v, N); hover = null; draw(); return; }
          const idx = Math.floor(((x - L) / pw) * v.count); hover = Math.max(0, Math.min(v.count - 1, idx));
        } else if (kind === 'minute5') { const total = TD.series5(host.dataset.sym).length * 48; const L = 54, R = 54; const idx = Math.round(((x - L) / (r.width - L - R)) * (total - 1)); hover = idx < 0 || idx >= total ? null : idx; }
        else { const se = TD.series(host.dataset.sym); const L = 54, R = 54; ctx.hA = null; hover = null; const aw = ctx.aw || 0;
          if (aw && x >= L && x < L + aw) ctx.hA = Math.max(0, Math.min(10, Math.round(((x - L - 2) / (aw - 4)) * 10)));
          else { const idx = Math.round(((x - L - aw) / (r.width - L - R - aw)) * (se.n - 1)); hover = idx < 0 || idx >= se.filled ? null : idx; } }
        draw();
      });
      const endDrag = () => { if (!drag) return; drag = null; host.classList.remove('panning'); syncCtl(); };
      ctx.cv.addEventListener('pointerup', endDrag); ctx.cv.addEventListener('pointercancel', endDrag);
      ctx.cv.addEventListener('mouseleave', () => { hover = null; ctx.hA = null; draw(); });
      if (kind === 'kline') {
        ctx.cv.addEventListener('wheel', (e) => {
          const v = kv(); const N = kn(); const zoom = e.metaKey || e.ctrlKey;
          if (!zoom && Math.abs(e.deltaX) <= Math.abs(e.deltaY) && !e.shiftKey) return; // 纵向滚动照常滚动页面
          e.preventDefault();
          if (zoom) { const f = Math.exp(e.deltaY * 0.0025); v.count *= f; } else { const d = e.shiftKey && !e.deltaX ? e.deltaY : e.deltaX; v.off -= (d / (ctx.cv.clientWidth - 66)) * v.count; }
          kclamp(v, N); draw(); syncCtl();
        }, { passive: false });
        ctx.cv.addEventListener('dblclick', () => { const v = kv(); v.off = 0; v.count = 90; draw(); syncCtl(); });
      }
    });
  };
})();
