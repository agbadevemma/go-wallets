package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-wallets/internal/wallet/model"
	"github.com/yourusername/go-wallets/internal/wallet/service"
)

type WalletHandler struct {
	svc service.WalletService
}

func NewWalletHandler(s service.WalletService) *WalletHandler {
	return &WalletHandler{svc: s}
}

func (h *WalletHandler) GetMyWalletWallet(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.Error(errors.New("user_id not found"))
		return
	}

	wallet, err := h.svc.GetWalletByUserID(c.Request.Context(), userID.(string))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": wallet,
		"message": "success",
	})

}

func (h *WalletHandler) GetWalletByUserID(ctx context.Context, id string) (*model.Wallet, error) {
	return h.svc.GetWalletByUserID(ctx, id)
}
