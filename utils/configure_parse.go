package utils

import (
	"fmt"
	"path/filepath"

	"hl7/models"

	"github.com/spf13/viper"
)

func ParserConfigure() error {
	// 设置配置文件位置
	viper.SetConfigFile("config" + string(filepath.Separator) + "settings.yml")
	viper.SetConfigType("yml")
	// 读取文件
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("配置文件加载失败！, err:%s", err)
	}
	if err := viper.Unmarshal(&models.AppConfigure); err != nil {
		return err
	}
	return nil
}
