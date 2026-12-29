package boards

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Index(*web.Request) *web.Response {
	return inertia.Render("Board", inertia.Props{"runtime": "Go", "total": actions.BoxCount})
}

func Show(r *web.Request) *web.Response {
	columns, err := r.PathInt("columns")
	if err != nil {
		return web.Fail(err)
	}

	start := time.Now()
	body := actions.GenerateBoard(r.PathValue("pattern"), int(columns))
	elapsed := time.Since(start)

	return &web.Response{
		Status: http.StatusOK,
		Body:   body,
		Header: http.Header{
			"Content-Type":  {"application/octet-stream"},
			"Cache-Control": {"no-store"},
			"Server-Timing": {fmt.Sprintf("grid;dur=%.3f", elapsed.Seconds()*1000)},
		},
	}
}
