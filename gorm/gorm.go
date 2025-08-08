package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	types "gorm/types"
	"net/http"
)

type User struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

func main() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/ktt?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn))
	r := gin.Default()
	v1 := r.Group("/v1")
	usersRoutes := v1.Group("/users")
	usersRoutes.POST("/register", func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")
		email := c.PostForm("email")
		if isExist := db.Where("username=?", username).Find(&User{}); isExist.RowsAffected == 1 {
			c.JSON(0, types.Response{Code: 0, Msg: "该用户名已存在！"})
			return
		}
		if isCreated := db.Create(&User{Username: username, Password: password, Email: email}); isCreated.RowsAffected == 1 {
			c.JSON(http.StatusOK, types.Response{Code: http.StatusOK, Msg: "该用户名已存在！"})
			return
		}
		c.JSON(http.StatusBadGateway, types.Response{Code: http.StatusBadRequest, Msg: "服务器异常！"})
	})
	usersRoutes.POST("/login", func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")
		if result := db.Where("username=? and password=?", username, password).Find(&User{}); result.RowsAffected == 1 {
			c.JSON(http.StatusOK, types.Response{Code: http.StatusOK, Msg: "登陆成功"})
			return
		}
		c.JSON(http.StatusNotFound, types.Response{Code: http.StatusNotFound, Msg: "登陆失败！"})
	})
	usersRoutes.GET("/findAll", func(c *gin.Context) {
		var users []User
		if err := db.Find(&users).Error; err == nil {
			c.JSON(http.StatusOK, types.Response{Code: http.StatusOK, Msg: "查找成功", Data: users})
		}
	})
	r.Run()
}
