package model

import (
	"database/sql"
	"time"
)

type Message struct {
	Id         int64        `gorm:"column:id;primaryKey;comment:自增id"`
	Uuid       string       `gorm:"column:uuid;type:char(64);not null;uniqueIndex;comment:消息uuid"`
	SessionId  string       `gorm:"column:session_id;type:char(64);not null;index;comment:會話uuid"`
	Type       int8         `gorm:"column:type;not null;comment:消息類型 0文本 1語音 2文件 3通話"`
	SendId     string       `gorm:"column:send_id;type:char(64);not null;index;comment:發送者uuid"`
	SendName   string       `gorm:"column:send_name;type:varchar(20);not null;comment:發送者名稱"`
	SendAvatar string       `gorm:"column:send_avatar;type:varchar(255);not null;comment:發送者頭像"`
	ReceiveId  string       `gorm:"column:receive_id;type:char(64);not null;index;comment:接收者uuid"`
	Content    string       `gorm:"column:content;type:text;comment:消息內容"`
	Url        string       `gorm:"column:url;type:char(255);comment:消息url"`
	FileType   string       `gorm:"column:file_type;type:char(10);comment:文件類型"`
	FileSize   string       `gorm:"column:file_size;type:char(20);comment:文件大小"`
	FileName   string       `gorm:"column:file_name;type:varchar(50);comment:文件名稱"`
	Status     int8         `gorm:"column:status;not null;comment:消息狀態 0未發送 1已發送"`
	CreatedAt  time.Time    `gorm:"column:created_at;type:datetime;not null;comment:創建時間"`
	SendAt     sql.NullTime `gorm:"column:send_at;type:datetime;comment:發送時間"`
	AVdata     string       `gorm:"column:av_data;comment:通話數據"`
}

func (Message) TableName() string {
	return "message"
}
