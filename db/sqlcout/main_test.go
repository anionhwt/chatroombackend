package sqlcdb

import (
	"chat_room/util"
	"database/sql"
	// 导入驱动，但使用下划线避免直接调用其函数
	_ "github.com/lib/pq"
	"log"
	"os"
	"testing"
)

// ------------------------------------------
// 修正后的全局变量
// ------------------------------------------

// testDB 存储数据库连接，供 defer 关闭使用
var testDB *sql.DB

// testqueries 存储 sqlc 生成的 Queries 实例
var testqueries *Queries

func TestMain(m *testing.M) {
	config, err := util.LoadConfig("../..")
	if err != nil {
		log.Fatal("Load config file error:", err)
	}

	// 1. 打开数据库连接
	// 将结果赋值给全局变量 testDB
	testDB, err := sql.Open(config.DBDrive, config.DBSource)
	if err != nil {
		log.Fatal("不能连接到数据库:", err)
	}

	// 2. 确保在程序退出前关闭数据库连接
	// 这是一个关键的修正，用于防止资源泄露
	defer func() {
		if closeErr := testDB.Close(); closeErr != nil {
			log.Printf("警告：关闭数据库连接失败: %v", closeErr)
		}
	}()

	// 3. 检查连接是否可用
	if err = testDB.Ping(); err != nil {
		log.Fatal("数据库连接未通过 Ping 检查:", err)
	}

	// 4. 使用连接初始化 sqlc 生成的 Queries 结构体
	// 注意：由于 testDB 实现了 DBTX 接口（假设 sqlc.yaml 配置正确），New(testDB) 是合法的
	testqueries = New(testDB)

	// 5. 运行所有测试并退出
	os.Exit(m.Run())
}
