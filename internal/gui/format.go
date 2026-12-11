package gui

import (
	"fmt"
	"math"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// 数字与文本格式化工具(移植自 Formatters.swift,口径保持一致)。

// fmtPrice 价格按小数位补零。
func fmtPrice(v float64, decimals int) string {
	return fmt.Sprintf("%.*f", decimals, v)
}

// fmtPercent 涨跌幅,带正负号;接近 0 显示 0.00%。
func fmtPercent(v float64) string {
	if math.Abs(v) < 0.005 {
		return "0.00%"
	}
	return fmt.Sprintf("%+.2f%%", v)
}

// fmtPlainPercent 无符号百分比(换手率、振幅)。
func fmtPlainPercent(v float64) string { return fmt.Sprintf("%.2f%%", v) }

// fmtSigned 涨跌额,带正负号;接近 0 显示 0.00。
func fmtSigned(v float64, decimals int) string {
	if math.Abs(v) < math.Pow(10, -float64(decimals))/2 {
		return fmt.Sprintf("%.*f", decimals, 0.0)
	}
	return fmt.Sprintf("%+.*f", decimals, v)
}

// fmtVolume 成交量(输入单位:手)。
func fmtVolume(lots float64) string {
	switch {
	case lots >= 100_000_000:
		return fmt.Sprintf("%.2f亿手", lots/100_000_000)
	case lots >= 10_000:
		return fmt.Sprintf("%.2f万手", lots/10_000)
	}
	return fmt.Sprintf("%.0f手", lots)
}

// fmtDepthVolume 盘口挂单量(输入单位:手),保持紧凑。
func fmtDepthVolume(lots float64) string {
	if lots >= 100_000 {
		return fmt.Sprintf("%.1f万", lots/10_000)
	}
	return fmt.Sprintf("%.0f", lots)
}

// fmtAmount 成交额(输入单位:元)。
func fmtAmount(yuan float64) string {
	switch {
	case yuan >= 100_000_000:
		return fmt.Sprintf("%.2f亿", yuan/100_000_000)
	case yuan >= 10_000:
		return fmt.Sprintf("%.2f万", yuan/10_000)
	}
	return fmt.Sprintf("%.0f", yuan)
}

// fmtClock 东八区时分秒。
func fmtClock(t time.Time) string {
	return t.In(chinatime.Zone).Format("15:04:05")
}

// fmtHourMinute 东八区时分。
func fmtHourMinute(t time.Time) string {
	return t.In(chinatime.Zone).Format("15:04")
}
