package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Resource("tasks", routing.Resource{
		Index:   tasks.Index,
		Store:   tasks.Store,
		Show:    tasks.Show,
		Update:  tasks.Update,
		Destroy: tasks.Destroy,
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
