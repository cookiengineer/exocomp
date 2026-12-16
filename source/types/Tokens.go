package types

import "exocomp/parsers/yaml"
import "encoding/json"
import "fmt"
import "math"
import "strconv"
import "strings"

type Tokens int

func (tokens *Tokens) ParseTokens(raw string) error {

	value := strings.TrimSpace(raw)

	if value == "" {

		return fmt.Errorf("types.Tokens.ParseTokens: Value must not be empty.")

	} else {

		multiplier := int64(1)
		suffix := strings.ToLower(value[len(value)-1:])

		if suffix == "k" || suffix == "m" || suffix == "g" {

			value = strings.TrimSpace(value[0 : len(value)-1])

			if suffix == "k" {
				multiplier = 1000
			} else if suffix == "m" {
				multiplier = 1000000
			} else {
				multiplier = 1000000000
			}

		}

		if value == "" {

			return fmt.Errorf("types.Tokens.ParseTokens: Missing numeric value.")

		} else {

			parsed, err0 := strconv.ParseFloat(value, 64)

			if err0 == nil && math.IsNaN(parsed) == false && math.IsInf(parsed, 0) == false {

				max_int := float64(int64(^uint(0) >> 1))
				converted := parsed * float64(multiplier)

				if converted > max_int || converted < -max_int {

					return fmt.Errorf("types.Tokens.ParseTokens: Token value \"%s\" is out of range.", raw)

				} else if math.Trunc(converted) != converted {

					return fmt.Errorf("types.Tokens.ParseTokens: Token value \"%s\" must be a whole number.", raw)

				} else {

					*tokens = Tokens(int64(converted))
					return nil

				}

			} else {

				return fmt.Errorf("types.Tokens.ParseTokens: Invalid token value \"%s\".", raw)

			}

		}

	}

}

func (tokens *Tokens) UnmarshalJSON(data []byte) error {

	if len(data) > 0 && data[0] == '"' {

		raw := ""
		err0 := json.Unmarshal(data, &raw)

		if err0 == nil {
			return tokens.ParseTokens(raw)
		} else {
			return fmt.Errorf("types.Tokens.UnmarshalJSON: %s", err0.Error())
		}

	} else {

		value := int64(0)
		err0 := json.Unmarshal(data, &value)

		if err0 == nil {

			*tokens = Tokens(value)
			return nil

		} else {
			return fmt.Errorf("types.Tokens.UnmarshalJSON: %s", err0.Error())
		}

	}

}

func (tokens *Tokens) UnmarshalYAML(node *yaml.Node) error {

	if node != nil && node.Kind == yaml.ScalarNode {
		return tokens.ParseTokens(node.Value)
	} else {
		return fmt.Errorf("types.Tokens.UnmarshalYAML: Expected ScalarNode.")
	}

}
