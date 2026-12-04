package database

import (
	"fmt"

	"github.com/gofiber/fiber/v3/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB


type DBConn struct {
	host string
	port int
    username string
	password string
	dbName string
}

var (
	Base  = &DBConn{
		dbName: "postgres",
		host: "192.168.1.100",
		port: 5432,
		username: "postgres",
		password: "password",
		
	}

	DBList = [...]*DBConn{Base}
	DBMap = make(map[string]*gorm.DB, len(DBList))
)

func Init() {
	for _, conn := range DBList {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
			conn.host, conn.username, conn.password, conn.dbName, conn.port,
		)

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatal("failed to connect database %s:%d %s", conn.host, conn.port, conn.dbName)
		}
		DBMap[conn.dbName] = db
	}
}

func NewDB() *gorm.DB {
    return DBMap[Base.dbName]
}

func ChooseDB(conn *DBConn) *gorm.DB {
    return DBMap[conn.dbName]
}
