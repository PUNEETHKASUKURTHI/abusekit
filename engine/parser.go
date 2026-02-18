package engine

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Step struct {
	Name     string            `yaml:"name"`
	Method   string            `yaml:"method"`
	Endpoint string            `yaml:"endpoint"`
	Headers  map[string]string `yaml:"headers"`
	JSONBody string            `yaml:"json_body"`
}

type Workflow struct {
	Name  string `yaml:"name"`
	Steps []Step `yaml:"steps"`
}

func LoadWorkflow(filepath string) (*Workflow, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var wf Workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return nil, err
	}

	return &wf, nil
}
