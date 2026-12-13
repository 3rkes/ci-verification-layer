// Package wasterscope evaluates normalized synthetic history.
package wasterscope

// Occurrence identifies one execution within the bound repository.
type Occurrence struct{ RunID, JobID uint64 }

// Page carries the immutable subject identity for all of its jobs.
// Alias is descriptive fixture metadata.
type Page struct {
	RepositoryID uint64
	Alias        string
	Jobs         []Occurrence
}

type Report struct {
	Synthetic bool
	Partial   bool
	Observed  []Occurrence
	TotalJobs *int
}

// Summarize reports first-seen occurrences in traversal order. Exhausted is
// explicit confirmation that the synthetic traversal reached its end.
func Summarize(target uint64, pages []Page, exhausted bool) Report {
	r := Report{Synthetic: true, Partial: target == 0 || !exhausted || len(pages) == 0}
	seen := make(map[Occurrence]bool)
	for _, p := range pages {
		if target == 0 || p.RepositoryID != target {
			r.Partial = true
			continue
		}
		for _, job := range p.Jobs {
			if job.RunID == 0 || job.JobID == 0 {
				r.Partial = true
				continue
			}
			if !seen[job] {
				r.Observed = append(r.Observed, job)
				seen[job] = true
			}
		}
	}
	if !r.Partial {
		n := len(r.Observed)
		r.TotalJobs = &n
	}
	return r
}
