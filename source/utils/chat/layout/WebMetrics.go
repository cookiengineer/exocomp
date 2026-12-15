package layout

func WebMetrics() Metrics {

	return Metrics{
		AgentBreakpoint:    760,
		ActivityBreakpoint: 1000,
		Agent:              Policy{Divisor: 5, Min: 180, Max: 280},
		Activity:           Policy{Divisor: 4, Min: 220, Max: 340},
	}

}
