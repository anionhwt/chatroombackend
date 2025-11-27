postgres:
#创建容器
	docker run --name postgres12 -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=123456 -d postgres:18.0-alpine3.22

createdb:
#创建数据库
	docker exec -it postgres12 createdb --username=root --owner=root chat_room

dropdb:
#删除数据库
	docker exec -it postgres12 dropdb chat_room

migrateup:
#向前迁移数据库版本
	migrate -path db/migration -database "postgresql://root:123456@localhost:5432/chat_room?sslmode=disable" -verbose up

migratedown:
#迁移回滚数据库版本#
	migrate -path db/migration -database "postgresql://root:123456@localhost:5432/chat_room?sslmode=disable" -verbose down

migrateforce:
#强制将数据库回退到版本1
	migrate -database "postgresql://root:123456@localhost:5432/chat_room?sslmode=disable" -path "db/migration" force 1
sqlc:
	sqlc generate
test:
	go test -v -cover ./...
server:
	go run main.go
.PHONY: postgres createdb dropdb migrateup migratedown sqlc test server