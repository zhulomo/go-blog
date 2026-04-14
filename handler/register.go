package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/response"
	"github.com/zhulomo/go-blog/service"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// @Summary 用户注册
// @Description 用户注册接口
// @Tags 用户
// @Accept json
// Produce json
// @Param data body RegisterRequest true "登录信息"
// Success 200 {object} map[string]string
// @Router /register [post]
func Register(c *gin.Context) {
	var req RegisterRequest

	//绑定JSON
	if err := c.ShouldBindJSON(&req); err != nil {

		c.Error(dto.AppError{
			Code: 400,
			Msg:  "invalid request",
		})
		c.Abort()
		return
	}

	user, err := service.Register(req.Username, req.Password)
	if err != nil {
		//utils.Error(c, 400, err.Error())
		c.Error(err)
		c.Abort()
		return
	}
	resp := UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}

	response.Success(c, gin.H{
		"user": resp,
	})

}
