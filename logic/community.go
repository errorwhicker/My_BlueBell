package logic

import (
	"web_app/dao/mysql"
	"web_app/models"
)

func GetCommunityList() ([]*models.Community, error) {
	//查询到所有的community并返回
	return mysql.GetCommunityList()
}

func GetCommunityDetail(id int64) (data *models.CommunityDetail, err error) {
	//根据ID查询对应社区的详情信息
	return mysql.GetCommunityDetailByID(id)
}
