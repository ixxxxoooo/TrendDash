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

  /* ---------- K 线图 ----------
     视图状态 = { off: 右侧被隐藏的根数(0 = 贴着最新), count: 一屏显示几根 };
     历史共 600 根:拖动 / 横向滚动向前翻看,⌘+滚轮 / 双指捏合 / ± 按钮缩放,双击或「回到最新」复位。
     均线用完整历史计算,翻到哪里都连续;纵轴只按当前可见的根数自适应。 */
  const KV = (TD.klView = TD.klView || {});
  const kvOf = (id, period) => KV[id + period] || (KV[id + period] = { off: 0, count: 90 });
  const KMIN = 20, KMAX = 300;
  const kclamp = (v, n) => { v.count = Math.max(KMIN, Math.min(Math.min(KMAX, n), Math.round(v.count))); v.off = Math.max(0, Math.min(n - v.count, Math.round(v.off))); };
  TD.klCtlHtml = (id, period) => {
    const v = kvOf(id, period); const n = TD.kline(id, period).bars.length; kclamp(v, n);
    return `<span class="kctl"><button class="ibtn tip" data-tip="缩小(显示更多根)" data-act="klZoom" data-arg="${id}|${period}|1.4" ${v.count >= Math.min(KMAX, n) ? 'disabled' : ''}>${TD.icon('minus')}</button><button class="ibtn tip" data-tip="放大(显示更少根)" data-act="klZoom" data-arg="${id}|${period}|0.7" ${v.count <= KMIN ? 'disabled' : ''}>${TD.icon('plus')}</button>
      <button class="chip" data-act="klLatest" data-arg="${id}|${period}" ${v.off === 0 && v.count === 90 ? 'disabled style="opacity:.4;cursor:default"' : ''}>回到最新</button></span><span class="kinfo" data-kinfo></span>`;
  };
  TD.actions.klZoom = (el) => { const [id, period, f] = el.dataset.arg.split('|'); const v = kvOf(id, period); const n = TD.kline(id, period).bars.length; v.count *= Number(f); kclamp(v, n); TD.render(); };
  TD.actions.klLatest = (el) => { const [id, period] = el.dataset.arg.split('|'); const v = kvOf(id, period); v.off = 0; v.count = 90; TD.render(); };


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
    const sym = TD.symbols[id], dec = sym.dec; const K = TD.kline(id, period); const all = K.bars; const N = all.length;
    const V = kvOf(id, period); kclamp(V, N); const end = N - V.off, start = end - V.count; const bars = all.slice(start, end); const n = bars.length;
    const L = 8, R = 58, T = 26, MAPH = 10, priceBot = Math.round((h - MAPH) * 0.72), volTop = priceBot + 22, volBot = h - MAPH - 6; const pw = w - L - R; g.clearRect(0, 0, w, h); g.font = FONT;
    const mas = [K.ma5, K.ma10, K.ma20].map((a) => a.slice(start, end));
    const ind = TD.state.prefs.kInd || 'vol'; const IND = TD.indicators(all); const bollS = ind === 'boll' ? IND.BOLL.slice(start, end).filter(Boolean).flat() : [];
    const vals = [...bars.map((b) => b.h), ...bars.map((b) => b.l), ...mas.flat().filter((v) => v != null), ...bollS];
    const hi0 = Math.max(...vals), lo0 = Math.min(...vals); const pad = (hi0 - lo0) * 0.06; const hi = hi0 + pad, lo = lo0 - pad;
    const step = pw / n; const X = (i) => L + step * (i + 0.5); const Y = (p) => T + (1 - (p - lo) / (hi - lo)) * (priceBot - T);
    g.strokeStyle = P.sep; g.lineWidth = 0.5; g.setLineDash([3, 3]); g.textBaseline = 'middle';
    for (let k = 0; k <= 4; k++) { const y = T + ((priceBot - T) * k) / 4; g.beginPath(); g.moveTo(L, y); g.lineTo(L + pw, y); g.stroke(); g.fillStyle = P.t2; g.textAlign = 'left'; g.fillText((hi - ((hi - lo) * k) / 4).toFixed(dec), L + pw + 6, y); }
    g.setLineDash([]);
    // 横轴:日 K 标月份、周 K 标月份、月 K 标年份;只在换月 / 换年处画一次,过密时自动稀疏
    g.fillStyle = P.t3; g.textBaseline = 'top'; g.textAlign = 'center'; let last = -1, lastX = -99;
    bars.forEach((b, i) => {
      const key = K.isMin ? b.t.getMonth() * 31 + b.t.getDate() : period === 'month' ? b.t.getFullYear() : b.t.getFullYear() * 12 + b.t.getMonth();
      if (key !== last) {
        if (last !== -1 && X(i) - lastX > 34 && i > 1 && i < n - 1) { g.fillText(K.isMin ? String(b.t.getMonth() + 1).padStart(2, '0') + '-' + String(b.t.getDate()).padStart(2, '0') : period === 'month' ? b.t.getFullYear() + '' : (b.t.getMonth() === 0 ? b.t.getFullYear() + '' : b.t.getMonth() + 1 + '月'), X(i), priceBot + 4); lastX = X(i); }
        last = key;
      }
    });
    const bw = Math.max(1.5, Math.min(14, step * 0.68));
    bars.forEach((b, i) => {
      const up = b.c >= b.o; const c = up ? P.up : P.down; g.strokeStyle = c; g.fillStyle = c; g.lineWidth = 1;
      g.beginPath(); g.moveTo(X(i), Y(b.h)); g.lineTo(X(i), Y(b.l)); g.stroke(); const y1 = Y(Math.max(b.o, b.c)), y2 = Y(Math.min(b.o, b.c)); g.fillRect(X(i) - bw / 2, y1, bw, Math.max(1, y2 - y1));
    });
    const maCols = [P.warn, P.accent, '#af52de'];
    mas.forEach((arr, k) => { g.beginPath(); let s = false; arr.forEach((v, i) => { if (v == null) return; if (!s) { g.moveTo(X(i), Y(v)); s = true; } else g.lineTo(X(i), Y(v)); }); g.strokeStyle = maCols[k]; g.lineWidth = 1; g.stroke(); });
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
    ctx.tip.style.display = 'none';
    const f2 = (d) => String(d.getFullYear()).slice(2) + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
    const info = host.parentElement.querySelector('[data-kinfo]'); if (info) info.textContent = `${f2(bars[0].t)} ~ ${f2(bars[n - 1].t)} · ${n}/${N}${V.off ? ` · 距最新 ${V.off}` : ''}`;
    host.classList.toggle('pannable', true);
  }

  /* ---------- 挂载:扫描 [data-chart] ---------- */
  TD.mountCharts = (root) => {
    TD.$$('.chart[data-chart]', root).forEach((host) => {
      if (host._mounted) return; host._mounted = true; const kind = host.dataset.chart; const ctx = setupCanvas(host); let hover = null;
      const draw = () => (kind === 'kline' ? drawKline : drawMinute)(host, ctx, hover);
      new ResizeObserver(draw).observe(host); draw();
      const kv = () => kvOf(host.dataset.sym, host.dataset.period); const kn = () => TD.kline(host.dataset.sym, host.dataset.period).bars.length;
      // 把 K 线交互后的状态同步回头部按钮(可用 / 禁用),不整页重绘,避免拖动中打断
      const syncCtl = () => { const el = host.parentElement.querySelector('.kctl'); if (el) { const t = document.createElement('div'); t.innerHTML = TD.klCtlHtml(host.dataset.sym, host.dataset.period); el.replaceWith(t.firstElementChild); } };
      let drag = null;
      ctx.cv.addEventListener('pointerdown', (e) => {
        if (kind !== 'kline') return; const r = ctx.cv.getBoundingClientRect(); const v = kv(); const m = ctx.mapRect; const inMap = m && e.clientY - r.top >= m.y;
        drag = { x: e.clientX, off: v.off, map: inMap }; host.classList.add('panning'); ctx.cv.setPointerCapture(e.pointerId);
      });
      ctx.cv.addEventListener('pointermove', (e) => {
        const r = ctx.cv.getBoundingClientRect(); const x = e.clientX - r.left;
        if (kind === 'kline') {
          const v = kv(); const N = kn(); const L = 8, R = 58; const pw = r.width - L - R;
          if (drag) { const dx = e.clientX - drag.x; v.off = drag.map ? drag.off - (dx / pw) * N : drag.off + (dx / pw) * v.count; kclamp(v, N); hover = null; draw(); return; }
          const idx = Math.floor(((x - L) / pw) * v.count); hover = Math.max(0, Math.min(v.count - 1, idx));
        } else { const se = TD.series(host.dataset.sym); const L = 54, R = 54; const idx = Math.round(((x - L) / (r.width - L - R)) * (se.n - 1)); hover = idx < 0 || idx >= se.filled ? null : idx; }
        draw();
      });
      const endDrag = () => { if (!drag) return; drag = null; host.classList.remove('panning'); syncCtl(); };
      ctx.cv.addEventListener('pointerup', endDrag); ctx.cv.addEventListener('pointercancel', endDrag);
      ctx.cv.addEventListener('mouseleave', () => { hover = null; draw(); });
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
