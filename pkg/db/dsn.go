package db

import (
	configmanager "e-commerce/internal/managers/config-manager"
	"fmt"
)

func GetMysqlDsn(cfg *configmanager.GlobalConfig) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)
}
