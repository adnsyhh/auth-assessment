package handlers

import (
	"net/http"

	"auth-assessment/services"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	Users *services.UserService
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	user, err := h.Users.FindByID(
		c.Request.Context(),
		userID.(string),
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}
