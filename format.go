package taragen

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v2"
)

const (
	ExtMarkdown = ".md"
	ExtTemplate = ".tmpl"
	ExtJSX      = ".jsx"
)

var Formats = map[string]PageParser{
	ExtMarkdown: &MarkdownParser{},
	ExtTemplate: &TemplateParser{},
	ExtJSX:      &JSXParser{},
}

type PageParser interface {
	Parse(p *Page) ([]byte, Data, error)
}

func SplitFrontmatter(src []byte) (Data, []byte, error) {
	if !bytes.Contains(src, []byte("---\n")) {
		return nil, src, nil
	}
	parts := bytes.SplitN(src, []byte("---\n"), 3)
	if len(parts) != 3 {
		return nil, nil, fmt.Errorf("invalid frontmatter: %d", len(parts))
	}

	var data Data
	if err := yaml.Unmarshal(parts[1], &data); err != nil {
		return nil, nil, err
	}
	for k, v := range data {
		data[k] = stringKeyed(v)
	}
	return data, parts[2], nil
}

// stringKeyed converts the map[interface{}]interface{} values yaml.v2 decodes
// nested maps to into map[string]any, at any depth and inside lists, so JSX
// reads them as objects like the top-level keys.
func stringKeyed(v any) any {
	switch v := v.(type) {
	case map[interface{}]interface{}:
		m := make(map[string]any, len(v))
		for k, e := range v {
			m[fmt.Sprint(k)] = stringKeyed(e)
		}
		return m
	case []any:
		for i, e := range v {
			v[i] = stringKeyed(e)
		}
	}
	return v
}
