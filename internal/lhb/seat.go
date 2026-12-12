package lhb

import "strings"

// 知名游资营业部名称关键词(子串匹配)。
var hotSeatKeywords = []string{
	"拉萨",
	"华泰证券深圳益田",
	"国泰君安上海江苏路",
	"中信证券上海溧阳路",
	"东方财富证券拉萨",
	"联储证券杭州",
	"中泰证券深圳",
}

func seatFlags(name string) (inst, hot bool) {
	n := strings.TrimSpace(name)
	if n == "" {
		return false, false
	}
	if strings.Contains(n, "机构专用") || strings.Contains(n, "机构席位") {
		inst = true
	}
	for _, kw := range hotSeatKeywords {
		if strings.Contains(n, kw) {
			hot = true
			break
		}
	}
	return inst, hot
}

func seatsHaveInstitution(seats []Seat) bool {
	for _, s := range seats {
		if s.Institution {
			return true
		}
	}
	return false
}
