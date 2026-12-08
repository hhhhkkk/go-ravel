package data

import (
	"sync"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func getSqllite() gorm.Dialector {
	db := sync.OnceValue(func() gorm.Dialector {
		return sqlite.Open("./data.db")
	})()
	return db
}
