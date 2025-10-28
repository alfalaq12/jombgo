package registry

type Module struct {
	Name           string
	RegisterRoutes func()
}

var modules []Module

func Register(name string, register func()) {
	modules = append(modules, Module{
		Name:           name,
		RegisterRoutes: register,
	})
}

func List() []Module {
	return modules
}
