package model

import (
	"time"

	"gorm.io/gorm"
)

type ContactApply struct {
	Id          int64          `gorm:"column:id;primaryKey;comment:自增id"`
	Uuid        string         `gorm:"column:uuid;type:varchar(32);uniqueIndex;comment:申請id"`
	UserId      string         `gorm:"column:user_id;type:varchar(32);index;not null;comment:申請人id"`
	ContactId   string         `gorm:"column:contact_id;type:varchar(32);index;not null;comment:被申請人id"`
	ContactType int8           `gorm:"column:contact_type;not null;comment:聯繫類型 0-用戶 1-群聊"`
	Status      int8           `gorm:"column:status;not null;comment:申請狀態 0-申請中 1-通過 2-拒絕 3-拉黑"`
	Message     string         `gorm:"column:message;type:varchar(100);comment:申請留言"`
	LastApplyAt time.Time      `gorm:"column:last_apply_at;type:datetime;not null;comment:最後申請時間"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;index;comment:删除時間"`
}

func (ContactApply) TableName() string {
	return "contact_apply"
}
