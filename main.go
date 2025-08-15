package main

import (
	"mood-diary/internal/ui"
)

func main() {
	// 创建并运行应用程序
	app := ui.NewApp()
	app.Run()
}