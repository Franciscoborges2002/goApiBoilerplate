package controller

import (
	"goApiBoilerplate/dtos"
	"goApiBoilerplate/models"
	"goApiBoilerplate/services"
	"goApiBoilerplate/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Wire this to your DI/container as you do for other controllers.
type UserController struct {
	Service *services.UserService
}

func NewUserController(s *services.UserService) *UserController {
	return &UserController{Service: s}
}

// GET /websites/:identification
func (ctrl *UserController) GetById(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		utils.Error(ctx, http.StatusBadRequest, "missing id, it must be either id or website url")
		return
	}

	user, err := ctrl.Service.GetById(ctx, id)
	if err != nil {
		utils.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, "user found", user)
}

func (ctrl *UserController) GetList(ctx *gin.Context) {
	page := utils.ParseIntDefault(ctx.Query("page"), 0)
	pageSize := utils.ParseIntDefault(ctx.Query("page_size"), 50)

	users, pagination, err := ctrl.Service.GetList(ctx, models.Pagination{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		utils.Error(ctx, http.StatusInternalServerError, "")
		return
	}

	utils.SuccessList(ctx, "Users found", users, pagination)
}

func (ctrl *UserController) Create(ctx *gin.Context) {
	var in dtos.UserCreationUpdateDto
	if err := ctx.ShouldBindJSON(&in); err != nil {
		utils.Error(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := ctrl.Service.Create()
	if err != nil {
		utils.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessCreated(ctx, "Website found", user)
}
