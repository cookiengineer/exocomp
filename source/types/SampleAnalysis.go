package types

type SampleAnalysis struct {
	Summary           string                `json:"summary,omitempty"`
	SummaryConfidence Confidence            `json:"summary_confidence,omitempty"`
	Behaviors         []SampleBehavior      `json:"behaviors"`
	IOCs              []SampleIOC           `json:"iocs"`
	TTPs              []SampleTTP           `json:"ttps"`
	Configurations    []SampleConfiguration `json:"configurations"`
	Exploits          []SampleExploit       `json:"exploits"`
	Detections        []SampleDetection     `json:"detections"`
	Limitations       []SampleLimitation    `json:"limitations"`
}

func (analysis *SampleAnalysis) Validate() bool {

	if analysis.SummaryConfidence == "" || analysis.SummaryConfidence.IsValid() == true {

		for index := range analysis.Behaviors {

			if analysis.Behaviors[index].Validate() == false {
				return false
			}

		}

		for index := range analysis.IOCs {

			if analysis.IOCs[index].Validate() == false {
				return false
			}

		}

		for index := range analysis.TTPs {

			if analysis.TTPs[index].Validate() == false {
				return false
			}

		}

		for index := range analysis.Configurations {

			if analysis.Configurations[index].Validate() == false {
				return false
			}

		}

		for index := range analysis.Exploits {

			if analysis.Exploits[index].Validate() == false {
				return false
			}

		}

		for index := range analysis.Detections {

			if analysis.Detections[index].Validate() == false {
				return false
			}

		}

		for index := range analysis.Limitations {

			if analysis.Limitations[index].Validate() == false {
				return false
			}

		}

		return true

	} else {
		return false
	}

}
