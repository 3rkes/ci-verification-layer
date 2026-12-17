package wasteagent

// Diagnosis explains a change's category without retaining contributor records.
type Diagnosis struct {
	Category         string
	NoRecords        bool
	UnsupportedToken bool
	MixedCategories  bool
}

// Diagnose reports every applicable reason for an unknown category.
func Diagnose(records []string) Diagnosis {
	result := Diagnosis{Category: Classify(records), NoRecords: len(records) == 0}
	var human, agent bool
	for _, record := range records {
		switch record {
		case "human":
			human = true
		case "agent":
			agent = true
		default:
			result.UnsupportedToken = true
		}
	}
	result.MixedCategories = human && agent
	return result
}
