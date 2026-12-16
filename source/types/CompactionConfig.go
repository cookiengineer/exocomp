package types

import "strconv"
import "strings"

type CompactionConfig struct {
	Auto   bool   `json:"auto" yaml:"auto"`
	Keep   Tokens `json:"keep" yaml:"keep"`
	Buffer string `json:"buffer" yaml:"buffer"`
	Model  string `json:"model" yaml:"model"`
}

func NewCompactionConfig() CompactionConfig {

	return CompactionConfig{
		Auto:   true,
		Keep:   Tokens(15000),
		Buffer: "15%",
		Model:  "",
	}

}

func (config CompactionConfig) EffectiveKeepTokens() int {

	if config.Keep >= 0 {
		return int(config.Keep)
	} else {
		return 0
	}

}

func (config CompactionConfig) EffectiveBufferTokens(window int) int {

	if window > 0 {

		buffer := -1
		raw := strings.TrimSpace(config.Buffer)

		if strings.HasSuffix(raw, "%") == true {

			parsed, err := strconv.ParseFloat(strings.TrimSuffix(raw, "%"), 64)

			if err == nil && parsed > 0.0 && parsed < 100.0 {
				buffer = int(float64(window) * parsed / 100.0)
			}

		} else if raw != "" {

			parsed, err := strconv.Atoi(raw)

			if err == nil && parsed > 0 && parsed < window {
				buffer = parsed
			}

		}

		if buffer < 0 {

			parsed, err := strconv.ParseFloat("15", 64)

			if err == nil {
				buffer = int(float64(window) * parsed / 100.0)
			} else {
				buffer = 16000
			}

		}

		if buffer < 16000 {
			buffer = 16000
		}

		if buffer > window/2 {
			buffer = window / 2
		}

		if buffer >= 0 {
			return buffer
		} else {
			return 0
		}

	} else {
		return 0
	}

}

func (config CompactionConfig) Threshold(window int) int {

	if window > 0 {

		threshold := window - config.EffectiveBufferTokens(window)

		if threshold >= 0 {
			return threshold
		} else {
			return 0
		}

	} else {
		return 0
	}

}
