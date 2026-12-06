package messaging

import (
	"encoding/json"
	"testing"
)

func TestStorageHolderBinding(t *testing.T) {
	binding := HolderBinding{Namespace: "tenant", Group: "account", KeyID: "holder-signing-1", JWKThumbprint: "example-thumbprint"}
	msg := StorageServiceStoreMessage{Id: "credential", HolderBinding: &binding}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var decoded StorageServiceStoreMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.HolderBinding == nil || *decoded.HolderBinding != binding {
		t.Fatalf("binding not preserved: %+v", decoded.HolderBinding)
	}
}

func TestStorageLegacyMessage(t *testing.T) {
	var msg StorageServiceStoreMessage
	if err := json.Unmarshal([]byte(`{"id":"legacy","type":"credential"}`), &msg); err != nil {
		t.Fatal(err)
	}
	if msg.HolderBinding != nil {
		t.Fatal("unexpected binding")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["holderBinding"]; ok {
		t.Fatal("nil binding must be omitted")
	}
}
