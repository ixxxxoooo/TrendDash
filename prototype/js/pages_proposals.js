/* ==========================================================
   pages_proposals.js — 待用户确认的设计方案:
   1) 主窗口「分类 → 标的」布局方案(三选一)
   2) 功能缺口清单(逐项 要做 / 不做 / 再想想)
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon; const ST = () => TD.state; const tbl = TD.tbl; const sec = TD.sec;
  const G = '待确认';

  /* ================= 一、分类栏:可收起 / 可切换样式 ================= */
  TD.reg({
    id: 'layouts', group: G, title: '① 主窗口分类栏(已确认)', h1: '主窗口:三栏 + 可收起 / 可切换样式的分类栏',
    lead: '已确认默认三栏(分类 | 标的 | 详情)。分类栏不做死:有 4 种呈现(三栏 / 窄轨道 / 分类条 / 仅标题下拉),「展开时样式」与「收起后样式」独立可选;工具栏一键收起 / 展开。下方可直接操作体验。',
    enter() { ST().settings = false; },
    render() {
      const p = ST().prefs; const es = TD.effStyle();
      const names = { full: '三栏(完整分类栏)', rail: '窄轨道', chips: '分类条(胶囊)', hidden: '仅标题下拉' };
      return `<div class="row wrap" style="gap:14px;margin-bottom:10px"><span class="muted">展开时样式</span>${TD.seg('prefs.catStyle', TD.catStyles)}<span class="muted">收起后显示为</span>${TD.seg('prefs.catCollapsedStyle', [['rail', '窄轨道'], ['chips', '分类条'], ['hidden', '仅标题下拉']])}
        <button class="btn sm ${p.catCollapsed ? 'primary' : ''}" data-act="toggle" data-k="prefs.catCollapsed">${p.catCollapsed ? '已收起 · 点此展开' : '点此收起分类栏'}</button></div>
        <div class="row wrap" style="gap:14px;margin-bottom:12px"><span class="muted">分类汇总</span>${TD.seg('prefs.catSummary', [['full', '涨跌家数 + 平均涨幅'], ['avg', '仅平均涨幅'], ['none', '不显示']])}<span class="muted">智能分类</span>${TD.seg('prefs.smartCats', [[true, '显示'], [false, '隐藏']])}<span class="muted">当前呈现:<b>${names[es]}</b></span></div>
        ${TD.mainWindow({ height: 640 })}
        ${sec('四种呈现与适用场景', '', tbl(['呈现', '宽度', '分类汇总', '适合'], [
          ['三栏(默认)', '168 + 248', '涨跌家数 + 平均涨幅(可选仅平均 / 不显示)', '大窗口;分类和标的同时稳定可见'],
          ['窄轨道', '72 + 248', '仅平均涨幅(小字)', '想把宽度让给图表;作为「收起」的默认样式'],
          ['分类条', '272(单栏)', '胶囊内显示平均涨幅', '与 Popover 一致;分类不多时最省空间'],
          ['仅标题下拉', '248(单栏)', '列表标题下方一行小字', '极致收起;点标题弹出分类菜单'],
        ]))}
        ${sec('通用化规则(不做死)', '', tbl(['#', '规则'], [
          ['1', '「展开时样式」「收起后样式」「汇总信息」「智能分类」都是偏好项,同时出现在 设置 → 主窗口 与工具栏「样式」按钮里,两处同步。'],
          ['2', '收起 = 把「当前样式」切换为「收起后样式」;再点展开恢复。状态与选择都被记住(含窗口重启)。'],
          ['3', '涨跌家数只在三栏样式显示(窄样式放不下);其它样式只显示平均涨幅;也可全部关闭。'],
          ['4', '窗口宽度 < 980pt 时自动按「收起」处理(不修改偏好),放宽后自动恢复。'],
          ['5', '所有样式共用同一套数据与交互:点分类、拖标的到分类、右键分类、排序、过滤范围、⌘1–9、↑↓,行为完全一致。'],
          ['6', '智能分类:已固定 / 涨幅榜 Top10 / 跌幅榜 Top10 / 最近查看(最近 10 个);只读,拖拽与排序不可用(榜单固定按涨跌幅排)。'],
          ['7', '排序:自定义(可拖拽)· 涨幅 高→低 / 低→高 · 名称 · 代码;设置里可改默认排序。'],
          ['8', '实现上用一个「分类栏呈现」枚举驱动同一个 SwiftUI 式声明:Full / Rail / Chips / TitleMenu,新增样式只需加一个枚举值。'],
        ]))}
        ${tipsBox()}`;
    },
  });
  const tipsBox = () => `<div class="card" style="margin-top:12px"><b>试一试</b><ul style="margin:8px 0 0;padding-left:18px;line-height:1.9"><li>点工具栏左侧「侧栏」按钮收起 / 展开,再点旁边的「样式」按钮切换各种呈现</li><li>点「智能分类」里的涨幅榜 / 最近查看;点标的后再去「最近查看」看看</li><li>点列表头的排序按钮;点「+」→「批量添加…」粘贴代码</li><li>键盘(原型里用 Ctrl 代替 ⌘):<code class="k">Ctrl+1…9</code> 切分类,<code class="k">↑ ↓</code> 切标的,<code class="k">/</code> 聚焦过滤,空格加入悬浮窗</li></ul></div>`;

  /* ================= 二、功能缺口清单 ================= */
  const mini = {
    sort: () => `<div class="row" style="gap:6px;font-size:12px"><span class="chip on" style="display:inline-flex">涨幅 高→低</span><span class="chip" style="display:inline-flex">名称</span><span class="chip" style="display:inline-flex">代码</span><span class="muted">… 已在布局方案中设计</span></div>`,
    alert: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:2"><div class="row" style="gap:8px">${I('bolt', 13)}<b>贵州茅台</b><span class="muted">价格 ≥ 1,600.00</span><span class="tag">已开启</span></div><div class="row" style="gap:8px">${I('bolt', 13)}<b>上证指数</b><span class="muted">日涨跌幅 ≤ −2%</span><span class="tag">已开启</span></div><div class="muted">触发后:系统通知 + 菜单栏图标闪烁一次;同一规则当日只提醒一次</div></div>`,
    kperiod: () => `<div style="display:flex;flex-direction:column;gap:8px"><div class="seg"><button>分时</button><button>五日</button><button>1分</button><button>5分</button><button>15分</button><button>30分</button><button>60分</button><button class="on">日K</button><button>周K</button><button>月K</button></div><div class="seg"><button class="on">成交量</button><button>MACD</button><button>KDJ</button><button>RSI</button><button>BOLL</button></div><span class="muted" style="font-size:11.5px">主图叠加 MA5/10/20/60;副图可选一个指标;复权方式:不复权 / 前复权(A 股)</span></div>`,
    hold: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.9"><div class="row" style="gap:14px"><span>持仓 <b class="num">1,000</b> 股</span><span>成本 <b class="num">1,520.00</b></span><span>浮动盈亏 <b class="num up">+3,210.00 (+2.11%)</b></span></div><div class="muted">分类头可显示「今日盈亏 / 总盈亏」;只存本机,不联网,可一键隐藏金额</div></div>`,
    summary: () => `<div class="card" style="padding:8px 12px;font-size:12px"><div class="row" style="gap:10px"><b>ETF</b><span class="muted">12 个</span><span class="up">↑ 7</span><span class="down">↓ 4</span><span class="muted">— 1</span><span class="muted">均值</span><b class="num up">+0.84%</b></div><div style="display:flex;height:5px;border-radius:3px;overflow:hidden;margin-top:6px"><i style="flex:7;background:var(--up)"></i><i style="flex:1;background:var(--t3)"></i><i style="flex:4;background:var(--down)"></i></div></div>`,
    smart: () => `<div class="row wrap" style="gap:6px;font-size:12px"><span class="chip" style="display:inline-flex">${I('star', 12)} 已固定</span><span class="chip" style="display:inline-flex">${I('bolt', 12)} 涨幅榜 Top 10</span><span class="chip" style="display:inline-flex">${I('bolt', 12)} 跌幅榜 Top 10</span><span class="chip" style="display:inline-flex">${I('clock', 12)} 最近查看</span><span class="muted">放在分类栏「全部」下方的「智能分类」分段,不可编辑,自动生成</span></div>`,
    keys: () => tbl(['快捷键', '作用', '作用域'], [['⌥⌘F', '显示 / 隐藏悬浮迷你窗', '全局(已有)'], ['⌥⌘L / ⌥⌘H / ⌥⌘M', '穿透锁定 / 老板键 / 摸鱼模式', '全局(已有)'], ['⌘1–9 / ⌘0', '切换分类 / 回到全部', '主窗口(新增)'], ['↑ ↓', '切换标的', '主窗口(新增)'], ['⌘F', '聚焦过滤框', '主窗口(新增)'], ['⌘N', '添加标的', '主窗口(新增)'], ['空格', '把当前标的加入 / 移出悬浮窗', '主窗口(新增)']]),
    batch: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8"><b>批量添加</b><div class="muted">粘贴一串代码或名称(换行 / 逗号 / 空格分隔)<br><code>600519, 000858, 贵州茅台 腾讯控股</code></div><div class="row" style="gap:8px;margin-top:4px"><span class="tag">识别 4 个</span><span class="tag">1 个无法识别</span><span class="muted">→ 预览确认后加入所选分类</span></div></div>`,
    compare: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8">详情页图表右上「对比」:叠加第二个标的(归一化为涨跌幅曲线),支持 指数 vs ETF vs 个股;最多 3 条线。</div>`,
    window: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8">双击列表中的标的 = 在独立小窗口打开(图表 + 盘口),可同时开多个,方便并排盯盘;位置 / 大小各自记忆。</div>`,
    widget: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8">桌面 / 通知中心小组件(小 / 中 / 大):显示当前分类的前 N 个标的;点击打开主窗口并定位到该标的。</div>`,
    sync: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8">通过 iCloud Drive 同步 <code>watchlist.json / preferences.json</code>(只同步自选与偏好,不同步窗口位置),冲突时以最近修改为准并保留一份备份。</div>`,
    calendar: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8">内置交易日历(A 股 / 港股 / 美股节假日):休市日菜单栏显示「休市」而不是旧价格;盘前 / 盘后时段在价格旁加小标记;下一个开市倒计时。</div>`,
    diag: () => `<div class="card" style="padding:8px 12px;font-size:12px;line-height:1.8">设置 →「关于」:一键复制诊断信息(版本、系统、数据源延迟、最近 20 条错误),方便反馈问题;不含自选内容。</div>`,
  };
  const ITEMS = [
    { sect: '主窗口与分类', rows: [
      ['sortview', 'P0', '低', '列表排序(自定义 / 涨幅 / 名称 / 代码)', '分类里标的多了之后最需要的功能:快速找到领涨 / 领跌。', mini.sort],
      ['catsum', 'P1', '低', '分类汇总条(涨跌家数 + 平均涨幅)', '分类栏 / 列表头显示该分类整体强弱,不用逐个看。', mini.summary],
      ['smartcat', 'P1', '中', '智能分类(已固定 / 涨跌幅榜 / 最近查看)', '不需要手工维护,一键看到最重要的标的。', mini.smart],
      ['kbd', 'P0', '低', '主窗口键盘导航与快捷键', '菜单栏 App 重度键盘用户多;⌘1–9 切分类、↑↓ 切标的。', mini.keys],
      ['batch', 'P1', '中', '批量添加自选(粘贴代码列表)', '从其它软件迁移时一个个搜索太慢。', mini.batch],
    ] },
    { sect: '行情与图表', rows: [
      ['kperiod', 'P0', '中', '分钟 K 线周期 + 技术指标副图 + 复权', '目前只有 日K / 周K / 月K,没有分钟级别与 MACD / KDJ 等常用指标,看盘能力明显不足。', mini.kperiod],
      ['compare', 'P2', '中', '多标的走势对比叠加', '指数 vs ETF 的强弱对比。', mini.compare],
      ['calendar', 'P1', '中', '交易日历 / 休市提示 / 盘前盘后标记', '节假日避免看到「过期价格」误以为是实时。', mini.calendar],
      ['hold', 'P2', '高', '持仓成本与盈亏(仅本地)', '很多用户希望直接看到自己的浮盈;涉及隐私,需默认关闭并可一键隐藏。', mini.hold],
    ] },
    { sect: '提醒与自动化', rows: [
      ['alert', 'P0', '中', '到价 / 涨跌幅提醒(系统通知)', '菜单栏盯盘类 App 的核心价值:不用一直盯,到价才提醒。', mini.alert],
      ['widget', 'P2', '中', '桌面 / 通知中心小组件', '不打开 App 也能看到关键行情。', mini.widget],
    ] },
    { sect: '窗口与同步', rows: [
      ['multiwin', 'P1', '中', '标的独立小窗口(可同时开多个)', '并排盯盘;双击列表行打开。', mini.window],
      ['sync', 'P2', '高', 'iCloud 同步自选与偏好', '多台 Mac 共用同一份自选。', mini.sync],
      ['diag', 'P2', '低', '一键复制诊断信息', '降低问题反馈成本。', mini.diag],
    ] },
  ];
  // 用户已确认的决定(2026-12-12):主窗口 / 行情 / 提醒 / 日历全部要做;窗口与同步类暂缓
  const DECIDED = { sortview: 'yes', catsum: 'yes', smartcat: 'yes', kbd: 'yes', batch: 'yes', kperiod: 'yes', calendar: 'yes', alert: 'yes', compare: 'later', hold: 'later', widget: 'later', multiwin: 'later', sync: 'later', diag: 'later' };
  const VOTES = [['yes', '要做'], ['maybe', '再想想'], ['no', '不做']];
  TD.actions.vote = (el) => { const [id, v] = el.dataset.arg.split(':'); const s = ST(); s.votes = s.votes || {}; if (s.votes[id] === v) delete s.votes[id]; else s.votes[id] = v; TD.save(); TD.render(); };
  TD.reg({
    id: 'gaps', group: G, title: '② 功能清单(已确认)', h1: '功能清单:本轮实现范围',
    lead: '你已确认:列表排序、分类汇总、智能分类、快捷键、批量添加、分钟 K 线 + 指标 + 复权、到价提醒(走系统通知)、交易日历与时段标记。其余(对比叠加、持仓盈亏、小组件、独立小窗、iCloud 同步、诊断信息)暂缓。各项界面已在「主窗口」「偏好设置」「详情图表」里做出,草图保留如下。',
    render() {
      const v = Object.assign({}, ST().votes || {}, DECIDED); const all = ITEMS.flatMap((s) => s.rows); const cnt = (k) => all.filter((r) => v[r[0]] === k).length;
      const sum = `<div class="row wrap" style="gap:16px;margin-bottom:14px"><span>共 <b>${all.length}</b> 项</span><span style="color:var(--ok)">本轮实现 <b>${cnt('yes')}</b></span><span class="muted">暂缓 <b>${all.length - cnt('yes')}</b></span></div>`;
      return sum + ITEMS.map((s) => sec(s.sect, '', s.rows.map(([id, pri, cost, title, why, draw]) => `<div class="card" style="margin-bottom:10px"><div class="row" style="gap:10px;align-items:flex-start"><div style="flex:1;min-width:0"><div class="row" style="gap:8px;margin-bottom:4px"><span class="tag ${pri === 'P0' ? 'ok' : ''}">${pri}</span><b>${title}</b><span class="muted" style="font-size:11.5px">实现成本:${cost}</span></div><div class="muted" style="font-size:12.5px;margin-bottom:8px">${why}</div>${draw()}</div><span class="tag ${v[id] === 'yes' ? 'ok' : ''}" style="flex:none;font-size:12px;padding:3px 10px">${v[id] === 'yes' ? '✓ 已确认 · 本轮实现' : '暂缓 · 后续再说'}</span></div></div>`).join(''))).join('');
    },
  });
  TD.actions.votesRecommended = () => { const s = ST(); s.votes = s.votes || {}; ITEMS.flatMap((x) => x.rows).forEach((r) => { s.votes[r[0]] = r[1] === 'P0' || r[1] === 'P1' ? 'yes' : 'maybe'; }); TD.save(); TD.render(); };
  TD.actions.votesClear = () => { ST().votes = {}; TD.save(); TD.render(); };
})();
