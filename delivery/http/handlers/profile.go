package handlers

import (
	"net/http"
	"profile-service/application/usecases"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	getProfileUseCase *usecases.GetProfileUseCase
}

func NewProfileHandler(getProfileUseCase *usecases.GetProfileUseCase) *ProfileHandler {
	return &ProfileHandler{
		getProfileUseCase: getProfileUseCase,
	}
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	id := c.Param("id")

	profile, err := h.getProfileUseCase.Execute(c.Request.Context(), id)
	if err != nil {
		if err == usecases.ErrInvalidUUID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid uuid format"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, profile)
}
