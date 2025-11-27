package sqlcdb

import (
	"chat_room/util"
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"testing"
	"time"
)

// ...

func TestQueries_CreateUser(t *testing.T) {
	loginTime := time.Now().UTC()
	arg := CreateUserParams{
		Username:       util.RandomUsername(),
		HashedPassword: util.RandomPassword(),
		Nickname:       sql.NullString{util.RandomUsernickname(), true},
		//PhoneNumber:    sql.NullString{util.RandomPhone(), true},
		Email: sql.NullString{util.RandomEmail(), true},
		//AvatarUrl:      sql.NullString{util.RandomAvatar(), true},
		//Bio:            sql.NullString{util.RandomBio(), true},
		LastLoginAt: sql.NullTime{loginTime, true},
	}

	//println(arg)
	if arg.Username == "jack" {
		println("测试arg定义成功")
	}
	user, err := testqueries.CreateUser(context.Background(), arg)
	if err != nil {
		println("NO!!1")
	}
	println("输出:")
	println("username:" + user.Username)
	println("password:" + user.HashedPassword)
	println("nickname:" + user.Nickname.String)
	println("email:" + user.Email.String)
}

//func TestQueries_UpdateUser_nickname(t *testing.T) {
//	uuidstr := "ee35722c-4526-4c14-b400-3ea06078b16d"
//	arg := UpdateUser_nicknameParams{
//		Nickname: sql.NullString{"jacky", true},
//		UserID:   uuid.MustParse(uuidstr),
//	}
//	testqueries.UpdateUser_nickname(context.Background(), arg)
//}
//func TestQueries_GetUserIDFromName(t *testing.T) {
//	arg := "svgvnq"
//	user, err := testqueries.GetUserIDFromName(context.Background(), arg)
//	if err != nil {
//
//	}
//	println(user.String())
//}
//func TestQueries_GetUser(t *testing.T) {
//	uuidstr := uuid.MustParse("3db5a07f-a473-4afe-b2e5-e04accbed3fd")
//	user, err := testqueries.GetUser(context.Background(), uuidstr)
//	if err != nil {
//	}
//	println(user.Nickname.String)
//}
//func TestQueries_DeleteUser(t *testing.T) {
//	uuidstr := uuid.MustParse("ee35722c-4526-4c14-b400-3ea06078b16d")
//	err := testqueries.DeleteUser(context.Background(), uuidstr)
//	if err != nil {
//	}
//
//}
//func TestQueries_ListUser(t *testing.T) {
//
//	arg := ListUserParams{
//		5,
//		5,
//	}
//	user, err := testqueries.ListUser(context.Background(), arg)
//	if err != nil {
//
//	}
//	println(user)
//}
