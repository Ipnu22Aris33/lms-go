
package app

import "net/http"

type App struct {
    Handler http.Handler
}

func New() *App {
    return &App{
        Handler: NewRoutes(),
    }
}
