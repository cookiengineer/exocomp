package layout

func TerminalMetrics() Metrics {

	return Metrics{
		AgentBreakpoint:    100,
		ActivityBreakpoint: 124,
		Agent:              Policy{Divisor: 5, Min: 20, Max: 32},
		Activity:           Policy{Divisor: 4, Min: 28, Max: 40},
	}

}
