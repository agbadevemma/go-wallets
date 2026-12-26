package handler

import (
	"net/http"

	customError "github.com/yourusername/go-wallets/internal/errors"
	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-wallets/internal/users/model"
	"github.com/yourusername/go-wallets/internal/users/service"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{svc: service}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req model.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(customError.NewAppError(http.StatusBadRequest, "INVALID_INPUT", err.Error()))
		return
	}
	user, err := h.svc.Register(c, req);
	if  err != nil {
			c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user registered successfully", "data": user})
}


func (h *UserHandler) UpdateProfile(c *gin.Context) {
	id := c.Param("id")
	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(customError.NewAppError(http.StatusBadRequest, "INVALID_INPUT", err.Error()))
		return
	}
	if err := h.svc.UpdateProfile(c, id, req); err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user profile updated successfully"})
}


func (h *UserHandler) Login (c *gin.Context) {
	var req model.LoginRequest
	if err:= c.ShouldBind(&req); err!=nil{
		c.Error(customError.NewAppError(http.StatusBadRequest, "INVALID_INPUT", err.Error()))
		return 
	}
	resp, err:=h.svc.Login(c.Request.Context(), req)
	if err!= nil{
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}


func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.Error(customError.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "user not authenticated"))
		return
	}

	user, err := h.svc.GetProfile(c.Request.Context(), userID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}