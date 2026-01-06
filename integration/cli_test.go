package integration

import (
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestCutCli(t *testing.T) {
	f, err := os.CreateTemp("", "test*.txt")
	if err != nil {
		t.Fatalf("Error creating file: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Remove(f.Name()); err != nil {
			t.Fatalf("Error removing file: %v", err)
		}
	})
	exp := []byte("In afternoon we \n" +
		"found be a \n" +
		"towing They seemed \n" +
		"whale, order to \n")
	_, err = f.Write([]byte(
		"In the afternoon we saw what was supposed to be a rock, but it was\n" +
			"found to be a dead whale, which some Asiatics had killed, and were then\n" +
			"towing ashore. They seemed to endeavor to conceal themselves behind the\n" +
			"whale, in order to avoid being seen by us."))
	if err != nil {
		t.Fatalf("Error writing file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Error closing file: %v", err)
	}

	cmd := exec.Command("go", "run", "../main.go", "-f=1,3-4", "-d= ", f.Name())
	act, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Error executing cmd: %v\n%q", err.Error(), act)
	}
	if !slices.Equal(act, exp) {
		t.Fatalf("\nActual:\n%q\nExpected:\n%q", act, exp)
	}
}
