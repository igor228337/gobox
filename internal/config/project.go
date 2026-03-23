package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ProjectFile struct {
	Name    string   `yaml:"name"`
	Server  Server   `yaml:"server"`
	Modules []string `yaml:"modules"`
}

func LoadProject(path string) (*ProjectFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read project file: %w", err)
	}
	pf := &ProjectFile{
		Server: Server{Host: "0.0.0.0", Port: 8080},
	}
	if err := yaml.Unmarshal(data, pf); err != nil {
		return nil, fmt.Errorf("parse project file: %w", err)
	}
	return pf, nil
}

func (p *ProjectFile) Save(path string) error {
	data, err := yaml.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal project file: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}

func (p *ProjectFile) HasModule(name string) bool {
	for _, m := range p.Modules {
		if m == name {
			return true
		}
	}
	return false
}

func (p *ProjectFile) AddModule(name string) {
	if !p.HasModule(name) {
		p.Modules = append(p.Modules, name)
	}
}

func (p *ProjectFile) RemoveModule(name string) {
	for i, m := range p.Modules {
		if m == name {
			p.Modules = append(p.Modules[:i], p.Modules[i+1:]...)
			return
		}
	}
}
