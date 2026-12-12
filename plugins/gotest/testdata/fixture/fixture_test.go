package fixture

import (
	"os"
	"testing"
)

func TestOutcome(t *testing.T) {
	t.Run("nested", func(t *testing.T) {
		t.Log("private fixture output")
		if Double(3) != 6 {
			t.Fatal("wrong result")
		}
		if os.Getenv("GOTEST_FIXTURE_FAIL") == "1" {
			t.Fatal("intentional")
		}
	})
}
func TestSkipped(t *testing.T) { t.Skip("fixture outcome") }
