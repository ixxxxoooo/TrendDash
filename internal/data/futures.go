package data

import (
	"strings"
	"unicode"
)

// FuturesPreset 品种目录中的一个预置品种。
type FuturesPreset struct {
	Name   string // 展示名,如「纽约金」
	Secid  string // 东财 secid,如 "101.GC00Y"
	Pinyin string // 拼音首字母(大小写不敏感)
}

// FuturesGroupSeed 首次启动预置的一个分组(名称 + 其中的品种)。
type FuturesGroupSeed struct {
	Name    string
	Presets []FuturesPreset
}

// catalogPreset 品种目录内部记录(对应 Swift FuturesCatalog.Preset)。
type catalogPreset struct {
	name            string
	secid           string
	pinyin          string
	sinaCode        string
	sinaScale       float64
	tencentCode     string
	yahooCode       string
	tradingViewCode string
	theme           string
}

func (p catalogPreset) symbol() Symbol { return Symbol{MarketFuture, p.secid} }

var (
	futuresDefaults = []catalogPreset{
		{"沪铜主连", "113.cum", "HTZL", "nf_CU0", 1, "", "", "", "铜"},
		{"伦铜", "109.LCPT", "LT", "hf_CAD", 1, "", "", "", "铜"},
		{"COMEX铜", "101.HG00Y", "COMEXT", "hf_HG", 0.01, "", "HG=F", "", "铜"},
		{"焦煤主连", "114.jmm", "JMZL", "nf_JM0", 1, "", "", "", "煤"},
		{"焦炭主连", "114.jm", "JTZL", "nf_J0", 1, "", "", "", "煤"},
	}
	futuresPreciousMetals = []catalogPreset{
		{"纽约金", "101.GC00Y", "NYJ", "hf_GC", 1, "", "GC=F", "", "贵金属"},
		{"伦敦金", "122.XAU", "LDJ", "hf_XAU", 1, "", "", "", "贵金属"},
		{"纽约银", "101.SI00Y", "NYY", "hf_SI", 1, "", "SI=F", "", "贵金属"},
		{"伦敦银", "122.XAG", "LDY", "hf_XAG", 1, "", "", "", "贵金属"},
		{"沪金主连", "113.aum", "HJZL", "nf_AU0", 1, "", "", "", "贵金属"},
		{"沪银主连", "113.agm", "HYZL", "nf_AG0", 1, "", "", "", "贵金属"},
		futuresSpotGold,
	}
	futuresSpotGold      = catalogPreset{"现货黄金", "999.XAUUSD", "XHHJ", "", 1, "", "", "OANDA:XAUUSD", "贵金属"}
	futuresGlobalIndices = []catalogPreset{
		{"恒生指数", "100.HSI", "HSZS", "rt_hkHSI", 1, "r_hkHSI", "^HSI", "", "港股指数"},
		{"恒生科技", "100.HSTECH", "HSKJ", "rt_hkHSTECH", 1, "r_hkHSTECH", "^HSTECH", "", "港股指数"},
		{"道琼斯", "100.DJIA", "DQS", "gb_$dji", 1, "usDJI", "^DJI", "", "美股指数"},
		{"纳斯达克", "100.NDX", "NSDK", "gb_ixic", 1, "usIXIC", "^IXIC", "", "美股指数"},
		{"标普500", "100.SPX", "BP500", "gb_inx", 1, "usINX", "^GSPC", "", "美股指数"},
		{"日经225", "100.N225", "RJ225", "znb_NKY", 1, "", "^N225", "", "亚洲指数"},
		{"韩国KOSPI", "100.KS11", "HGKOSPI", "znb_KOSPI", 1, "", "^KS11", "", "亚洲指数"},
		{"韩国KOSDAQ", "100.KQ11", "HGKOSDAQ", "znb_KOSDAQ", 1, "", "^KQ11", "", "亚洲指数"},
		{"台湾加权", "100.TWII", "TWJQ", "", 1, "", "^TWII", "", "亚洲指数"},
		{"新加坡海峡时报", "100.STI", "XJPST", "znb_STI", 1, "", "^STI", "", "亚洲指数"},
		{"印度孟买SENSEX", "100.SENSEX", "YDSENSEX", "znb_SENSEX", 1, "", "^BSESN", "", "亚洲指数"},
	}
	futuresExtras = []catalogPreset{
		{"动力煤主连", "115.ZCM", "DLMZL", "nf_ZC0", 1, "", "", "", "煤"},
		{"国际铜主连", "142.bcm", "GJTZL", "nf_BC0", 1, "", "", "", "铜"},
		{"纽约原油", "102.CL00Y", "NYYY", "hf_CL", 1, "", "CL=F", "", "能源"},
		{"布伦特原油", "112.B00Y", "BLTYY", "hf_OIL", 1, "", "BZ=F", "", "能源"},
		{"富时A50期货", "104.CN0Y", "A50", "", 1, "", "CN=F", "SGX:CN1!", "A50"},
		{"韩国KOSPI200", "100.KOSPI200", "HGKOSPI200", "", 1, "", "^KS200", "", "亚洲指数"},
		{"德国DAX30", "100.GDAXI", "DGDAX30", "znb_DAX", 1, "", "^GDAXI", "", "欧洲指数"},
		{"英国富时100", "100.FTSE", "YGFS100", "znb_FTSE", 1, "", "^FTSE", "", "欧洲指数"},
		{"法国CAC40", "100.FCHI", "FGCAC40", "znb_CAC", 1, "", "^FCHI", "", "欧洲指数"},
		{"纳斯达克100", "100.NDX100", "NSDK100", "", 1, "", "^NDX", "", "美股指数"},
	}
)

var futuresAllPresets = func() []catalogPreset {
	out := make([]catalogPreset, 0, 32)
	out = append(out, futuresDefaults...)
	out = append(out, futuresPreciousMetals...)
	out = append(out, futuresGlobalIndices...)
	out = append(out, futuresExtras...)
	return out
}()

// domesticMarketNumbers 国内期货市场号集合。
var domesticMarketNumbers = map[string]bool{
	"113": true, "114": true, "115": true, "142": true, "225": true, "8": true,
}

// FuturesExchangeName 由东财 secid 返回交易所展示名(上期所、COMEX 等)。
func FuturesExchangeName(secid string) string { return futuresExchangeName(secid) }

func futuresExchangeName(secid string) string {
	switch futuresMarketNumber(secid) {
	case "113":
		return "上期所"
	case "114":
		return "大商所"
	case "115":
		return "郑商所"
	case "142":
		return "能源中心"
	case "225":
		return "广期所"
	case "8":
		return "中金所"
	case "101":
		return "COMEX"
	case "102":
		return "NYMEX"
	case "103":
		return "CBOT"
	case "109":
		return "LME"
	case "112":
		return "ICE"
	case "122":
		return "伦敦现货"
	case "999":
		return "现货"
	case "100":
		return "全球指数"
	case "104":
		return "新加坡"
	default:
		return "外盘"
	}
}

// SearchFuturesCatalog 在本地品种目录中按名称/代码/拼音检索期货与全球指数(无需网络)。
func SearchFuturesCatalog(keyword string) []SearchResult {
	key := strings.TrimSpace(keyword)
	if key == "" {
		return nil
	}
	upper := strings.ToUpper(key)
	var out []SearchResult
	for _, p := range futuresAllPresets {
		if strings.Contains(p.name, key) || strings.HasPrefix(p.pinyin, upper) ||
			strings.Contains(strings.ToLower(p.secid), strings.ToLower(key)) || p.theme == key {
			out = append(out, SearchResult{Symbol: p.symbol(), Name: p.name, Pinyin: p.pinyin})
		}
	}
	return out
}

// FuturesGroupSeeds 预置分组种子(对应 FuturesCatalog.groupSeeds)。
func FuturesGroupSeeds() []FuturesGroupSeed {
	toPreset := func(ps []catalogPreset) []FuturesPreset {
		out := make([]FuturesPreset, len(ps))
		for i, p := range ps {
			out[i] = FuturesPreset{Name: p.name, Secid: p.secid, Pinyin: p.pinyin}
		}
		return out
	}
	return []FuturesGroupSeed{
		{Name: "期货", Presets: toPreset(futuresDefaults)},
		{Name: "贵金属", Presets: toPreset(futuresPreciousMetals)},
		{Name: "全球指数", Presets: toPreset(futuresGlobalIndices)},
	}
}

func futuresPreset(secid string) *catalogPreset {
	for i := range futuresAllPresets {
		if futuresAllPresets[i].secid == secid {
			return &futuresAllPresets[i]
		}
	}
	return nil
}

func futuresTencentCode(secid string) string {
	if p := futuresPreset(secid); p != nil {
		return p.tencentCode
	}
	return ""
}

func futuresYahooCode(secid string) string {
	if p := futuresPreset(secid); p != nil {
		return p.yahooCode
	}
	return ""
}

func futuresTradingViewCode(secid string) string {
	if p := futuresPreset(secid); p != nil {
		return p.tradingViewCode
	}
	return ""
}

// futuresTencentMinuteCode 腾讯分时接口 code(港股去掉 r_ 前缀)。
func futuresTencentMinuteCode(secid string) string {
	code := futuresTencentCode(secid)
	if strings.HasPrefix(code, "r_hk") {
		return strings.TrimPrefix(code, "r_")
	}
	return code
}

func futuresSymbolByTencentKey(key string, requested []Symbol) *Symbol {
	kl := strings.ToLower(key)
	for _, s := range requested {
		if !s.IsFuture() {
			continue
		}
		if tc := futuresTencentCode(s.Code); tc != "" && strings.ToLower(tc) == kl {
			sym := s
			return &sym
		}
	}
	return nil
}

type sinaMapping struct {
	code  string
	scale float64
}

func futuresSinaMapping(secid string) (sinaMapping, bool) {
	if p := futuresPreset(secid); p != nil && p.sinaCode != "" {
		scale := p.sinaScale
		if scale == 0 {
			scale = 1
		}
		return sinaMapping{p.sinaCode, scale}, true
	}
	if !futuresIsDomestic(secid) || futuresMarketNumber(secid) == "8" {
		return sinaMapping{}, false
	}
	parts := strings.SplitN(secid, ".", 2)
	if len(parts) != 2 {
		return sinaMapping{}, false
	}
	code := parts[1]
	split := -1
	for i, r := range code {
		if unicode.IsDigit(r) {
			split = i
			break
		}
	}
	if split <= 0 || split == len(code) {
		return sinaMapping{}, false
	}
	product := strings.ToUpper(code[:split])
	digits := code[split:]
	if futuresMarketNumber(secid) == "115" && len(digits) == 3 {
		digits = "2" + digits
	}
	if product == "" {
		product = strings.ToUpper(code)
	}
	return sinaMapping{"nf_" + product + digits, 1}, true
}

func futuresSymbolBySinaKey(key string, requested []Symbol) (*Symbol, float64) {
	kl := strings.ToLower(key)
	for _, s := range requested {
		if !s.IsFuture() {
			continue
		}
		if m, ok := futuresSinaMapping(s.Code); ok && strings.ToLower(m.code) == kl {
			return &s, m.scale
		}
	}
	return nil, 0
}

func futuresMarketNumber(secid string) string {
	if i := strings.Index(secid, "."); i > 0 {
		return secid[:i]
	}
	return ""
}

func futuresIsDomestic(secid string) bool {
	return domesticMarketNumbers[futuresMarketNumber(secid)]
}

func futuresProductCode(secid string) string {
	code := secid
	if i := strings.Index(secid, "."); i >= 0 && i+1 < len(secid) {
		code = secid[i+1:]
	}
	var letters []rune
	for _, r := range code {
		if unicode.IsLetter(r) {
			letters = append(letters, unicode.ToLower(r))
		} else {
			break
		}
	}
	return string(letters)
}

// futuresNightEnd 夜盘结束时刻(自夜盘当天零点起的分钟);无夜盘返回 -1。
func futuresNightEnd(product string, observedNight bool) int {
	p := strings.ToLower(product)
	switch {
	case containsString([]string{"cu", "al", "zn", "pb", "sn", "ni", "ss", "bc"}, p):
		return 25 * 60
	case containsString([]string{"au", "ag", "sc"}, p):
		return 26*60 + 30
	case containsString([]string{"rb", "hc", "ru", "bu", "fu", "sp", "nr", "lu", "i", "j", "jm", "a", "b", "m", "y", "p", "c", "cs",
		"l", "v", "pp", "eg", "eb", "pg", "ma", "ta", "sr", "cf", "fg", "rm", "oi", "zc", "sa", "pf", "px", "sh"}, p):
		return 23 * 60
	case containsString([]string{"if", "ih", "ic", "im", "t", "tf", "ts", "tl", "ap", "cj", "pk", "jd", "lh", "lc", "si", "ur", "sm", "sf", "pm", "wh", "ri", "lr", "jr", "rs", "ec"}, p):
		return -1
	default:
		if observedNight {
			return 23 * 60
		}
		return -1
	}
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// futuresDomesticAxis 国内期货分时横轴。
func futuresDomesticAxis(nightEnd int) MinuteAxis {
	base := 0
	var segments []Segment
	if nightEnd >= 0 {
		segments = append(segments, Segment{Start: 21 * 60, End: nightEnd})
		base = 1440
	}
	segments = append(segments,
		Segment{Start: base + 9*60, End: base + 10*60 + 15},
		Segment{Start: base + 10*60 + 30, End: base + 11*60 + 30},
		Segment{Start: base + 13*60 + 30, End: base + 15*60},
	)
	return MinuteAxis{Segments: segments}
}
