package configuration

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

//go:embed lego.jsonschema.json
var content embed.FS

type EmbedLoader struct {
	jsonschema.FileLoader
}

func NewEmbedLoader() *EmbedLoader {
	return &EmbedLoader{}
}

func (f *EmbedLoader) Load(uri string) (any, error) {
	p, err := f.ToFile(uri)
	if err != nil {
		return nil, err
	}

	file, err := content.Open(filepath.Base(p))
	if err != nil {
		return nil, err
	}

	defer func() { _ = file.Close() }()

	return jsonschema.UnmarshalJSON(file)
}

func Verify(targetFile string) error {
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(NewEmbedLoader())
	compiler.DefaultDraft(jsonschema.Draft7)

	// The name is not used.
	schema, err := compiler.Compile("lego.jsonschema.json")
	if err != nil {
		return fmt.Errorf("compile schema: %w", err)
	}

	file, err := os.Open(targetFile)
	if err != nil {
		return fmt.Errorf("[%s] file open: %w", targetFile, err)
	}

	defer func() { _ = file.Close() }()

	var m any

	err = yaml.NewDecoder(file).Decode(&m)
	if err != nil {
		return fmt.Errorf("[%s] YAML decode: %w", targetFile, err)
	}

	return schema.Validate(m)
}
