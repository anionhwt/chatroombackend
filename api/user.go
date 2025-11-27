package api

import (
	sqlcdb "chat_room/db/sqlcout"
	"database/sql"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
	"time"
)

type UserResponseData struct {
	Userid        uuid.UUID `json:"userid"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Token         string    `json:"token"`
	Nickname      string    `json:"nickname"`
	Avatar        string    `json:"avatar"`
	Onlinestatus  string    `json:"onlinestatus"`
	Accountstatus string    `json:"accountstatus"`
	Systemrole    string    `json:"systemrole"`
	Resgistertime string    `json:"resgistertime"`
}
type createUserReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email" binding:"required"`
	nickname string `json:"nickname" binding:"-"`
}

func (server *Server) createUser(c *gin.Context) {
	var req createUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	lastlogintime := time.Now().UTC()
	arg := sqlcdb.CreateUserParams{
		Username:       req.Username,
		HashedPassword: req.Password,
		Email:          sql.NullString{req.Email, true},
		Nickname:       sql.NullString{req.nickname, false},
		LastLoginAt:    sql.NullTime{lastlogintime, true},
	}
	user, err := server.Store.CreateUser(c.Request.Context(), arg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	token := GenerateDummyToken(user.UserID, user.Username)
	responsedata := UserResponseData{
		Userid:        user.UserID,
		Username:      user.Username,
		Email:         user.Email.String,
		Token:         token,
		Nickname:      user.Nickname.String,
		Avatar:        user.AvatarUrl.String,
		Onlinestatus:  string(user.OnlineStatus.UserOnlineStatus),
		Accountstatus: string(user.AccountStatus.UserAccountStatus),
		Systemrole:    string(user.SystemRole.UserSystemRole),
		Resgistertime: user.RegisteredAt.String(),
	}
	c.JSON(http.StatusOK, UnifiedResponse{
		Code: 200,
		Msg:  "注册成功",
		Data: responsedata,
	})

}

type getUserReq struct {
	Userid string `uri:"id" binding:"required"`
}

func (server *Server) getUser(c *gin.Context) {
	var req getUserReq
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"uuid错误": err.Error()})
		return
	}
	userid, err1 := uuid.Parse(req.Userid)
	if err1 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err1.Error()})
		return
	}

	user, err := server.Store.GetUser(c.Request.Context(), userid)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	token := GenerateDummyToken(user.UserID, user.Username)
	responsedata := UserResponseData{
		Userid:        user.UserID,
		Username:      user.Username,
		Email:         user.Email.String,
		Token:         token,
		Nickname:      user.Nickname.String,
		Avatar:        user.AvatarUrl.String,
		Onlinestatus:  string(user.OnlineStatus.UserOnlineStatus),
		Accountstatus: string(user.AccountStatus.UserAccountStatus),
		Systemrole:    string(user.SystemRole.UserSystemRole),
		Resgistertime: user.RegisteredAt.String(),
	}
	c.JSON(http.StatusOK, UnifiedResponse{
		Code: 200,
		Msg:  "获取成功",
		Data: responsedata,
	})
}

type listUserReq struct {
	Pageid   int64 `form:"pageid" binding:"required,min=1"`
	Pagesize int64 `form:"pagesize" binding:"required,min=5,max=10"`
}

func (server *Server) listUser(c *gin.Context) {
	var req listUserReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"uuid错误": err.Error()})
		return
	}
	//userid, err1 := uuid.Parse(req.Userid)
	//if err1 != nil {
	//	c.JSON(http.StatusBadRequest, gin.H{"error": err1.Error()})
	//	return
	//}
	arg := sqlcdb.ListUserParams{
		Limit:  req.Pagesize,
		Offset: (req.Pageid - 1) * req.Pagesize,
	}
	users, err := server.Store.ListUser(c.Request.Context(), arg)
	if err != nil {
		//if err == sql.ErrNoRows {
		//	c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		//	return
		//}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	//token := GenerateDummyToken(user.UserID, user.Username)
	//responsedata := UserResponseData{
	//	Userid:        user.UserID,
	//	Username:      user.Username,
	//	Email:         user.Email.String,
	//	Token:         token,
	//	Nickname:      user.Nickname.String,
	//	Avatar:        user.AvatarUrl.String,
	//	Onlinestatus:  string(user.OnlineStatus.UserOnlineStatus),
	//	Accountstatus: string(user.AccountStatus.UserAccountStatus),
	//	Systemrole:    string(user.SystemRole.UserSystemRole),
	//	Resgistertime: user.RegisteredAt.String(),
	//}
	c.JSON(http.StatusOK, UnifiedResponse{
		Code: 200,
		Msg:  "获取成功",
		Data: users,
	})
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (server *Server) LoginUser(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := server.Store.GetUserIDFromName(c.Request.Context(), req.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

}
