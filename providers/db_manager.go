package providers

import (
	"fmt"
	"pkg/core/util/config"
	"sync"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// systemDSN := "root:123456@tcp(127.0.0.1:3306)/debug_db_system?charset=utf8mb4&parseTime=True&loc=Local"

type DBManager struct {
	SystemDB *gorm.DB // debug_db_system
	siteDBs  sync.Map // 缓存各 site 的连接
}

type Site struct {
	SiteID   int      `gorm:"column:site_id"`
	SiteNo   string   `gorm:"column:site_no"`
	DBName   string   `gorm:"column:db_name"`
	IsMain   int      `gorm:"column:is_main"`
	Instance *gorm.DB `gorm:"-"`
}

func dns_string(dbName string) string {
	m := config.MysqlDatabaseConfig
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8&parseTime=True&loc=Local&timeout=5s",
		m.Username, m.Password, m.Host, m.Port, dbName,
	)
}

var (
	manager *DBManager
	once    sync.Once
)

// GetDBManager 对外公有方法，其他包可以调用
func GetDBManager() (*DBManager, error) {
	var err error
	once.Do(func() {
		manager, err = newDBManager() // 仍然是包内私有构造
	})
	if manager == nil {
		return nil, err
	}
	return manager, err
}

// 初始化系统库
func newDBManager() (*DBManager, error) {
	dbName := viper.GetString("settings.application.mode") + "_db_system"
	sysDB, err := connect(dns_string(dbName))
	if err != nil {
		return nil, fmt.Errorf("connect system db failed: %w", err)
	}
	return &DBManager{SystemDB: sysDB}, nil
}

func (m *DBManager) GetSites() (sites []Site, err error) {
	err = m.SystemDB.Table("sys_site").Select("site_id, site_no, db_name, is_main").Find(&sites).Error
	if err != nil {
		return
	}

	for i, site := range sites {
		if site.SiteNo == "system" {
			continue
		}
		_v, ok := m.siteDBs.Load(site.SiteNo)
		if ok && _v != nil && _v.(*gorm.DB) != nil {
			sites[i].Instance = _v.(*gorm.DB)
			continue
		}
		con, err := connect(dns_string(site.DBName))
		if err != nil {
			return sites, fmt.Errorf("connect site db failed: %w", err)
		}
		m.siteDBs.Store(site.SiteNo, con)
		sites[i].Instance = con
	}
	return
}

func connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
