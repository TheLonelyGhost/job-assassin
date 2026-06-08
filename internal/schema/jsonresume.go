package schema

import (
	"bytes"
	_ "embed"
	"errors"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schema.json
var schemaBytes []byte

// ValidationError describes a single schema validation failure.
type ValidationError struct {
	Location string `json:"location"`
	Message  string `json:"message"`
}

var (
	compiledSchema *jsonschema.Schema
	compileOnce    sync.Once
)

func getSchema() *jsonschema.Schema {
	compileOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
		if err != nil {
			panic("schema: failed to unmarshal schema.json: " + err.Error())
		}
		c := jsonschema.NewCompiler()
		if err := c.AddResource("schema.json", doc); err != nil {
			panic("schema: failed to add schema resource: " + err.Error())
		}
		compiled, err := c.Compile("schema.json")
		if err != nil {
			panic("schema: failed to compile schema: " + err.Error())
		}
		compiledSchema = compiled
	})
	return compiledSchema
}

// Validate checks a JSON Resume document against the JSON Resume schema.
func Validate(body []byte) (bool, []ValidationError, error) {
	if len(body) == 0 {
		body = []byte("{}")
	}

	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		return false, nil, err
	}

	sch := getSchema()
	if err := sch.Validate(inst); err != nil {
		var verr *jsonschema.ValidationError
		if !errors.As(err, &verr) {
			return false, nil, err
		}
		basic := verr.BasicOutput()
		var errs []ValidationError
		for _, u := range basic.Errors {
			msg := ""
			if u.Error != nil {
				msg = u.Error.String()
			}
			errs = append(errs, ValidationError{
				Location: u.InstanceLocation,
				Message:  msg,
			})
		}
		return false, errs, nil
	}

	return true, nil, nil
}
