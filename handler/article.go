package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/repository"
	"github.com/zhulomo/go-blog/response"
	"github.com/zhulomo/go-blog/service"
)

func getIDParam(c *gin.Context) (uint, error) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func getUserID(c *gin.Context) (uint, error) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, dto.AppError{Code: 401, Msg: "user not loggin"}
	}

	userID, ok := val.(uint)
	if !ok {
		return 0, dto.AppError{Code: 500, Msg: "userID type error"}
	}

	return userID, nil
}

func CreateArticle(c *gin.Context) {
	var req dto.CreateArticle

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(dto.AppError{
			Code: 400,
			Msg:  "invalid request",
			Err:  err,
		})
		c.Abort()
		return
	}
	userID, _ := getUserID(c)
	if err := service.CreateArticle(userID, req); err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	response.Success(c, nil)
}

func UpdateArticle(c *gin.Context) {
	var req dto.UpdateArticle
	id, _ := getIDParam(c)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(dto.AppError{
			Code: 400,
			Msg:  "invalid request",
			Err:  err,
		})
		c.Abort()
		return
	}
	err := service.UpdateArticle(id, req)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	response.Success(c, nil)
}

func DeleteArticle(c *gin.Context) {
	id, _ := getIDParam(c)
	if err := repository.DeleteArticle(id); err != nil {
		c.Error(err)
		return
	}

	response.Success(c, nil)
}
