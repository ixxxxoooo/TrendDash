//go:build ignore

// genicon 生成应用图标 resources/icon.png(1024x1024)与文档配图 docs/images/icon.png。
// 图形由 internal/brand 绘制,与原型「品牌与应用图标」页使用同一组坐标。
//
// 用法:go run scripts/genicon/main.go
package main

import (
	"image/png"
	"log"
	"os"

	"github.com/ixxxxoooo/TrendDash/internal/brand"
)

func main() {
	img := brand.AppIcon(1024)
	for _, path := range []string{"resources/icon.png", "docs/images/icon.png"} {
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			log.Fatal(err)
		}
		f.Close()
		log.Println("已生成", path)
	}
}
