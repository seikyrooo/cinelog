package controllers

import (
	"cinelog-api/database"
	"cinelog-api/models"
)

// countBy counts rows of model per value of column, for the given ids, in one
// query. Ids with no rows are missing from the map and read as zero. column is
// always a constant from the caller, never user input.
func countBy(model interface{}, column string, ids []uint) map[uint]int64 {
	out := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return out
	}
	var rows []struct {
		GroupID uint
		Total   int64
	}
	database.DB.Model(model).
		Select(column+" AS group_id, count(*) AS total").
		Where(column+" IN ?", ids).
		Group(column).
		Scan(&rows)
	for _, r := range rows {
		out[r.GroupID] = r.Total
	}
	return out
}

// followedBy says which of ids the user follows, in one query.
func followedBy(userID uint, ids []uint) map[uint]bool {
	out := make(map[uint]bool)
	if userID == 0 || len(ids) == 0 {
		return out
	}
	var following []uint
	database.DB.Model(&models.UserFollow{}).
		Where("follower_user_id = ? AND following_user_id IN ?", userID, ids).
		Pluck("following_user_id", &following)
	for _, id := range following {
		out[id] = true
	}
	return out
}
