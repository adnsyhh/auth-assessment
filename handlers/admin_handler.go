package handlers

import (
	"net/http"

	"auth-assessment/services"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	Users    *services.UserService
	Sessions *services.SessionService
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.Users.ListUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve users",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

func (h *AdminHandler) ForceLogout(c *gin.Context) {
	userID := c.Param("id")

	if _, err := h.Users.FindByID(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	if err := h.Sessions.RevokeAllUserSessions(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to revoke user sessions",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "All user sessions have been revoked",
	})
}
