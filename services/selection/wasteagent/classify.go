// Package wasteagent classifies explicit provenance in synthetic report fixtures.
package wasteagent

// Classify returns the recorded category for one change. Every record must
// explicitly agree before the change can be attributed.
func Classify(records []string) string {
	if len(records) == 0 {
		return "unknown"
	}
	category := records[0]
	if category != "agent" && category != "human" {
		return "unknown"
	}
	for _, record := range records[1:] {
		if record != category {
			return "unknown"
		}
	}
	return category
}
