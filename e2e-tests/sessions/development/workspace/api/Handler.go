package api

type Handler interface {
	Serve() error
}
