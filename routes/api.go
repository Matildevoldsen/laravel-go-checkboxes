package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/actions"
	"app/handlers/boards"
)

func API(route *routing.Router, _ *config.Config) {
	route.Get("/boards/{pattern}/{columns}", boards.Show).
		Where("pattern", routing.In(actions.Waves, actions.Tiles, actions.Diamonds)).
		Where("columns", routing.In("10", "20", "40"))
}
