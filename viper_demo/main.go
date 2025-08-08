package main

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string
		Port int
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
	}
}

func loadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".") // 当前目录查找

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func main() {
	config, err := loadConfig()
	if err != nil {
		log.Fatalf("读取配置失败: %v", err)
	}

	fmt.Println("应用名:", config.App.Name)
	fmt.Println("数据库主机:", config.Database.Host)
	fmt.Println("端口:", config.Database.Host)
	fmt.Println("用户:", config.Database.User)
	fmt.Println("密码:", config.Database.Password)
}
