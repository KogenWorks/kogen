package claudecode

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestAcceptanceRedactWriterOutput(t *testing.T) {
	var fixture struct {
		Secret, Mark, Want string
		Chunks             []string
	}
	if err := json.NewDecoder(os.Stdin).Decode(&fixture); err != nil {
		t.Fatalf("TestAcceptanceRedactWriterOutput: got fixture error %v, want valid JSON", err)
	}
	var output bytes.Buffer
	writer := newRedactWriter(&output, fixture.Secret, fixture.Mark)
	for _, chunk := range fixture.Chunks {
		if _, err := writer.Write([]byte(chunk)); err != nil {
			t.Fatalf("TestAcceptanceRedactWriterOutput: Write got error %v, want nil", err)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatalf("TestAcceptanceRedactWriterOutput: Flush got error %v, want nil", err)
	}
	if got := output.String(); got != fixture.Want {
		t.Fatalf("TestAcceptanceRedactWriterOutput: output mismatch: got %q, want %q", got, fixture.Want)
	}
}
