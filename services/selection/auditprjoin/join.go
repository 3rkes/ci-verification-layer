// Package auditprjoin attributes synthetic executions to explicit PR links.
// Execution duration establishes neither actual billing nor developer wait.
package auditprjoin

import "time"

// Execution identifies one job execution within a workflow attempt.
type Execution struct {
	Repository string
	Run        string
	Attempt    int
	JobID      string
}

// Delivery records the explicit repository-local PR links on one observation.
type Delivery struct {
	Execution   Execution
	PRLinks     []string
	DisplayName string
	Duration    time.Duration
}

// Join returns one entry per execution. An empty value means unassigned.
// Missing evidence on any delivery or disagreement keeps the key unassigned.
func Join(deliveries []Delivery) map[Execution]string {
	result := make(map[Execution]string)
	for _, d := range deliveries {
		key := d.Execution
		link := uniqueLink(d.PRLinks)
		if key.Repository == "" || key.Run == "" || key.Attempt <= 0 || key.JobID == "" {
			link = ""
		}
		if previous, seen := result[key]; seen && previous != link {
			link = ""
		}
		result[key] = link
	}
	return result
}

func uniqueLink(links []string) string {
	if len(links) == 0 {
		return ""
	}
	for _, link := range links[1:] {
		if link != links[0] {
			return ""
		}
	}
	return links[0]
}
