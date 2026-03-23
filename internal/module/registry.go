package module

import "fmt"

type Factory func() Module

var factories = map[string]Factory{}

func Register(name string, f Factory) {
	if _, exists := factories[name]; exists {
		panic(fmt.Sprintf("module %q already registered", name))
	}
	factories[name] = f
}

func Get(name string) (Factory, bool) {
	f, ok := factories[name]
	return f, ok
}

func Available() []string {
	names := make([]string, 0, len(factories))
	for name := range factories {
		names = append(names, name)
	}
	return names
}
