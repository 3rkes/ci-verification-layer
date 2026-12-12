package pkg

import "testing"

func TestSuite(t *testing.T) {
	t.Run("a+b", func(t *testing.T) {
		t.Run("[1]", func(t *testing.T) {})
		t.Run("[1]extra", func(t *testing.T) { t.Fatal("unexpected subtest") })
	})
}

func TestOther(t *testing.T) {
	t.Run("x|y", func(t *testing.T) {})
	t.Run("a+b", func(t *testing.T) { t.Fatal("crossed subtest alternatives") })
}
