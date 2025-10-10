package mysql

import (
	"database/sql"
	"errors"
	"go.uber.org/zap"
	"web_app/models"
)

func GetCommunityList() (communityList []*models.Community, err error) {
	sqlStr := "select community_id, community_name from community"
	if err = db.Select(&communityList, sqlStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			zap.L().Warn("db中community为空")
			err = nil
		}
	}
	return
}

func GetCommunityDetailByID(id int64) (*models.CommunityDetail, error) {
	communityDetail := new(models.CommunityDetail)
	var err error
	sqlStr := "select community_name,community_id,introduction,create_time from community where community_id = ?"
	if err = db.Get(communityDetail, sqlStr, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = ErrorInvalidID
		}
	}
	return communityDetail, err
}
