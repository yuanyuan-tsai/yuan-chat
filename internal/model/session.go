package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type Session struct {
	Id            int64          `gorm:"column:id;primaryKey;comment:自增id"`
	Uuid          string         `gorm:"column:uuid;type:varchar(32);uniqueIndex;comment:會話uuid"`
	SendId        string         `gorm:"column:send_id;type:varchar(32);index;not null;comment:創建會話人id"`
	ReceiveId     string         `gorm:"column:receive_id;type:varchar(32);index;not null;comment:接收會話人id"` // 用戶id或群組id
	ReceiveName   string         `gorm:"column:receive_name;type:varchar(20);not null;comment:接收會話人名稱"`
	Avatar        string         `gorm:"column:avatar;type:varchar(255);default:/static/avatar/default.jpg;not null;comment:頭像"`
	LastMessage   string         `gorm:"column:last_message;type:text;comment:最新的消息"`
	LastMessageAt sql.NullTime   `gorm:"column:last_message_at;type:datetime;comment:最新消息時間"`
	CreatedAt     time.Time      `gorm:"column:created_at;type:datetime;index;comment:創建時間"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;index;comment:刪除時間"`
}

func (Session) TableName() string {
	return "session"
}
