package parser

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

func UnmarshalYAMLStrict(data []byte, out any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(out); err != nil {
		return err
	}

	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("unexpected extra YAML document")
	}
	return nil
}
