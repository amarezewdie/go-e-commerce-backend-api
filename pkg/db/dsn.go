package db

import (
	configmanager "e-commerce/internal/managers/config-manager"
	"fmt"
)

func GetMysqlDsn(config *configmanager.GlobalConfig) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", config.Database.DBHost, config.Database.DBPassword, config.Database.DBHost, config.Database.DBPort, config.Database.DBName)
}
