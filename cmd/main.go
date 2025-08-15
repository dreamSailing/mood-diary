package main

import (
	"log"
	"mood-diary/internal/ui"
)

func main() {
	log.Println("启动心语日记应用...")
	
	// 初始化并启动GUI应用
	app := ui.NewApp()
	app.Run()
}