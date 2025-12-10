package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type UserInfo struct {
	Id             int64          `gorm:"column:id;primaryKey;comment:自增id"`
	Uuid           string         `gorm:"column:uuid;type:varchar(64);uniqueIndex;comment:用戶唯一id"`
	Nickname       string         `gorm:"column:nickname;type:varchar(20);not null;comment:暱稱"`
	Telephone      string         `gorm:"column:telephone;type:char(11);index;comment:電話"`
	Email          string         `gorm:"column:email;type:varchar(255);uniqueIndex;comment:郵箱"`
	EmailVerified  bool           `gorm:"column:email_verified;type:tinyint(1);default:0;comment:郵箱是否驗證"`
	Avatar         string         `gorm:"column:avatar;type:varchar(255);default:/static/avatar/default.jpg;not null;comment:頭像"`
	OauthProvider  string         `gorm:"column:oauth_provider;type:varchar(30);uniqueIndex:ux_user_provider;comment:第三方提供者"`
	ProviderId     string         `gorm:"column:provider_id;type:varchar(100);uniqueIndex:ux_user_provider;comment:第三方用戶id"`
	ProviderAvatar string         `gorm:"column:provider_avatar;type:char(255);comment:第三方頭像"`
	Gender         int8           `gorm:"column:gender;comment:性別 0-男 1-女"`
	Signature      string         `gorm:"column:signature;type:varchar(100);comment:個性簽名"`
	Password       string         `gorm:"column:password;type:varchar(255);not null;comment:密碼（建議雜湊存儲）"`
	Birthday       string         `gorm:"column:birthday;type:char(8);comment:生日"`
	CreatedAt      time.Time      `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;comment:删除时间"`
	LastOnlineAt   sql.NullTime   `gorm:"column:last_online_at;type:datetime;comment:最後上線時間"`
	LastOfflineAt  sql.NullTime   `gorm:"column:last_offline_at;type:datetime;comment:最後下線時間"`
	IsAdmin        int8           `gorm:"column:is_admin;not null;comment:是否為管理員 0-否 1-是"`
	Status         int8           `gorm:"column:status;index;not null;comment:用戶狀態 0-正常 1-禁用"`
}

func (UserInfo) TableName() string {
	return "user_info"
}
