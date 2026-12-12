package generator

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/types/descriptorpb"
)

func TestTypeScriptSDKImports(t *testing.T) {
	file := buildTestFile(t, []*descriptorpb.DescriptorProto{
		messageDescriptor("Request"), messageDescriptor("Response"),
	}, []*descriptorpb.MethodDescriptorProto{
		methodDescriptor("Download", "Request", "Response", false, true, nil),
	})
	for _, target := range []Language{NewTypeScriptLanguage(), NewWebTSLanguage()} {
		t.Run(target.Name(), func(t *testing.T) {
			gen, service := newTestPlugin(t, file)
			if err := target.GenerateShared(gen.NewGeneratedFile("test/shared_nats.pb.ts", ""), service); err != nil {
				t.Fatal(err)
			}
			if err := GenerateFile(gen, service, target); err != nil {
				t.Fatal(err)
			}
			for _, out := range gen.Response().GetFile() {
				source := out.GetContent()
				if !strings.Contains(source, "from '@nats-io/nats-core'") || strings.Contains(source, "from 'nats'") {
					t.Errorf("%s must use the modular NATS core", out.GetName())
				}
				if strings.HasSuffix(out.GetName(), "/shared_nats.pb.ts") {
					continue
				}
				if target.Name() == "web-ts" {
					for _, nodeOnly := range []string{"@nats-io/transport-node", "@nats-io/services", "import('fs')"} {
						if strings.Contains(source, nodeOnly) {
							t.Errorf("browser output depends on %q", nodeOnly)
						}
					}
				} else if !strings.Contains(source, "new Svcm(nc).add(config)") {
					t.Error("service registration must use the v3 services manager")
				}
			}
		})
	}
}
