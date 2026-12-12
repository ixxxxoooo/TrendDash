/* ==========================================================
   main.js — 路由、导航、顶栏、整页重绘(保留焦点/滚动)、
   窗口拖动、菜单栏轮播、行情模拟启动
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const ST = () => TD.state;
  const GROUPS = ['总览', '待确认', '设计规范', '原型页面', '交互规格', 'MyGO 开发'];

  /* ---------- 顶栏:外观 / 涨跌配色 / 摸鱼 / 行情模拟 ---------- */
  function topHtml() {
    const s = ST();
    const seg = (k, opts) => `<span class="seg">${opts.map(([v, t]) => `<button class="${TD.get(k) === v ? 'on' : ''}" data-act="set" data-k="${k}" data-v="${v}">${t}</button>`).join('')}</span>`;
    return `<span class="grp">外观 ${seg('theme', [['system', '跟随系统'], ['light', '浅色'], ['dark', '深色']])}</span>
      <span class="grp">涨跌 ${seg('redUp', [['true', '红涨绿跌'], ['false', '绿涨红跌']].map(([v, t]) => [v === 'true', t]))}</span>
      <span class="grp">摸鱼 ${seg('stealth', [[false, '关'], [true, '开']])}</span>
      <span class="grp">行情模拟 ${seg('live', [[true, '运行'], [false, '暂停']])}</span>
      <button class="btn sm plain" data-act="resetProto" title="清除本地保存的设置与自选改动">重置原型</button>`;
  }
  TD.actions.resetProto = () => TD.reset();

  /* ---------- 左侧导航 ---------- */
  function navHtml() {
    const cur = ST().page;
    return GROUPS.map((g) => {
      const items = TD.nav.filter((p) => p.group === g);
      if (!items.length) return '';
      return `<h6>${g}</h6>` + items.map((p) => `<a class="${p.id === cur ? 'on' : ''}" data-act="nav" data-arg="${p.id}">${TD.esc(p.title)}</a>`).join('');
    }).join('');
  }
  TD.actions.nav = (el) => { ST().settings = false; TD.go(el.dataset.arg); };

  /* ---------- 渲染:记录并恢复 滚动 / 焦点 ---------- */
  function snapshot() {
    const page = TD.$('#page'); const snap = { y: window.scrollY, inner: [], focus: null };
    TD.$$('*', page).forEach((el, i) => { if (el.scrollTop > 0 || el.scrollLeft > 0) snap.inner.push([i, el.scrollTop, el.scrollLeft]); });
    const a = document.activeElement;
    if (a && page.contains(a) && (a.dataset.bind || a.id)) {
      snap.focus = { sel: a.dataset.bind ? `[data-bind="${a.dataset.bind}"]` : `#${a.id}`, s: a.selectionStart, e: a.selectionEnd };
    }
    return snap;
  }
  function restore(snap) {
    const page = TD.$('#page'); const all = TD.$$('*', page);
    snap.inner.forEach(([i, t, l]) => { if (all[i]) { all[i].scrollTop = t; all[i].scrollLeft = l; } });
    window.scrollTo(0, snap.y);
    if (snap.focus) {
      const el = TD.$(snap.focus.sel, page);
      if (el) { el.focus({ preventScroll: true }); try { if (snap.focus.s != null) el.setSelectionRange(snap.focus.s, snap.focus.e); } catch (e) { /* 忽略 */ } }
    }
  }

  let first = true;
  TD._render = (keepScroll = true) => {
    if (TD.navTrack) TD.navTrack();
    const page = TD.pages[ST().page] || TD.pages.overview;
    const snap = keepScroll && !first ? snapshot() : null;
    TD.applyBody();
    TD.$('#topCtrl').innerHTML = topHtml();
    TD.$('#nav').innerHTML = navHtml();
    const root = TD.$('#page');
    root.innerHTML = `<h1>${page.h1 || page.title}</h1><p class="lead">${page.lead || ''}</p>${page.render()}`;
    if (TD.mountCharts) TD.mountCharts(root);
    if (page.mount) page.mount(root);
    if (snap) restore(snap);
    TD.refreshSti && TD.refreshSti();
    TD.paintQuotes && TD.paintQuotes();
    first = false;
  };

  /* ---------- 路由(hash:#/页面id,便于分享与刷新保留) ---------- */
  TD.go = (id) => {
    if (!TD.pages[id]) id = 'overview';
    const changed = ST().page !== id;
    ST().page = id;
    if (location.hash !== '#/' + id) history.replaceState(null, '', '#/' + id);
    const p = TD.pages[id]; if (changed && p.enter) p.enter();
    TD.closeMenu();
    TD._render(!changed);
    if (changed) window.scrollTo(0, 0);
  };
  window.addEventListener('hashchange', () => { const id = location.hash.replace(/^#\//, ''); if (id && id !== ST().page) TD.go(id); });

  /* ---------- 窗口拖动([data-movable],仅限手柄区域) ---------- */
  (function drag() {
    let cur = null;
    document.addEventListener('pointerdown', (e) => {
      const host = e.target.closest('[data-movable]'); if (!host) return;
      if (e.target.closest('button, input, a, select, [data-act]')) return;
      const hd = host.dataset.handle; if (hd && !e.target.closest(hd)) return;
      cur = { host, x: e.clientX, y: e.clientY, l: host.offsetLeft, t: host.offsetTop };
      host.classList.add('dragging'); host.setPointerCapture && host.setPointerCapture(e.pointerId); e.preventDefault();
    });
    document.addEventListener('pointermove', (e) => {
      if (!cur) return;
      cur.host.style.left = Math.max(0, cur.l + e.clientX - cur.x) + 'px';
      cur.host.style.top = Math.max(0, cur.t + e.clientY - cur.y) + 'px';
    });
    const end = () => {
      if (!cur) return;
      const h = cur.host; h.classList.remove('dragging');
      const s = ST(); s.movePos = s.movePos || {}; s.movePos[h.dataset.movable] = [h.offsetLeft, h.offsetTop];
      cur = null;
    };
    document.addEventListener('pointerup', end); document.addEventListener('pointercancel', end);
  })();

  /* ---------- 菜单栏多只固定:每 5 秒轮播 ---------- */
  setInterval(() => { const s = ST(); if (s.prefs.trayContent === 'rotate' && s.prefs.pinned.length > 1) { s.menuIdx++; TD.refreshSti && TD.refreshSti(); } }, 5000);

  /* ---------- 启动 ---------- */
  const start = location.hash.replace(/^#\//, '');
  if (start && TD.pages[start]) ST().page = start;
  else if (!TD.pages[ST().page]) ST().page = 'overview';
  const p0 = TD.pages[ST().page]; if (p0.enter) p0.enter();
  TD._render(false);
  TD.restartTicker();
})();
