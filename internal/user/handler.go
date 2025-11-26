package user

import (
	"api-profile/internal/models"
	"api-profile/internal/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Create(c *gin.Context) {
	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, 400, err.Error())
		return
	}

	if err := h.service.Create(&input); err != nil {
		utils.ErrorResponse(c, 500, err.Error())
		return
	}

	utils.SuccessResponse(c, 201, input)
}

func (h *Handler) List(c *gin.Context) {
	users, err := h.service.List()
	if err != nil {
		utils.ErrorResponse(c, 500, err.Error())
		return
	}

	utils.SuccessResponse(c, 200, users)
}
