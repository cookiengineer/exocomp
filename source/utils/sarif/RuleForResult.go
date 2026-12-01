package sarif

func RuleForResult(result Result, rules []Rule) Rule {

	if result.RuleID != "" {

		for _, rule := range rules {

			if rule.ID == result.RuleID {
				return rule
			}

		}

	}

	if result.RuleIndex >= 0 && result.RuleIndex < len(rules) {
		return rules[result.RuleIndex]
	} else {
		return Rule{ID: result.RuleID}
	}

}
