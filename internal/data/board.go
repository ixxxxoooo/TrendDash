package data

// BoardPreset 市场看板预置标的(顺序与 prototype/js/pages_market.js 一致)。
type BoardPreset struct {
	ID     string // Symbol.Full(),如 "fu100.HSI"、"sh000001"
	Name   string
	Group  string // 分组展示名
	Pinyin string
}

func boardPreset(secid, name, group, pinyin string) BoardPreset {
	s := Symbol{MarketFuture, secid}
	return BoardPreset{ID: s.Full(), Name: name, Group: group, Pinyin: pinyin}
}

func boardPresetASH(full, name, pinyin string) BoardPreset {
	return BoardPreset{ID: full, Name: name, Group: "A股指数", Pinyin: pinyin}
}

// BoardAIndexPresets A 股主要指数看板预置。
func BoardAIndexPresets() []BoardPreset {
	return []BoardPreset{
		boardPresetASH("sh000001", "上证指数", "SZZS"),
		boardPresetASH("sz399001", "深证成指", "SZCZ"),
		boardPresetASH("sz399006", "创业板指", "CYBZ"),
		boardPresetASH("sh000688", "科创50", "KC50"),
		boardPresetASH("sh000300", "沪深300", "HS300"),
		boardPresetASH("sh000905", "中证500", "ZZ500"),
		boardPresetASH("sh000852", "中证1000", "ZZ1000"),
		boardPresetASH("bj899050", "北证50", "BZ50"),
	}
}

// BoardGlobalPresets 海外与港股看板预置(分组顺序:港股/美股/日韩/欧洲/其他亚太)。
func BoardGlobalPresets() []BoardPreset {
	return []BoardPreset{
		boardPreset("100.HSI", "恒生指数", "港股", "HSZS"),
		boardPreset("100.HSTECH", "恒生科技", "港股", "HSKJ"),
		boardPreset("100.DJIA", "道琼斯", "美股", "DQS"),
		boardPreset("100.NDX", "纳斯达克", "美股", "NSDK"),
		boardPreset("100.SPX", "标普500", "美股", "BP500"),
		boardPreset("100.N225", "日经225", "日韩", "RJ225"),
		boardPreset("100.KS11", "韩国KOSPI", "日韩", "HGKOSPI"),
		boardPreset("100.KQ11", "韩国KOSDAQ", "日韩", "HGKOSDAQ"),
		boardPreset("100.GDAXI", "德国DAX30", "欧洲", "DGDAX30"),
		boardPreset("100.FTSE", "英国富时100", "欧洲", "YGFS100"),
		boardPreset("100.FCHI", "法国CAC40", "欧洲", "FGCAC40"),
		boardPreset("100.TWII", "台湾加权", "其他亚太", "TWJQ"),
		boardPreset("100.STI", "新加坡海峡时报", "其他亚太", "XJPST"),
		boardPreset("100.SENSEX", "印度孟买SENSEX", "其他亚太", "YDSENSEX"),
	}
}

// BoardCommodityPresets 大宗商品与 A50 看板预置。
func BoardCommodityPresets() []BoardPreset {
	return []BoardPreset{
		boardPreset("101.GC00Y", "纽约金", "贵金属", "NYJ"),
		boardPreset("101.SI00Y", "纽约银", "贵金属", "NYY"),
		boardPreset("102.CL00Y", "纽约原油", "能源", "NYYY"),
		boardPreset("113.aum", "沪金主连", "国内主力", "HJZL"),
		boardPreset("101.HG00Y", "COMEX铜", "有色", "COMEXT"),
		boardPreset("104.CN0Y", "富时A50期货", "A50", "A50"),
	}
}
