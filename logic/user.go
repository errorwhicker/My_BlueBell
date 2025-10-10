package logic

import (
	"web_app/dao/mysql"
	"web_app/models"
	"web_app/pkg/jwt"
	"web_app/pkg/snowflake"
)

//logic层存放业务逻辑

func SignUp(p *models.ParamSignUp) (err error) {
	//判断用户是否存在
	if err = mysql.CheckUserExist(p.Username); err != nil {
		return
	}
	//生成UID
	userID := snowflake.GenID()
	//构造一个User实例
	user := &models.User{
		Username: p.Username,
		UserID:   userID,
		Password: p.Password,
	}
	//存入数据库
	err = mysql.InsertUser(user)
	if err != nil {
		return
	}
	return
}

func Login(p *models.ParamLogin) (user *models.User, err error) {
	user = &models.User{
		Username: p.Username,
		Password: p.Password,
	}
	//通过dao层查到了用户信息并存入user结构体实例，现可通过user拿到用户数据
	if err = mysql.Login(user); err != nil {
		return nil, err
	}
	//生成JWT
	token, err := jwt.GenToken(user.UserID, user.Username)
	if err != nil {
		return nil, err
	}
	user.Token = token
	return user, nil
}
