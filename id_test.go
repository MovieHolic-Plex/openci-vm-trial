package vmtrial

import (
	"testing"

	"github.com/google/uuid"
)

func TestUUID(t *testing.T) {
	if uuid.NewString() == uuid.NewString() {
		t.Fatal("same id twice")
	}
}
