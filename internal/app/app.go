package app

type Deps struct {
}

type App struct {
	deps Deps
}

func New(d Deps) *App {
	return &App{deps: d}
}

func (a *App) Version() string {
	return "cli clipper 0.1.1"
}

func (a *App) File() string {
	return "cli file example"
}
