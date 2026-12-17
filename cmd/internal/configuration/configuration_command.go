package configuration

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Command struct {
	Run       string   `yaml:"run,omitempty"`
	Arguments []string `yaml:"arguments,omitempty"`

	// legacy is true when the command was defined as a string.
	legacy bool
}

func (c *Command) IsEmpty() bool {
	return c == nil || c.Run == ""
}

func (c *Command) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		var cmdline string

		err := node.Decode(&cmdline)
		if err != nil {
			return err
		}

		parts := strings.Fields(cmdline)
		if len(parts) > 0 {
			c.Run = parts[0]
			c.Arguments = parts[1:]
		}

		c.legacy = true

		return nil

	case yaml.MappingNode:
		type plain Command

		return node.Decode((*plain)(c))

	default:
		return fmt.Errorf("line %d: command must be a string or an object", node.Line)
	}
}
