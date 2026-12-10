package cmdutils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"
)

// stdin is the file name that stands for the standard input.
const stdin = "-"

// PrintMessage writes a resource in the format the user asked for: YAML by
// default and JSON with --output-format json. Both use the representation
// of the Dialogflow CX REST API, so the output of a get command can be
// edited and passed back to a create or update command.
func PrintMessage(w io.Writer, msg proto.Message) error {
	value, err := toValue(msg)
	if err != nil {
		return err
	}
	return printValue(w, value)
}

// PrintMessages writes a list of resources. In the text format it is a
// table of display names and resource names, and with --output-format json
// it is a JSON array of the resources.
func PrintMessages[T cxpkg.Message](w io.Writer, msgs []T) error {
	if global.Output == "json" {
		values := make([]any, 0, len(msgs))
		for _, msg := range msgs {
			value, err := toValue(msg)
			if err != nil {
				return err
			}
			values = append(values, value)
		}
		return printJSON(w, values)
	}

	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	withDisplayName := false
	for _, msg := range msgs {
		if cxpkg.DisplayName(msg) != "" {
			withDisplayName = true
			break
		}
	}

	if withDisplayName {
		fmt.Fprintln(table, "DISPLAY NAME\tNAME")
	} else {
		fmt.Fprintln(table, "NAME")
	}
	for _, msg := range msgs {
		if withDisplayName {
			fmt.Fprintf(table, "%s\t%s\n", cxpkg.DisplayName(msg), msg.GetName())
		} else {
			fmt.Fprintln(table, msg.GetName())
		}
	}
	return table.Flush()
}

// ReadMessage fills msg with the resource stored in a JSON or YAML file.
// The file uses the representation of the Dialogflow CX REST API. The file
// name "-" reads the standard input.
func ReadMessage(file string, msg proto.Message) error {
	var (
		content []byte
		err     error
	)
	if file == stdin {
		content, err = io.ReadAll(os.Stdin)
	} else {
		content, err = os.ReadFile(file)
	}
	if err != nil {
		return err
	}

	// YAML is a superset of JSON, so one decoder reads both formats.
	var value any
	if err := yaml.Unmarshal(content, &value); err != nil {
		return fmt.Errorf("%s is not valid JSON or YAML: %w", file, err)
	}
	asJSON, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%s is not valid JSON or YAML: %w", file, err)
	}
	if err := protojson.Unmarshal(asJSON, msg); err != nil {
		return fmt.Errorf("%s does not describe a valid resource: %w", file, err)
	}
	return nil
}

// toValue converts a message to plain maps, slices and scalars.
func toValue(msg proto.Message) (any, error) {
	raw, err := protojson.Marshal(msg)
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func printValue(w io.Writer, value any) error {
	if global.Output == "json" {
		return printJSON(w, value)
	}

	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	if err := encoder.Encode(plainNumbers(value)); err != nil {
		return err
	}
	return encoder.Close()
}

func printJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// plainNumbers replaces the json.Number values, which YAML would write as
// quoted strings, with integers and floats.
func plainNumbers(value any) any {
	switch typed := value.(type) {
	case json.Number:
		if integer, err := typed.Int64(); err == nil {
			return integer
		}
		if float, err := typed.Float64(); err == nil {
			return float
		}
		return typed.String()
	case map[string]any:
		for key, item := range typed {
			typed[key] = plainNumbers(item)
		}
	case []any:
		for i, item := range typed {
			typed[i] = plainNumbers(item)
		}
	}
	return value
}
