package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/loans"
	"app/handlers/proposalacceptances"
	"app/handlers/proposalrejections"
	"app/handlers/proposals"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Resource("proposals", routing.Resource{
		Index:   proposals.Index,
		Store:   proposals.Store,
		Show:    proposals.Show,
		Update:  proposals.Update,
		Destroy: proposals.Destroy,
	})
	route.Post("/proposals/{proposal}/acceptance", proposalacceptances.Store)
	route.Post("/proposals/{proposal}/rejection", proposalrejections.Store)

	route.Resource("loans", routing.Resource{
		Index:   loans.Index,
		Show:    loans.Show,
		Update:  loans.Update,
		Destroy: loans.Destroy,
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
