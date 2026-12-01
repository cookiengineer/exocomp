package sarif

import "crypto/sha256"
import "encoding/hex"
import "strings"

func ResultParameter(result Result, rule Rule) string {

	rule_id := strings.TrimSpace(rule.ID)

	if rule_id == "" {
		rule_id = strings.TrimSpace(result.RuleID)
	}

	fingerprint := ResultFingerprint(result)

	if fingerprint == "" {
		return rule_id
	} else {

		sum := sha256.Sum256([]byte(fingerprint))
		return rule_id + ":" + hex.EncodeToString(sum[:])[0:12]

	}

}
