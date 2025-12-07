package models

import (
	api_model "goApiBoilerplate/models/api"
	envconfig_models "goApiBoilerplate/models/envconfig"
	pagination_model "goApiBoilerplate/models/pagination"
	user_model "goApiBoilerplate/models/user"
)

type (
	/* CONFIG */
	EnvConfig = envconfig_models.EnvConfig
	/* PAGINATION */
	Pagination = pagination_model.Pagination
	/* API */
	ApiResponse = api_model.APIResponse
	/* DOMAIN SPECIFIC */
	User = user_model.User
)
