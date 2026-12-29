package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/boards"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", boards.Index)
}
