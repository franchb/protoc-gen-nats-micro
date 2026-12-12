package micro_test

import (
	"bytes"
	"encoding/json"
	"testing"

	api "github.com/franchb/protoc-gen-nats-micro/gen/nats/micro"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/gofeaturespb"
)

func TestServiceExtensionPresenceAcrossGoAPIs(t *testing.T) {
	original := &api.ServiceOptions{Skip: true}
	check := func(t *testing.T, m *descriptorpb.ServiceOptions, wantValue, wantPresent bool) {
		t.Helper()
		wire, err := proto.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		cloned := proto.Clone(m).(*descriptorpb.ServiceOptions)
		after := &descriptorpb.ServiceOptions{}
		if err = proto.Unmarshal(wire, after); err != nil {
			t.Fatal(err)
		}
		for _, parent := range []*descriptorpb.ServiceOptions{m, cloned, after} {
			got := proto.GetExtension(parent, api.E_Service).(*api.ServiceOptions)
			if got.GetSkip() != wantValue || got.Skip != wantValue || got.HasSkip() != wantPresent {
				t.Fatalf("got value %v/%v, presence %v; want %v %v (wire %x)", got.GetSkip(), got.Skip, got.HasSkip(), wantValue, wantPresent, wire)
			}
		}
	}
	m := &descriptorpb.ServiceOptions{}
	proto.SetExtension(m, api.E_Service, original)
	check(t, m, true, true)
	original.Skip = false
	check(t, m, false, false)
	original.SetSkip(false)
	check(t, m, false, true)
	p := proto.GetExtension(m, api.E_Service).(*api.ServiceOptions)
	p.Skip = true
	check(t, m, true, true)
	p.ClearSkip()
	check(t, m, false, false)
	built := api.ServiceOptions_builder{Skip: proto.Bool(false)}.Build()
	proto.SetExtension(m, api.E_Service, built)
	check(t, m, false, true)
}

func TestRegisteredOptionsPreserveExplicitScalarDefaults(t *testing.T) {
	file := api.File_natsmicro_options_proto
	if level := proto.GetExtension(file.Options().(*descriptorpb.FileOptions).GetFeatures(), gofeaturespb.E_Go).(*gofeaturespb.GoFeatures).GetApiLevel(); level != gofeaturespb.GoFeatures_API_OPAQUE {
		t.Fatalf("changed descriptor Go API: %s", level)
	}
	for i := range file.Messages().Len() {
		desc := file.Messages().Get(i)
		t.Run(string(desc.Name()), func(t *testing.T) {
			typ, err := protoregistry.GlobalTypes.FindMessageByName(desc.FullName())
			if err != nil {
				t.Fatal(err)
			}
			m := typ.New()
			fields := desc.Fields()
			for j := range fields.Len() {
				fd := fields.Get(j)
				if fd.IsList() || fd.IsMap() || fd.Message() != nil {
					continue
				}
				if !fd.HasPresence() || m.Has(fd) {
					t.Fatalf("initial presence of %s", fd.Name())
				}
				m.Set(fd, fd.Default())
				if !m.Has(fd) {
					t.Fatalf("lost explicit default %s", fd.Name())
				}
			}
			wire, err := proto.Marshal(m.Interface())
			if err != nil {
				t.Fatal(err)
			}
			round := typ.New()
			if err := proto.Unmarshal(wire, round.Interface()); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(m.Interface(), round.Interface()) {
				t.Fatal("lost defaults in wire round trip")
			}
			round.Range(func(fd protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
				round.Clear(fd)
				return true
			})
			empty, err := proto.Marshal(round.Interface())
			if err != nil || len(empty) != 0 {
				t.Fatalf("after clearing: %x, %v", empty, err)
			}
		})
	}
}

func TestOptionFieldsInLegacyJSONAndDescriptors(t *testing.T) {
	opts := &api.ServiceOptions{SubjectPrefix: "sample", Metadata: map[string]string{"k": "v"}}
	b, err := json.Marshal(opts)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"subject_prefix":"sample","metadata":{"k":"v"}}` {
		t.Fatalf("legacy JSON: %s", b)
	}
	var restored api.ServiceOptions
	if err := json.Unmarshal(b, &restored); err != nil || restored.SubjectPrefix != "sample" || !restored.HasSubjectPrefix() {
		t.Fatalf("JSON round trip: %v, %v", restored.GetSubjectPrefix(), err)
	}
	gzip, index := opts.Descriptor()
	if !bytes.HasPrefix(gzip, []byte{0x1f, 0x8b}) || len(index) != 1 || index[0] != 0 {
		t.Fatalf("legacy descriptor path: %v", index)
	}
}
