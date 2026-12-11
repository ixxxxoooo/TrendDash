// TrendDash:macOS 菜单栏行情监控(MyGO 原生 UI)。
//
// 环境变量:
//
//	TRENDDASH_DATA_DIR  指定数据目录(测试 / 截图用)
//	TRENDDASH_DEMO=1    使用内置演示数据源,不访问网络
//
// 命令行:
//
//	--show-main --show-settings --show-floating --show-popover   启动后直接打开对应界面
//	--pin=sh000001,sz399001                                      覆盖菜单栏固定标的
//	--export-backup=<路径> / --import-backup=<路径>              无界面备份(完成后退出)
//
// @author ixxxxoooo
package main

import (
	"log"
	"os"

	"github.com/ixxxxoooo/TrendDash/internal/app"
)

func main() {
	if err := app.New(os.Args[1:]).Run(); err != nil {
		log.Fatal(err)
	}
}
