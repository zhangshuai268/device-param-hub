package model

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

func DefaultConfig() DBConfig {
	return DBConfig{
		Host:     "127.0.0.1",
		Port:     3306,
		User:     "root",
		Password: "123456",
		DBName:   "device_param_hub",
	}
}

type Param struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DeviceID  string    `gorm:"index;size:64" json:"deviceId"`
	Name      string    `gorm:"size:128" json:"name"`
	Label     string    `gorm:"size:128" json:"label"`
	Value     string    `gorm:"size:512" json:"value"`
	ValueType string    `gorm:"size:32" json:"valueType"` // string, int, float, bool
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type SendLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DeviceID  string    `gorm:"size:64" json:"deviceId"`
	MsgID     string    `gorm:"size:64" json:"msgId"`
	Status    string    `gorm:"size:32" json:"status"` // success, timeout, rejected
	Detail    string    `gorm:"size:512" json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

func InitDB(cfg DBConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	err = db.AutoMigrate(&Param{}, &SendLog{})
	if err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	return db, nil
}
