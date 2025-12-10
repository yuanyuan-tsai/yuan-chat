package model

import (
	"time"

	"gorm.io/gorm"
)

type UserContact struct {
	Id          int64          `gorm:"column:id;primaryKey;comment:自增id"`
	UserId      string         `gorm:"column:user_id;type:varchar(32);index;not null;comment:用戶唯一id"`
	ContactId   string         `gorm:"column:contact_id;type:varchar(32);index;not null;comment:對應聯繫id"`
	ContactType int8           `gorm:"column:contact_type;not null;comment:聯繫類型 0-用戶 1-群聊"`
	Staus       int8           `gorm:"column:status;not null;comment:联系状态 0-正常 1-拉黑 2-被拉黑 3-删除好友 4-被删除好友 5-被禁言 6-退出群聊 7-被踢出群聊"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:datetime;not null;comment:創建時間"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:datetime;not null;comment:更新時間"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index;comment:删除時間"`
}

func (UserContact) TableName() string {
	return "user_contact"
}
