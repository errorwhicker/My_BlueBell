package controller

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
	"web_app/logic"
	"web_app/models"
)

//跟社区相关的功能

func CommunityHandler(c *gin.Context) {
	//首页上有一个社区选择功能
	//这个功能需要展示所有的社区
	//所以需要先在数据库中查询到所有社区(community_id, community_name)
	//返回列表
	data, err := logic.GetCommunityList()
	if err != nil {
		zap.L().Error("logic.GetCommunityList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy) //不要把服务器端详细错误暴露给外部
		return
	}
	ResponseSuccess(c, data)
}

// CommunityDetailHandler 社区分类详情
func CommunityDetailHandler(c *gin.Context) {
	//获取社区id( 通过router层的路由"/community/:id"获取 )
	idStr := c.Param("id")
	var id int64
	var err error
	id, err = strconv.ParseInt(idStr, 10, 64)
	//前端传入的id格式不对，例如传入字母而不是数字
	if err != nil {
		zap.L().Error("strconv.ParseInt失败", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	var data *models.CommunityDetail
	//根据id获取社区详情信息(community_id, community_name, introduction, create_time)
	data, err = logic.GetCommunityDetail(id)
	if err != nil {
		zap.L().Error("logic.GetCommunityDetail failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}
