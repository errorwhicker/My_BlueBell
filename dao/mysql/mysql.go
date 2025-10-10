package mysql

import (
	"fmt"
	_ "github.com/go-sql-driver/mysql" //别忘了这里的驱动导入
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
	"web_app/setting"
)

// 声明一个全局变量
var db *sqlx.DB

// Init 初始化连接
func Init(cfg *setting.MySQLConfig) (err error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DbName,
	)
	db, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		zap.L().Error("MySQL连接失败：", zap.Error(err))
		return
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	return
}

// Close 由于db首字母小写，不可在外部访问db.Close(),因此在这里封装一个公有方法
func Close() {
	_ = db.Close()
}
