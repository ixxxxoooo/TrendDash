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

  /* ---------- 分时图 ---------- */
  function drawMinute(host, ctx, hover) {
    const { g, w, h } = fit(ctx.cv, host); const P = palette(); const id = host.dataset.sym;
    const sym = TD.symbols[id], q = TD.q[id], se = TD.series(id); const prev = q.prev, dec = sym.dec;
    const L = 54, R = 54, T = 8, priceH = Math.round(h * 0.70), volTop = priceH + 30, volBot = h - 4;
    const pw = w - L - R; g.clearRect(0, 0, w, h); g.font = FONT; g.textBaseline = 'middle';
    const dev = Math.max(Math.abs(se.high - prev), Math.abs(se.low - prev), prev * 0.002) * 1.1; const lo = prev - dev, hi = prev + dev;
    const X = (i) => L + (i / (se.n - 1)) * pw; const Y = (p) => T + (1 - (p - lo) / (hi - lo)) * (priceH - T);

    // 网格:5 条横线 + 时段竖线
    g.strokeStyle = P.sep; g.lineWidth = 0.5; g.setLineDash([3, 3]);
    for (let k = 0; k <= 4; k++) { const y = T + ((priceH - T) * k) / 4; g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); }
    se.ax.ticks.forEach(([i]) => { g.beginPath(); g.moveTo(X(i), T); g.lineTo(X(i), priceH); g.stroke(); });
    g.setLineDash([]);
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
    g.fillStyle = P.t3; g.textBaseline = 'top'; se.ax.ticks.forEach(([i, t], k) => { g.textAlign = k === 0 ? 'left' : k === se.ax.ticks.length - 1 ? 'right' : 'center'; g.fillText(t, X(i), priceH + 6); });
    // 成交量柱
    const vmax = Math.max(...se.vol); const bw = Math.max(1, pw / se.n * 0.8); g.textBaseline = 'middle';
    for (let i = 0; i < n; i++) { const up = i === 0 ? se.pts[0] >= prev : se.pts[i] >= se.pts[i - 1]; g.fillStyle = up ? P.up : P.down; const bh = (se.vol[i] / vmax) * (volBot - volTop); g.fillRect(X(i) - bw / 2, volBot - bh, bw, bh); }
    g.fillStyle = P.t3; g.textAlign = 'left'; g.textBaseline = 'top'; g.fillText(Math.round(vmax * 4) + (sym.kind === 'stock' || sym.kind === 'etf' ? ' 手' : ''), 4, volTop);

    // 十字光标
    if (hover != null && hover < n) {
      const x = X(hover), y = Y(se.pts[hover]); g.strokeStyle = P.t2; g.lineWidth = 0.6; g.setLineDash([3, 3]);
      g.beginPath(); g.moveTo(x, T); g.lineTo(x, volBot); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.setLineDash([]);
      g.fillStyle = col; g.beginPath(); g.arc(x, y, 3.5, 0, 7); g.fill(); g.strokeStyle = P.win; g.lineWidth = 1.5; g.stroke();
      const p = se.pts[hover]; const chg = p - prev; const t = ctx.tip; const c = trendColor(P, chg);
      t.style.display = 'block'; t.innerHTML = `<b>${TD.timeAt(se.ax, hover)}</b><br>价格 <b style="color:${c}">${p.toFixed(dec)}</b>  <span style="color:${c}">${TD.fmt.pct((p / prev - 1) * 100)}</span><br>均价 <span style="color:${P.warn}">${se.avg[hover].toFixed(dec)}</span><br>成交 ${Math.round(se.vol[hover])}`;
      t.style.left = (x > w / 2 ? x - t.offsetWidth - 14 : x + 14) + 'px'; t.style.top = '12px';
    } else ctx.tip.style.display = 'none';
  }

  /* ---------- K 线图 ---------- */
  function drawKline(host, ctx, hover) {
    const { g, w, h } = fit(ctx.cv, host); const P = palette(); const id = host.dataset.sym; const period = host.dataset.period;
    const sym = TD.symbols[id], dec = sym.dec; const K = TD.kline(id, period); const bars = K.bars; const n = bars.length;
    const L = 8, R = 58, T = 26, priceBot = Math.round(h * 0.72), volTop = priceBot + 22, volBot = h - 4; const pw = w - L - R; g.clearRect(0, 0, w, h); g.font = FONT;
    const hi0 = Math.max(...bars.map((b) => b.h)), lo0 = Math.min(...bars.map((b) => b.l)); const pad = (hi0 - lo0) * 0.06; const hi = hi0 + pad, lo = lo0 - pad;
    const step = pw / n; const X = (i) => L + step * (i + 0.5); const Y = (p) => T + (1 - (p - lo) / (hi - lo)) * (priceBot - T);
    g.strokeStyle = P.sep; g.lineWidth = 0.5; g.setLineDash([3, 3]); g.textBaseline = 'middle';
    for (let k = 0; k <= 4; k++) { const y = T + ((priceBot - T) * k) / 4; g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.fillStyle = P.t2; g.textAlign = 'left'; g.fillText((hi - ((hi - lo) * k) / 4).toFixed(dec), L + pw + 6, y); }
    g.setLineDash([]);
    // 月份分隔标签
    g.fillStyle = P.t3; g.textBaseline = 'top'; g.textAlign = 'center'; let lastM = -1;
    bars.forEach((b, i) => { const m = b.t.getMonth(); if (m !== lastM && i % 1 === 0) { if (lastM !== -1 && i > 4 && i < n - 4) { g.fillText(period === 'month' ? b.t.getFullYear() + '' : (m + 1) + '月', X(i), priceBot + 4); } lastM = m; } });
    // 蜡烛
    bars.forEach((b, i) => {
      const up = b.c >= b.o; const c = up ? P.up : P.down; g.strokeStyle = c; g.fillStyle = c; g.lineWidth = 1;
      g.beginPath(); g.moveTo(X(i), Y(b.h)); g.lineTo(X(i), Y(b.l)); g.stroke(); const bw = Math.max(1.5, step * 0.68); const y1 = Y(Math.max(b.o, b.c)), y2 = Y(Math.min(b.o, b.c)); g.fillRect(X(i) - bw / 2, y1, bw, Math.max(1, y2 - y1));
    });
    // 均线 MA5/10/20
    const maCols = [P.warn, P.accent, '#af52de'];
    [K.ma5, K.ma10, K.ma20].forEach((arr, k) => { g.beginPath(); let s = false; arr.forEach((v, i) => { if (v == null) return; if (!s) { g.moveTo(X(i), Y(v)); s = true; } else g.lineTo(X(i), Y(v)); }); g.strokeStyle = maCols[k]; g.lineWidth = 1; g.stroke(); });
    // 成交量
    const vmax = Math.max(...bars.map((b) => b.v)); bars.forEach((b, i) => { g.fillStyle = b.c >= b.o ? P.up : P.down; const bh = (b.v / vmax) * (volBot - volTop); const bw = Math.max(1.5, step * 0.68); g.fillRect(X(i) - bw / 2, volBot - bh, bw, bh); });
    // 顶部信息条:悬停时显示该根 K 线开高低收、涨跌幅与均线值(默认末根)
    const idx = hover != null ? hover : n - 1; const b = bars[idx]; const prevC = idx > 0 ? bars[idx - 1].c : b.o; const pc = (b.c / prevC - 1) * 100;
    const ds = b.t.getFullYear() + '-' + String(b.t.getMonth() + 1).padStart(2, '0') + '-' + String(b.t.getDate()).padStart(2, '0'); g.textBaseline = 'middle'; g.textAlign = 'left'; let x = L;
    const seg = (txt, c) => { g.fillStyle = c; g.fillText(txt, x, 10); x += g.measureText(txt).width + 10; };
    seg(ds, P.t1); seg('开 ' + b.o.toFixed(dec), P.t2); seg('高 ' + b.h.toFixed(dec), P.t2); seg('低 ' + b.l.toFixed(dec), P.t2); seg('收 ' + b.c.toFixed(dec), trendColor(P, pc)); seg(TD.fmt.pct(pc), trendColor(P, pc));
    [[K.ma5, 'MA5', maCols[0]], [K.ma10, 'MA10', maCols[1]], [K.ma20, 'MA20', maCols[2]]].forEach(([a, nm, c]) => { if (a[idx] != null) seg(nm + ' ' + a[idx].toFixed(dec), c); });
    if (hover != null) { g.strokeStyle = P.t2; g.lineWidth = 0.6; g.setLineDash([3, 3]); g.beginPath(); g.moveTo(X(idx), T); g.lineTo(X(idx), volBot); const y = Y(b.c); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.setLineDash([]); g.fillStyle = P.accent; g.fillRect(L + pw + 2, y - 8, R - 4, 16); g.fillStyle = '#fff'; g.textAlign = 'left'; g.fillText(b.c.toFixed(dec), L + pw + 6, y); }
    ctx.tip.style.display = 'none';
  }

  /* ---------- 挂载:扫描 [data-chart] ---------- */
  TD.mountCharts = (root) => {
    TD.$$('.chart[data-chart]', root).forEach((host) => {
      if (host._mounted) return; host._mounted = true; const kind = host.dataset.chart; const ctx = setupCanvas(host); let hover = null;
      const draw = () => (kind === 'kline' ? drawKline : drawMinute)(host, ctx, hover);
      new ResizeObserver(draw).observe(host); draw();
      ctx.cv.addEventListener('mousemove', (e) => {
        const r = ctx.cv.getBoundingClientRect(); const x = e.clientX - r.left;
        if (kind === 'kline') { const n = TD.kline(host.dataset.sym, host.dataset.period).bars.length; const L = 8, R = 58; const idx = Math.floor(((x - L) / (r.width - L - R)) * n); hover = Math.max(0, Math.min(n - 1, idx)); }
        else { const se = TD.series(host.dataset.sym); const L = 54, R = 54; const idx = Math.round(((x - L) / (r.width - L - R)) * (se.n - 1)); hover = idx < 0 || idx >= se.filled ? null : idx; }
        draw();
      });
      ctx.cv.addEventListener('mouseleave', () => { hover = null; draw(); });
    });
  };
})();
