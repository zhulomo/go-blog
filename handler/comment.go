package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/response"
	"github.com/zhulomo/go-blog/service"
)

// ListComments 返回某篇文章下的评论列表。
func ListComments(c *gin.Context) {
	articleID, err := getIDParam(c)
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid article id", Err: err})
		c.Abort()
		return
	}

	result, err := service.ListComments(articleID)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	response.Success(c, result)
}

// CreateComment 为文章新增评论或回复。
func CreateComment(c *gin.Context) {
	articleID, err := getIDParam(c)
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid article id", Err: err})
		c.Abort()
		return
	}

	var req dto.CreateComment
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid request", Err: err})
		c.Abort()
		return
	}

	// 评论作者来自当前登录用户。
	userID, err := getUserID(c)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	result, err := service.CreateComment(articleID, userID, req)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	response.Success(c, result)
}

// DeleteComment 删除评论，service 层会校验本人或 admin 权限。
func DeleteComment(c *gin.Context) {
	commentID, err := getIDParam(c)
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid comment id", Err: err})
		c.Abort()
		return
	}

	userID, err := getUserID(c)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	if err := service.DeleteComment(commentID, userID, getRole(c)); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	response.Success(c, nil)
}
