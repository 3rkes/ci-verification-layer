package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func catalogFixture() (registeredCatalog, catalogScope, catalogDiscovery) {
	const head = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	job := catalogScope{
		identity:  identity{Repo: "example/widgets", Head: head, Run: "run-11", Attempt: "attempt-2"},
		Runner:    "go",
		Inventory: "inventory-7",
	}
	cart := catalogEntry{"example/widgets:TestCart", "civ_11111111111111111111111111111111"}
	login := catalogEntry{"example/widgets:TestUser/SYNTHETIC_PRIVATE_ARG", "civ_22222222222222222222222222222222"}
	expected := registeredCatalog{Scope: job, Entries: []catalogEntry{cart, login}}
	found := catalogDiscovery{
		Checkout: checkoutIdentity{"example/widgets", head},
		Complete: true,
		Entries:  []catalogEntry{login, cart},
	}
	return expected, job, found
}

func TestCatalogCollectionMatchesReorderedCases(t *testing.T) {
	expected, job, found := catalogFixture()
	if checkCatalogCollection(expected, job, found) != collectionMatches {
		t.Fatal("reordered collection rejected")
	}
}

func TestCatalogCollectionUnknown(t *testing.T) {
	for _, name := range []string{
		"alias_reassignment", "unregistered_alias", "duplicate_selector", "duplicate_alias",
		"duplicate_discovery", "stale_attempt", "foreign_run_same_attempt", "omitted_attempt",
		"both_attempts_omitted", "self_matching_wrong_head", "self_matching_foreign_repo",
		"stale_inventory", "foreign_runner", "partial_collection", "missing_case",
	} {
		t.Run(name, func(t *testing.T) {
			expected, job, found := catalogFixture()
			switch name {
			case "alias_reassignment":
				found.Entries[0].Alias, found.Entries[1].Alias = found.Entries[1].Alias, found.Entries[0].Alias
			case "unregistered_alias":
				found.Entries[0].Alias = "civ_33333333333333333333333333333333"
			case "duplicate_selector":
				expected.Entries[1].Native = expected.Entries[0].Native
				found.Entries = slices.Clone(expected.Entries)
			case "duplicate_alias":
				expected.Entries[1].Alias = expected.Entries[0].Alias
				found.Entries = slices.Clone(expected.Entries)
			case "duplicate_discovery":
				found.Entries[1] = found.Entries[0]
			case "stale_attempt":
				expected.Scope.Attempt = "attempt-1"
			case "foreign_run_same_attempt":
				job.Run = "run-12"
			case "omitted_attempt":
				job.Attempt = ""
			case "both_attempts_omitted":
				expected.Scope.Attempt, job.Attempt = "", ""
			case "self_matching_wrong_head":
				job.Head = strings.Repeat("b", 40)
				expected.Scope = job
			case "self_matching_foreign_repo":
				job.Repo = "example/other"
				expected.Scope = job
			case "stale_inventory":
				job.Inventory = "inventory-8"
			case "foreign_runner":
				job.Runner, expected.Scope.Runner = "pytest", "pytest"
			case "partial_collection":
				found.Complete = false
			case "missing_case":
				found.Entries = found.Entries[:1]
			}
			if checkCatalogCollection(expected, job, found) != collectionUnknown {
				t.Fatal("accepted conflicting or missing evidence")
			}
		})
	}
}

func TestCatalogCollectionUnsafeNativeKeys(t *testing.T) {
	for _, key := range []string{
		"example/pkg:-run", "example/pkg:TestParent/--flag",
		"example/pkg:TestParent/child/-flag", "example/pkg:Test//child",
		"example/\tpkg:Test", "example/pkg:Test\nchild", "example/pkg:Test\x7f",
		"example/pkg:Test\u0085", "example/pkg:Test\xff", "example/pkg:Test\ufffd",
	} {
		expected, job, found := catalogFixture()
		expected.Entries[0].Native = key
		found.Entries[1].Native = key
		if checkCatalogCollection(expected, job, found) != collectionUnknown {
			t.Errorf("accepted unsafe fixture key %q", key)
		}
	}
}

func TestCatalogCollectionLimits(t *testing.T) {
	// Unique fixed-width prefixes keep byte totals independent of row index.
	makeRows := func(count, nativeBytes int) []catalogEntry {
		rows := make([]catalogEntry, count)
		for i := range rows {
			prefix := fmt.Sprintf("p:Test%08x", i)
			rows[i] = catalogEntry{
				Native: prefix + strings.Repeat("x", nativeBytes-len(prefix)),
				Alias:  fmt.Sprintf("civ_%032x", i),
			}
		}
		return rows
	}
	const aggregateRows = 1024
	const aggregateKey = maxCatalogBytes/aggregateRows - 36
	for _, tc := range []struct {
		name       string
		rows       int
		keyBytes   int
		extraBytes int
		want       collectionCheck
	}{
		{"zero_rows", 0, 16, 0, collectionUnknown},
		{"at_row_limit", maxCatalogRows, 16, 0, collectionMatches},
		{"over_row_limit", maxCatalogRows + 1, 16, 0, collectionUnknown},
		{"at_key_limit", 1, maxNativeBytes, 0, collectionMatches},
		{"over_key_limit", 1, maxNativeBytes + 1, 0, collectionUnknown},
		{"at_aggregate_limit", aggregateRows, aggregateKey, 0, collectionMatches},
		{"over_aggregate_limit", aggregateRows, aggregateKey, 1, collectionUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected, job, found := catalogFixture()
			expected.Entries = makeRows(tc.rows, tc.keyBytes)
			if tc.extraBytes != 0 {
				expected.Entries[0].Native += strings.Repeat("x", tc.extraBytes)
			}
			found.Entries = slices.Clone(expected.Entries)
			if got := checkCatalogCollection(expected, job, found); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
