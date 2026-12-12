/* ==========================================================
   pages_proposals.js — 待用户确认的设计方案:
   1) 主窗口「分类 → 标的」布局方案(三选一)
   2) 功能缺口清单(逐项 要做 / 不做 / 再想想)
   ========================================================== */
(function () {
  'use strict';
  const TD = window.TD; const I = TD.icon; const ST = () => TD.state; const tbl = TD.tbl; const sec = TD.sec;
  const G = '待确认';

  /* ================= 一、布局方案 ================= */
  const LAYOUTS = {
    tri: { name: 'A · 三栏(分类 | 标的 | 详情)', tag: '推荐', pros: '分类与标的各自独立滚动,任何分类一步直达;分类栏常驻,能看到每类数量;和「邮件 / 备忘录 / 提醒事项」同构,用户零学习成本;标的列表不再混入多个分组,上下滚动最少。', cons: '三栏最占宽度(168 + 248 + 详情,主窗口最小宽度需 ≥ 980);窄窗口时分类栏要自动收起。' },
    rail: { name: 'B · 窄轨道(分类图标条 | 标的 | 详情)', tag: '省宽度', pros: '分类栏只有 72pt,详情区最宽;分类很多时纵向排列依旧一屏可见;视觉像 Slack / Discord,切换很快。', cons: '名称只能显示 2 个字缩写 + 下方小字,辨识度不如完整名称;分类名相近(如「期货」「期权」)时容易混淆。' },
    tabs: { name: 'C · 顶部分类条(单栏:分类胶囊 + 标的)', tag: '与 Popover 一致', pros: '仍是一根侧栏(272pt),与 Popover 的分类胶囊交互一致;最省宽度,窗口可以更窄。', cons: '分类多时胶囊要换行(最多 2 行后内部滚动),没有「分类栏」那么稳定;标的区域被胶囊占掉 1–2 行高度。' },
    classic: { name: '现状 · 单栏按分组堆叠', tag: '对比用', pros: '一屏同时看到所有分组。', cons: '标的一多就要大量上下滚动,这正是要改的问题。' },
  };
  TD.reg({
    id: 'layouts', group: G, title: '① 主窗口布局方案', h1: '主窗口:分类 → 标的 布局方案(请选一个)',
    lead: '需求:最左侧是分类,点击分类后右侧直接看到该分类下的所有标的,减少上下滚动。下面给出 3 套方案 + 现状对比,均可直接点击体验(点分类、过滤、排序、拖拽标的到分类上)。',
    enter() { ST().settings = false; },
    render() {
      const st = ST(); const cur = st.mainLayout || 'tri'; const L = LAYOUTS[cur];
      const cards = ['tri', 'rail', 'tabs'].map((k) => `<div class="card" style="flex:1;min-width:230px;border:1.5px solid ${cur === k ? 'var(--accent)' : 'transparent'}"><div class="row" style="gap:8px"><b>${LAYOUTS[k].name}</b><span class="tag">${LAYOUTS[k].tag}</span></div><p style="margin:8px 0;font-size:12px;line-height:1.6"><b style="color:var(--ok)">优点</b> ${LAYOUTS[k].pros}</p><p style="margin:0 0 10px;font-size:12px;line-height:1.6"><b style="color:var(--warn)">代价</b> ${LAYOUTS[k].cons}</p><button class="btn ${cur === k ? 'primary' : ''}" data-act="pickLayout" data-arg="${k}">${cur === k ? '当前预览' : '预览这个方案'}</button></div>`).join('');
      return `<div class="row wrap" style="gap:12px;margin-bottom:12px"><span class="muted">预览方案</span>${TD.seg('mainLayout', TD.mainLayouts)}<span class="muted" style="font-size:12px">${L.name}${cur === 'classic' ? '' : ' —— 点击分类即可切换右侧列表'}</span></div>
        ${TD.mainWindow({ height: 640 })}
        <div class="row wrap" style="gap:12px;margin:16px 0;align-items:stretch">${cards}</div>
        ${sec('方案对比', '', tbl(['维度', 'A 三栏', 'B 窄轨道', 'C 分类条', '现状'], [
          ['切换分类', '1 次点击', '1 次点击', '1 次点击', '滚动查找'],
          ['标的列表滚动', '仅当前分类', '仅当前分类', '仅当前分类', '所有分组连续滚动'],
          ['分类可见数量', '10+ 行,纵向滚动', '9 个/屏,纵向滚动', '2 行胶囊,内部滚动', '—'],
          ['占用宽度', '168 + 248', '72 + 248', '272', '250'],
          ['分类名辨识度', '完整名称 + 数量', '2 字缩写 + 小字', '完整名称 + 数量', '完整名称'],
          ['拖拽标的到分类', '拖到分类行', '拖到轨道图标', '拖到胶囊', '拖到其它分组的行'],
          ['与 Popover / 悬浮窗一致', '一般', '一般', '最一致', '—'],
          ['实现成本(MyGO)', '中:新增分类栏 + 列表栏', '中', '低', '—'],
        ]))}
        ${sec('我的推荐', '', `<div class="card" style="line-height:1.8"><b>推荐 A · 三栏。</b>你的诉求是「分类稳定在最左、点一下就看到全部标的」,这是 macOS 邮件 / 备忘录的标准形态。窗口窄于 980pt 时自动退化为 C(分类栏收进列表头的下拉),所以不会丢功能。<br>如果你更在意详情区的宽度,选 B;如果想和菜单栏 Popover 一模一样,选 C。<div style="margin-top:10px" class="row wrap">${['tri', 'rail', 'tabs'].map((k) => `<button class="btn ${cur === k ? 'primary' : ''}" data-act="pickLayout" data-arg="${k}">选定:${LAYOUTS[k].name.split(' ')[0]} ${LAYOUTS[k].name.split(' · ')[1].split('(')[0]}</button>`).join('')}</div></div>`)}
        ${sec('三套方案共用的交互规格(新增 / 调整)', '', tbl(['#', '项目', '设计与交互'], [
          ['1', '「全部」分类', '固定在分类最前,显示所有标的,按分类分段(带分组头);不可删除 / 重命名。'],
          ['2', '分类行', '图标 + 名称 + 数量;选中=强调色底白字;右键:重命名 · 删除分类 · 设为添加目标;拖拽标的到分类行 = 移动到该分类末尾(行高亮描边)。'],
          ['3', '记住选择', '最后选中的分类与标的写入偏好(下次打开直接回到这里);分类被删除时回退到「全部」。'],
          ['4', '过滤范围', '过滤框只在当前分类内过滤;无结果时给出「在全部中查看 N 个结果」按钮,不会让用户误以为没有。'],
          ['5', '排序', '列表头排序按钮:自定义顺序(默认,可拖拽)· 涨幅 高→低 / 低→高 · 名称 · 代码;非自定义时拖拽排序禁用并提示;排序方式按分类记忆。'],
          ['6', '空分类', '显示「这个分类还是空的」+「添加标的」按钮,添加默认落入当前分类。'],
          ['7', '键盘', '⌘1–⌘9 切换第 1–9 个分类,⌘0 回到「全部」;↑ ↓ 在列表中切换标的;⌘F 聚焦过滤框;⌘N 添加标的。'],
          ['8', '窄窗口', '窗口宽 < 980pt:A 自动收起分类栏,列表头标题变成下拉按钮「ETF ⌄」,点击弹出分类菜单(与 C 的内容一致)。'],
          ['9', '分类管理', '分类栏底部「新建分类…」直接打开管理 sheet;双击分类名可就地重命名;拖动分类行可调整分类顺序。'],
        ]))}`;
    },
  });
  TD.actions.pickLayout = (el) => { ST().mainLayout = el.dataset.arg; TD.save(); TD.toast(`已切换预览:${LAYOUTS[el.dataset.arg].name}`); TD.render(); };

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
  const VOTES = [['yes', '要做'], ['maybe', '再想想'], ['no', '不做']];
  TD.actions.vote = (el) => { const [id, v] = el.dataset.arg.split(':'); const s = ST(); s.votes = s.votes || {}; if (s.votes[id] === v) delete s.votes[id]; else s.votes[id] = v; TD.save(); TD.render(); };
  TD.reg({
    id: 'gaps', group: G, title: '② 功能缺口清单', h1: '功能缺口清单:请逐项确认',
    lead: '对照现有设计,我梳理出还缺的功能。每项给出优先级(P0 强烈建议 / P1 建议 / P2 可选)、实现成本和界面草图。请在右侧点「要做 / 再想想 / 不做」,选择会保存在浏览器里,确认后告诉我即可。',
    render() {
      const v = ST().votes || {}; const all = ITEMS.flatMap((s) => s.rows); const cnt = (k) => all.filter((r) => v[r[0]] === k).length;
      const sum = `<div class="row wrap" style="gap:16px;margin-bottom:14px"><span>共 <b>${all.length}</b> 项</span><span style="color:var(--ok)">要做 <b>${cnt('yes')}</b></span><span style="color:var(--warn)">再想想 <b>${cnt('maybe')}</b></span><span class="muted">不做 <b>${cnt('no')}</b></span><span class="muted">未选 <b>${all.length - Object.keys(v).filter((k) => all.some((r) => r[0] === k)).length}</b></span><button class="btn sm" data-act="votesRecommended">一键套用我的推荐(所有 P0 + P1 = 要做)</button><button class="btn sm plain" data-act="votesClear">清空</button></div>`;
      return sum + ITEMS.map((s) => sec(s.sect, '', s.rows.map(([id, pri, cost, title, why, draw]) => `<div class="card" style="margin-bottom:10px"><div class="row" style="gap:10px;align-items:flex-start"><div style="flex:1;min-width:0"><div class="row" style="gap:8px;margin-bottom:4px"><span class="tag ${pri === 'P0' ? 'ok' : ''}">${pri}</span><b>${title}</b><span class="muted" style="font-size:11.5px">实现成本:${cost}</span></div><div class="muted" style="font-size:12.5px;margin-bottom:8px">${why}</div>${draw()}</div><div class="seg" style="flex:none">${VOTES.map(([k, t]) => `<button class="${v[id] === k ? 'on' : ''}" data-act="vote" data-arg="${id}:${k}">${t}</button>`).join('')}</div></div></div>`).join(''))).join('');
    },
  });
  TD.actions.votesRecommended = () => { const s = ST(); s.votes = s.votes || {}; ITEMS.flatMap((x) => x.rows).forEach((r) => { s.votes[r[0]] = r[1] === 'P0' || r[1] === 'P1' ? 'yes' : 'maybe'; }); TD.save(); TD.render(); };
  TD.actions.votesClear = () => { ST().votes = {}; TD.save(); TD.render(); };
})();
