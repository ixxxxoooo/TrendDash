package gui

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// 图标:与原型 core.js 的 IC 表一一对应(SF Symbols 风格的线性简化版,24x24 视窗)。
var iconBodies = map[string]string{
	"minus":      `<path d="M5 12h14"/>`,
	"plus":       `<path d="M12 5v14M5 12h14"/>`,
	"search":     `<circle cx="11" cy="11" r="6.5"/><path d="m20 20-4.2-4.2"/>`,
	"x":          `<path d="M6 6l12 12M18 6 6 18"/>`,
	"sliders":    `<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>`,
	"gear":       `<circle cx="12" cy="12" r="3"/><path d="M12 2.5v3M12 18.5v3M2.5 12h3M18.5 12h3M5.3 5.3l2.1 2.1M16.6 16.6l2.1 2.1M18.7 5.3l-2.1 2.1M7.4 16.6l-2.1 2.1"/>`,
	"sidebar":    `<rect x="3" y="4.5" width="18" height="15" rx="3"/><path d="M9.5 4.5v15"/>`,
	"foldergear": `<path d="M3 7.5a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M12 11v5M9.5 13.5h5"/>`,
	"folder":     `<path d="M3 7.5a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`,
	"pin":        `<path d="M9 4h6l-1 5 3 3H7l3-3zM12 12v8"/>`,
	"window":     `<rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="M3 9.5h18"/>`,
	"windows":    `<rect x="8" y="8" width="13" height="11" rx="2"/><path d="M5 15V7a2 2 0 0 1 2-2h8"/>`,
	"star":       `<path d="m12 3.5 2.6 5.4 5.9.8-4.3 4.1 1 5.9L12 17l-5.2 2.7 1-5.9-4.3-4.1 5.9-.8z"/>`,
	"chevr":      `<path d="m9 6 6 6-6 6"/>`,
	"chevl":      `<path d="m15 6-6 6 6 6"/>`,
	"chevd":      `<path d="m6 9 6 6 6-6"/>`,
	"check":      `<path d="m5 12.5 4.5 4.5L19 7.5"/>`,
	"trash":      `<path d="M4 7h16M9 7V4.5h6V7M6.5 7l1 13h9l1-13"/>`,
	"grip":       `<path d="M5 8h14M5 12h14M5 16h14"/>`,
	"link":       `<path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"/>`,
	"antenna":    `<circle cx="12" cy="12" r="1.5"/><path d="M8.5 8.5a5 5 0 0 0 0 7M15.5 8.5a5 5 0 0 1 0 7"/>`,
	"lock":       `<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>`,
	"refresh":    `<path d="M20 11a8 8 0 0 0-14-4.5L4 9M4 4v5h5M4 13a8 8 0 0 0 14 4.5L20 15M20 20v-5h-5"/>`,
	"download":   `<path d="M12 4v11M7.5 11 12 15.5 16.5 11M5 19.5h14"/>`,
	"chart":      `<path d="M4 19V5M4 19h16M8 15l3-4 3 2.5 4-6"/>`,
	"info":       `<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8v.1"/>`,
	"warn":       `<path d="M12 4 2.8 19.5h18.4z"/><path d="M12 10v4.5M12 17v.1"/>`,
	"grid":       `<rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/>`,
	"fish":       `<path d="M3 12c3-5 9-6 14-2l4-3v10l-4-3c-5 4-11 3-14-2z"/><path d="M15 11.5h.1"/>`,
	"bell":       `<path d="M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 1.5h-15zM10 20.5a2 2 0 0 0 4 0"/>`,
	"clock":      `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`,
	"bolt":       `<path d="M13 3 5 13.5h6L10 21l8-10.5h-6z"/>`,
	"doc":        `<path d="M7 3.5h7l4 4V20.5H7z"/><path d="M14 3.5v4h4M9.5 12h5M9.5 15.5h5"/>`,
	"news":       `<path d="M5 5h11v14H7a2 2 0 0 1-2-2zM16 9h3v8a2 2 0 0 1-2 2M8 9h5M8 12h5M8 15h3"/>`,
	"rank":       `<path d="M5 20v-7h4v7M10 20V5h4v15M15 20v-10h4v10"/>`,
	"trend":      `<path d="M4 17l5-5 3 3 7-8M15 7h4v4"/>`,
	"box":        `<path d="m12 3 8.5 4.5v9L12 21l-8.5-4.5v-9zM12 12l8.5-4.5M12 12v9M12 12 3.5 7.5"/>`,
}

const svgHead = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">`

var (
	iconMu    sync.Mutex
	iconCache = map[string]*ui.SVG{}
)

// icon 取图标(解析一次后缓存);未知名称返回空图标,不会 panic。
func icon(name string) *ui.SVG {
	iconMu.Lock()
	defer iconMu.Unlock()
	if v, ok := iconCache[name]; ok {
		return v
	}
	v, err := ui.ParseSVG([]byte(svgHead + iconBodies[name] + `</svg>`))
	if err != nil {
		v = ui.MustParseSVG([]byte(svgHead + `</svg>`))
	}
	iconCache[name] = v
	return v
}

var (
	glyphOnce sync.Once
	glyphSVG  *ui.SVG
)

// glyphIcon 菜单栏品牌图标(与 brand 包同一组 18pt 网格坐标,预览用;
// 简化了端点的隔离环)。
func glyphIcon() *ui.SVG {
	glyphOnce.Do(func() {
		glyphSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="none" stroke="#000" stroke-linecap="round" stroke-linejoin="round">` +
			`<polyline points="2.6,11.4 6.2,8 8.8,10 12.2,5.8" stroke-width="1.7"/>` +
			`<circle cx="14.8" cy="4" r="2" fill="#000" stroke="none"/>` +
			`<path d="M3.2 15H4.4M7 15H8.2M10.8 15H12M14.6 15H15.8" stroke-width="1.2"/></svg>`))
	})
	return glyphSVG
}
