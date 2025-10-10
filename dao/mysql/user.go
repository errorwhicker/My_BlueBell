package mysql

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"web_app/models"
)

const secret = "youDontKnowMyPasswordHaHa"

//dao层把需要的数据库操作封装成函数
//等待上层根据需求调用

// CheckUserExist 检查某用户名对应的用户是否已经存在/被占用
func CheckUserExist(username string) (err error) {
	sqlStr := "select count(user_id) from user where username = ?"
	var count int
	if err := db.Get(&count, sqlStr, username); err != nil {
		return err
	}
	//检测到数据库中已经存在同名的用户
	if count > 0 {
		return ErrorUserExist
	}
	return
}

// InsertUser 向数据库中插入一条新的用户记录
func InsertUser(user *models.User) (err error) {
	//密码加密(不能在数据库中存储明文密码)
	user.Password = encryptPassword(user.Password)
	//执行sql语句入库
	sqlStr := "insert into user(username,user_id,password) values(?,?,?)"
	_, err = db.Exec(sqlStr, user.Username, user.UserID, user.Password)
	return
}

// 密码加密
func encryptPassword(originPassword string) string {
	h := md5.New()
	h.Write([]byte(secret))
	return hex.EncodeToString(h.Sum([]byte(originPassword)))
}

func Login(user *models.User) (err error) {
	originPassword := user.Password //用户本次登陆时输入的密码
	sqlStr := "select user_id,username,password from user where username=?"
	//执行sqlStr这一个sql查询语句，并把结果放入user结构体实例
	err = db.Get(user, sqlStr, user.Username)
	if err == sql.ErrNoRows {
		return ErrorUserNotExist
	}
	if err != nil {
		return err
	}
	//判断“用户输入的的密码”是否与“根据用户名在数据库中查询出的密码”符合
	//注意这里的user.Password是被sqlStr执行覆盖后的结果(即用户注册时输入的密码)；originPassword是覆盖前取得的结果(登录时输入的密码)
	if user.Password != encryptPassword(originPassword) {
		return ErrorInvalidPassword
	}
	return
}

// GetUserById 根据id获取用户信息
func GetUserById(uid int64) (user *models.User, err error) {
	user = &models.User{}
	sqlStr := "select user_id,username from user where user_id=?"
	err = db.Get(user, sqlStr, uid)
	return
}
