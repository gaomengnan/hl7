package models

import "fmt"

var AppConfigure Configure

type Configure struct {
	Settings SettingsConfig `mapstructure:"settings"` // 嵌套的 settings
}
type SettingsConfig struct {
	Database DatabaseConfig `mapstructure:"mysql"`
}

type DatabaseConfig struct {
	DBType   string `mapstructure:"dbtype"`
	Host     string `mapstructure:"host"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Port     int    `mapstructure:"port"`
}

func (m *Configure) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8&parseTime=True&loc=Local", m.Settings.Database.Username, m.Settings.Database.Password, m.Settings.Database.Host, m.Settings.Database.Port)
}
