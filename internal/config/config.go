package config

import (
	"log"
	"time"

	"github.com/BurntSushi/toml"
)

type MainConfig struct {
	AppName  string `toml:"appName"`
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	CertFile string `toml:"certFile"`
	KeyFile  string `toml:"keyFile"`
}

type MysqlConfig struct {
	Host         string `toml:"host"`
	Port         int    `toml:"port"`
	User         string `toml:"user"`
	Password     string `toml:"password"`
	DatabaseName string `toml:"databaseName"`
}

type RedisConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Password string `toml:"password"`
	DB       int    `toml:"db"`
}

type GoogleOAuthConfig struct {
	ClientID     string `toml:"clientID"`
	ClientSecret string `toml:"clientSecret"`
	RedirectURL  string `toml:"redirectURL"`
}

type AuthCodeConfig struct {
	AcessKeyId      string `toml:"acessKeyID"`
	AccessKeySecret string `toml:"accessKeySecret"`
	SignName        string `toml:"signName"`
	TemplateCode    string `toml:"templateCode"`
}

type LogConfig struct {
	LogPath string `toml:"logPath"`
}

type KafkaConfig struct {
	MessageMode string        `toml:"messageMode"`
	HostPort    string        `toml:"hostPort"`
	LoginTopic  string        `toml:"loginTopic"`
	LogoutTopic string        `toml:"logoutTopic"`
	ChatTopic   string        `toml:"chatTopic"`
	Partitions  int           `toml:"partitions"`
	Timeout     time.Duration `toml:"timeout"`
}

type StaticSrcConfig struct {
	StaticAvatarPath string `toml:"staticAvatarPath"`
	StaticFilePath   string `toml:"staticFilePath"`
}

type Config struct {
	MainConfig        MainConfig        `toml:"mainConfig"`
	MysqlConfig       MysqlConfig       `toml:"mysqlConfig"`
	RedisConfig       RedisConfig       `toml:"redisConfig"`
	GoogleOAuthConfig GoogleOAuthConfig `toml:"googleOAuthConfig"`
	AuthCodeConfig    AuthCodeConfig    `toml:"authCodeConfig"`
	LogConfig         LogConfig         `toml:"logConfig"`
	KafkaConfig       KafkaConfig       `toml:"kafkaConfig"`
	StaticSrcConfig   StaticSrcConfig   `toml:"staticSrcConfig"`
}

var config *Config

func LoadConfig() error {
	if _, err := toml.DecodeFile("configs/config.toml", config); err != nil {
		log.Fatal(err.Error())
		return err
	}

	return nil
}

func GetConfig() *Config {
	if config == nil {
		config = &Config{}
		LoadConfig()
	}
	return config
}
