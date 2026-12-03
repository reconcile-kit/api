package resource

import (
	"encoding/json"
	"testing"
)

func TestResourceObjectID(t *testing.T) {
	t.Parallel()

	var object Resource
	data := []byte(`{"object_id":41,"version":2,"updated_at":"2026-11-25T10:00:00Z","finalizers":["cleanup"]}`)

	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	object.IncGeneration()

	if object.GetObjectID() != 41 {
		t.Fatalf("object ID = %d, want 41", object.GetObjectID())
	}
	if object.GetUpdatedAt() != "2026-11-25T10:00:00Z" {
		t.Fatalf("updated at = %q", object.GetUpdatedAt())
	}
	if len(object.GetFinalizers()) != 1 || object.GetFinalizers()[0] != "cleanup" {
		t.Fatalf("finalizers = %v", object.GetFinalizers())
	}

	encoded, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["object_id"]) != "41" {
		t.Fatalf("encoded object ID = %s, want 41", fields["object_id"])
	}
}
