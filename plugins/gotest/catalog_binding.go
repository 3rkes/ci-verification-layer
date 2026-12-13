package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxCatalogRows  = 16 * 1024
	maxNativeBytes  = 4 * 1024
	maxCatalogBytes = 4 << 20
)

type collectionCheck uint8

const (
	collectionUnknown collectionCheck = iota
	collectionMatches
)

type catalogScope struct {
	identity
	Runner    string
	Inventory string
}

type catalogEntry struct {
	Native string
	Alias  string
}

type registeredCatalog struct {
	Scope   catalogScope
	Entries []catalogEntry
}

type checkoutIdentity struct {
	Repo string
	Head string
}

type catalogDiscovery struct {
	Checkout checkoutIdentity
	Complete bool
	Entries  []catalogEntry
}

func validNativeKey(key string) bool {
	pkg, selector, ok := strings.Cut(key, ":")
	if !ok || pkg == "" || strings.HasPrefix(pkg, "-") ||
		!utf8.ValidString(key) || strings.ContainsRune(key, utf8.RuneError) ||
		strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return false
	}
	for {
		part, rest, more := strings.Cut(selector, "/")
		if part == "" || strings.HasPrefix(part, "-") {
			return false
		}
		if !more {
			return true
		}
		selector = rest
	}
}

func validCatalogRows(rows []catalogEntry) bool {
	if len(rows) == 0 || len(rows) > maxCatalogRows {
		return false
	}
	remaining := maxCatalogBytes
	for _, row := range rows {
		if len(row.Native) > maxNativeBytes || len(row.Alias) != 36 {
			return false
		}
		size := len(row.Native) + len(row.Alias)
		if size > remaining || !validNativeKey(row.Native) || !approvedID.MatchString(row.Alias) {
			return false
		}
		remaining -= size
	}
	return true
}

// checkCatalogCollection compares a registered snapshot with a complete local
// collection before deduplication. The caller independently supplies current job
// context and verifies the checkout. A match covers collection only.
func checkCatalogCollection(expected registeredCatalog, job catalogScope, found catalogDiscovery) collectionCheck {
	if expected.Scope != job || job.Runner != "go" ||
		!validID(job.Repo) || !headSHA.MatchString(job.Head) ||
		!validID(job.Run) || !validID(job.Attempt) || !validID(job.Inventory) {
		return collectionUnknown
	}
	if found.Checkout.Repo != job.Repo || found.Checkout.Head != job.Head ||
		!found.Complete || len(expected.Entries) != len(found.Entries) ||
		!validCatalogRows(expected.Entries) || !validCatalogRows(found.Entries) {
		return collectionUnknown
	}

	pending := make(map[string]string, len(expected.Entries))
	aliases := make(map[string]bool, len(expected.Entries))
	for _, row := range expected.Entries {
		if pending[row.Native] != "" || aliases[row.Alias] {
			return collectionUnknown
		}
		pending[row.Native] = row.Alias
		aliases[row.Alias] = true
	}
	for _, row := range found.Entries {
		if pending[row.Native] != row.Alias {
			return collectionUnknown
		}
		delete(pending, row.Native)
	}
	return collectionMatches
}
