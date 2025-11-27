package api

import (
	sqlcdb "chat_room/db/sqlcout"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"time"
)

const ServerAddress = "0.0.0.0:8080"

var jwtSecret = []byte("YOUR_SUPER_SECRET_KEY_HERE")

type Server struct {
	Store  *sqlcdb.Store
	router *gin.Engine
}

type UnifiedResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func NewServer(store *sqlcdb.Store) *Server {
	server := &Server{Store: store}
	router := gin.Default()
	router.POST("/auth/register", server.createUser)
	router.GET("/auth/register/:id", server.getUser)
	router.GET("/auth/register", server.listUser)
	router.GET("auth/login", server.LoginUser)
	server.router = router
	return server
}
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

func GenerateToken(userid uuid.UUID, username string) (string, error) {
	useridstr := userid.String()
	expirationTime := time.Now().Add(24 * time.Hour)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    ServerAddress,
		ExpiresAt: jwt.NewNumericDate(expirationTime),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Subject:   useridstr,
	})
	tokenstring, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}
	return tokenstring, nil
}
func GenerateDummyToken(userid uuid.UUID, username string) string {
	token, err := GenerateToken(userid, username)
	if err != nil {
		return "token generate error"
	}
	return token
}
