package dao

import (
	"fmt"
	"yuan_chat/internal/config"
	"yuan_chat/internal/model"
	"yuan_chat/pkg/zlog"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var GormDB *gorm.DB

func init() {
	config := config.GetConfig()
	host := config.MysqlConfig.Host
	port := config.MysqlConfig.Port
	user := config.MysqlConfig.User
	password := config.MysqlConfig.Password
	database := config.MysqlConfig.DatabaseName
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, database)
	var err error
	GormDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		zlog.Fatal(err.Error())
	}
	err = GormDB.AutoMigrate(&model.UserInfo{}, &model.GroupInfo{}, &model.UserContact{}, &model.Session{}, &model.ContactApply{}, &model.Message{})
	if err != nil {
		zlog.Fatal(err.Error())
	}
}
