package models

type User struct {
	Username string `db:"username"`
	UserID   int64  `db:"user_id"`
	Password string `db:"password"`
	Token    string //注意数据库里面没有这个字段
}
