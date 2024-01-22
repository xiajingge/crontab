package main

import (
	"flag"
	"fmt"
	"runtime"
	"time"

	"gitee.com/taotao_today/crontab/crontab/master"
)

// 配置文件
var confFile string

func initArgs() {
	flag.StringVar(&confFile, "config", "crontab/master/cmd/master.json", "指定master配置文件")
	flag.Parse()
}

func initEnv() {
	// 设置线程数为CPU数
	runtime.GOMAXPROCS(runtime.NumCPU())
}

func main() {
	initEnv()
	initArgs()
	err := master.InitConfig(confFile)
	if err != nil {
		goto ERR
	}

	// 任务管理器
	err = master.InitJobMgr()
	if err != nil {
		goto ERR
	}
	// 初始化Api server
	err = master.InitApiServer()
	if err != nil {
		goto ERR
	}

	for {
		time.Sleep(time.Second)
	}
	return
	// 异常退出
ERR:
	fmt.Println(err)
}
