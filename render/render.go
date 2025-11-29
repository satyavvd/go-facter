package render

import (
    "encoding/json"
    "fmt"

    toml "github.com/pelletier/go-toml/v2"
    "gopkg.in/yaml.v3"
)

func ToJSON(v interface{}, pretty bool) ([]byte, error) {
    if pretty {
        return json.MarshalIndent(v, "", "  ")
    }
    return json.Marshal(v)
}

func ToYAML(v interface{}) ([]byte, error) {
    return yaml.Marshal(v)
}

func ToTOML(v interface{}) ([]byte, error) {
    return toml.Marshal(v)
}

func PrintFormat(v interface{}, format string, pretty bool) error {
    var b []byte
    var err error
    switch format {
    case "yaml":
        b, err = ToYAML(v)
    case "toml":
        b, err = ToTOML(v)
    default:
        b, err = ToJSON(v, pretty)
    }
    if err != nil {
        return err
    }
    fmt.Println(string(b))
    return nil
}

