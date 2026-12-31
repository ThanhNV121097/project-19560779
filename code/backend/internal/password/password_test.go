package password

import (
	"errors"
	"strings"
	"testing"
)

func TestAHashChecksOnlyItsOwnPassword(t *testing.T) {
	h, err := Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h, "correct horse") || !strings.HasPrefix(h, "$2") {
		t.Fatalf("not a bcrypt hash: %q", h)
	}
	if !Check(h, "correct horse") || Check(h, "correct horsE") {
		t.Fatal("check does not tell the password apart")
	}
}

func TestHashRefusesAShortPassword(t *testing.T) {
	if _, err := Hash("short"); !errors.Is(err, ErrTooShort) {
		t.Errorf("short: %v", err)
	}
}

func TestALongPasswordHashesAndEveryByteCounts(t *testing.T) {
	long := strings.Repeat("é", 100) // 200 bytes: past what bcrypt reads
	h, err := Hash(long)
	if err != nil {
		t.Fatalf("100 characters: %v", err)
	}
	if !Check(h, long) {
		t.Error("the long password does not check against its own hash")
	}
	if Check(h, strings.Repeat("é", 99)+"e") {
		t.Error("a different tail checked as the same password")
	}
}
