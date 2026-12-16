package resourcekind

// resolve_test.go — the resolve row of the `resource` kind: an authored entity canonicalised
// through spec.Resource, and the de-type request projected into the arbiter's ResolvedResource.

import (
	"context"
	"encoding/json"
	"testing"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// resolveCall frames one `resolve` call the way the transport does: the node as #NodeInput JSON
// and the call header whose registry key names the word. It returns the value exactly as it
// travels.
func resolveCall(t *testing.T, body any) (json.RawMessage, error) {
	t.Helper()
	node, err := json.Marshal(map[string]any{"identity": "fixture", "body": body})
	if err != nil {
		t.Fatalf("encoding the node: %v", err)
	}
	header := []byte(`{"call_id":"test-call","key":"kind:resource","deadline":"1m","grace":"10s"}`)
	reply, err := NewServer().Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: header})
	if err != nil {
		return nil, err
	}
	var got struct {
		Value  json.RawMessage `json:"value"`
		Digest string          `json:"digest"`
	}
	if err := json.Unmarshal(reply.GetResolve(), &got); err != nil {
		t.Fatalf("decoding the reply: %v", err)
	}
	if got.Digest == "" {
		t.Fatal("the reply carries no digest")
	}
	return got.Value, nil
}

func TestResolveCanonicalisesTheEntity(t *testing.T) {
	raw, err := resolveCall(t, map[string]any{"gpu": map[string]any{"vendor": "10DE"}})
	if err != nil {
		t.Fatalf("resolve entity: %v", err)
	}
	var got struct {
		Gpu *struct {
			Vendor string `json:"vendor"`
		} `json:"gpu"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode resolved value: %v", err)
	}
	if got.Gpu == nil || got.Gpu.Vendor != "10DE" {
		t.Fatalf("resolved value = %s, want gpu.vendor 10DE", raw)
	}
}

func TestResolveAnswersTheDeTypeRequest(t *testing.T) {
	req := spec.ResourceResolveInput{Resource: []byte(`{"gpu":{"vendor":"10de"}}`)}
	raw, err := resolveCall(t, req)
	if err != nil {
		t.Fatalf("resolve de-type request: %v", err)
	}
	var got struct {
		Resolved *struct {
			Gpu *struct {
				Vendor string `json:"vendor"`
			} `json:"gpu"`
		} `json:"resolved"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode resolved reply: %v", err)
	}
	if got.Resolved == nil || got.Resolved.Gpu == nil || got.Resolved.Gpu.Vendor != "10de" {
		t.Fatalf("resolved reply = %s, want resolved.gpu.vendor 10de", raw)
	}
}

func TestResolveRefusesAForeignKey(t *testing.T) {
	node := []byte(`{"identity":"fixture","body":{"gpu":{"vendor":"10DE"}}}`)
	header := []byte(`{"call_id":"test-call","key":"kind:other","deadline":"1m","grace":"10s"}`)
	if _, err := NewServer().Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: header}); err == nil {
		t.Fatal("a call whose header key is not kind:resource must be refused")
	}
}
