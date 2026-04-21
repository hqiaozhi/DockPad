package main

import (
	_ "DockPad/internal/packed"
	"fmt"
	"os"

	"DockPad/internal/cmd"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
)

// 版本
var VERSION string
var COMMIT_ID string

func main() {

	if err := os.Setenv("TZ", "Asia/Shanghai"); err != nil {
		fmt.Fprintf(os.Stderr, "failed to set TZ: %v\n", err)
	}
	g.I18n().SetLanguage("zh-CN")
	err := gtime.SetTimeZone("Asia/Shanghai")
	if err != nil {
		panic(err)
	}

	// 初始化上下文
	ctx := gctx.New()
	cmd := cmd.New(ctx, VERSION, COMMIT_ID)
	if err := cmd.App().Run(ctx, os.Args); err != nil {
		panic(err)
	}
}
