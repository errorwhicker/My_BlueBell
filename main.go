package main

import (
	"fmt"
	"go.uber.org/zap"
	"web_app/controller"
	"web_app/dao/mysql"
	"web_app/dao/redis"
	"web_app/logger"
	"web_app/pkg/snowflake"
	"web_app/router"
	"web_app/setting"
)

// GoWeb开发模板
func main() {
	// 通过os.Args[1]来访问配置文件，防止因绝对/相对路径不明确导致的错误
	//if len(os.Args) < 2 {
	//	return
	//}
	//if err := setting.Init(os.Args[1]); err != nil {
	//	fmt.Printf("加载配置文件失败！\nerr:%v\n", err)
	//	return
	//}

	//1.加载配置文件
	configFile := "./conf/config.yaml" // 默认路径
	if err := setting.Init(configFile); err != nil {
		fmt.Printf("加载配置文件失败！\nerr:%v\n", err)
		return
	}

	//2.日志初始化
	if err := logger.Init(setting.Conf.LogConfig, setting.Conf.Mode); err != nil {
		fmt.Printf("日志初始化失败！\nerr:%v\n", err)
		return
	}
	defer zap.L().Sync()
	zap.L().Debug("logger初始化成功！")

	//3.初始化MySQL
	if err := mysql.Init(setting.Conf.MySQLConfig); err != nil {
		fmt.Printf("MySQL初始化失败！\nerr:%v\n", err)
		return
	}
	defer mysql.Close()

	//4.初始化Redis
	if err := redis.Init(setting.Conf.RedisConfig); err != nil {
		fmt.Printf("Redis初始化失败！\nerr:%v\n", err)
		return
	}
	defer redis.Close()

	//初始化雪花算法
	if err := snowflake.Init(setting.Conf.StartTime, setting.Conf.MachineID); err != nil {
		fmt.Printf("雪花算法初始化ID配置失败！\nerr:%v\n", err)
		return
	}

	//初始化gin内置校验器使用的翻译器
	if err := controller.InitTrans("zh"); err != nil {
		fmt.Printf("翻译器初始化失败！\nerr:%v\n", err)
		return
	}
	//5.注册路由
	r := router.SetupRouter(setting.Conf.Mode)
	err := r.Run(fmt.Sprintf(":%d", setting.Conf.Port))
	if err != nil {
		fmt.Printf("路由启动失败！\nerr:%v\n", err)
		return
	}
	fmt.Println("------项目运行完毕------")
}
