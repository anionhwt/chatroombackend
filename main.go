package main

import (
	"chat_room/api"
	sqlcdb "chat_room/db/sqlcout"
	"chat_room/util"
	"database/sql"
	_ "github.com/lib/pq"
	"log"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("Load config file error:", err)

	}
	conn, err := sql.Open(config.DBDrive, config.DBSource)
	if err != nil {
		log.Fatal("数据库打开错误:", err)
	}
	store := sqlcdb.NewStore(conn)
	server := api.NewServer(store)
	err = server.Start(config.ServerAddress)
	if err != nil {
		log.Fatal("不能打开服务器:", err)
	}

	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			log.Printf("警告：关闭数据库连接失败: %v", closeErr)
		}
	}()
	if err = conn.Ping(); err != nil {
		log.Fatal("数据库连接未通过 Ping 检查:", err)
	}

}
