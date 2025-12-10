package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type GroupInfo struct {
	Id        int64           `gorm:"column:id;primaryKey;comment:自增id"`
	Uuid      string          `gorm:"column:uuid;type:varchar(32);uniqueIndex;not null;comment:群組唯一標識"`
	Name      string          `gorm:"column:name;type:varchar(20);not null;comment:群組名稱"`
	Notice    string          `gorm:"column:notice;type:varchar(500);comment:群公告"`
	Members   json.RawMessage `gorm:"column:member;type:json;comment:群成員列表"`
	MemberCnt int             `gorm:"column:member_cnt;default:1;comment:群成員數量"` //default 1 - owner
	OwnerId   string          `gorm:"column:owner_id;type:varchar(32);not null;comment:群主用戶uuid"`
	AddMode   int8            `gorm:"column:add_mode;default:0;comment:加群方式 0-自由加入 1-需要審核"`
	Avatar    string          `gorm:"column:avatar;type:varchar(255);default:/static/avatar/group_default.jpg;not null;comment:群組頭像"`
	Status    int8            `gorm:"column:status;default:0;comment:状态 0-正常 1-禁用 2-解散"`
	CreatedAt time.Time       `gorm:"column:created_at;type:datetime;index;not null;comment:創建時間"`
	UpdatedAt time.Time       `gorm:"column:updated_at;type:datetime;not null;comment:更新時間"`
	DeletedAt gorm.DeletedAt  `gorm:"column:deleted_at;index;comment:删除時間"`
}

func (GroupInfo) TableName() string {
	return "group_info"
}
