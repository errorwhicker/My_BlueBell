package logic

import (
	"go.uber.org/zap"
	"web_app/dao/mysql"
	"web_app/dao/redis"
	"web_app/models"
	"web_app/pkg/snowflake"
)

func CreatePost(post *models.Post) (err error) {
	//雪花算法生成post帖子id
	post.ID = snowflake.GenID()
	//调用dao层操作数据库
	err = mysql.CreatePost(post)
	if err != nil {
		return err
	}
	err = redis.CreatePost(post.ID)
	return
}

// GetPostByID 根据帖子id返回帖子详情
// 根据数据库查询并组合需要的信息
func GetPostByID(pid int64) (data *models.ApiPostDetail, err error) {
	data = new(models.ApiPostDetail)
	//查询帖子信息
	post, err := mysql.GetPostDetailByID(pid)
	if err != nil {
		zap.L().Error("mysql.GetPostDetailByID(pid) failed", zap.Error(err))
		return
	}
	//除帖子基础信息，还需作者信息
	user, err := mysql.GetUserById(post.AuthorID)
	if err != nil {
		zap.L().Error("mysql.GetUserById(post.AuthorID) failed", zap.Error(err))
		return
	}
	//还需社区信息
	community, err := mysql.GetCommunityDetailByID(post.CommunityID)
	if err != nil {
		zap.L().Error("mysql.GetCommunityDetailByID(post.CommunityID) failed", zap.Error(err))
		return
	}
	//最后拼接所需的数据
	data.Post = post
	data.AuthorName = user.Username
	data.CommunityDetail = community
	return
}

func GetPostList(page int64, size int64) (data []*models.ApiPostDetail, err error) {
	posts, err := mysql.GetPostList(page, size)
	data = make([]*models.ApiPostDetail, 0, len(posts))
	if err != nil {
		zap.L().Error("mysql.GetPostList() failed", zap.Error(err))
		return
	}
	for _, post := range posts {
		user, err := mysql.GetUserById(post.AuthorID)
		if err != nil {
			continue
		}
		community, err := mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			continue
		}
		postDetail := &models.ApiPostDetail{
			Post:            post,
			AuthorName:      user.Username,
			CommunityDetail: community,
		}
		data = append(data, postDetail)

	}
	return
}

func GetPostList2(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	// 去redis查询id列表
	ids, err := redis.GetPostIDsInOrder(p)
	if err != nil {
		return
	}
	if len(ids) == 0 {
		zap.L().Warn("redis.GetPostIDsInOrder(p)查询到0个id")
		return
	}
	// 根据id去mysql数据库查询详细信息
	posts, err := mysql.GetPostListByIDs(ids)
	if err != nil {
		return
	}
	//将帖子的作者以及分区信息查询出来并填充到帖子中
	for _, post := range posts {
		user, err := mysql.GetUserById(post.AuthorID)
		if err != nil {
			continue
		}
		community, err := mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			continue
		}
		postDetail := &models.ApiPostDetail{
			Post:            post,
			AuthorName:      user.Username,
			CommunityDetail: community,
		}
		data = append(data, postDetail)

	}
	return
}
