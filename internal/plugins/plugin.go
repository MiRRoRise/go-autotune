package plugins

type Plugin interface {
	Name() string
	Start() error
	Stop() error
}


