// Command options-go is the protobuf Go generator for this repository's own
// natsmicro/options.proto. Use standard protoc-gen-go output for both the Go
// field layout published before v0.3 and the original edition 2026 descriptor.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/gofeaturespb"
	"google.golang.org/protobuf/types/pluginpb"
)

const optionsPath = "natsmicro/options.proto"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	var req pluginpb.CodeGeneratorRequest
	if err := proto.Unmarshal(input, &req); err != nil {
		return err
	}
	if len(req.FileToGenerate) != 1 || req.FileToGenerate[0] != optionsPath {
		return fmt.Errorf("options-go only generates %s", optionsPath)
	}
	opaque, err := generate(input)
	if err != nil {
		return err
	}
	var schema *descriptorpb.FileDescriptorProto
	for _, file := range req.ProtoFile {
		if file.GetName() == optionsPath {
			schema = file
			break
		}
	}
	if schema == nil {
		return fmt.Errorf("missing descriptor for %s", optionsPath)
	}

	// This copy is used only for the Go struct declarations, getters and
	// legacy Descriptor methods. Restore the original descriptor below.
	features := schema.GetOptions().GetFeatures()
	if features == nil {
		return fmt.Errorf("missing Go edition features in %s", optionsPath)
	}
	goFeatures, ok := proto.GetExtension(features, gofeaturespb.E_Go).(*gofeaturespb.GoFeatures)
	if !ok || goFeatures.GetApiLevel() != gofeaturespb.GoFeatures_API_OPAQUE {
		return fmt.Errorf("%s must define the Go opaque API", optionsPath)
	}
	goFeatures.ApiLevel = gofeaturespb.GoFeatures_API_OPEN.Enum()
	features.FieldPresence = descriptorpb.FeatureSet_IMPLICIT.Enum()
	input, err = proto.Marshal(&req)
	if err != nil {
		return err
	}
	open, err := generate(input)
	if err != nil {
		return err
	}
	result, err := project(open.File[0].GetContent(), opaque.File[0].GetContent(), schema)
	if err != nil {
		return err
	}
	opaque.File[0].Content = proto.String(result)
	response, err := proto.Marshal(opaque)
	if err == nil {
		_, err = os.Stdout.Write(response)
	}
	return err
}

func generate(input []byte) (*pluginpb.CodeGeneratorResponse, error) {
	cmd := exec.Command("protoc-gen-go")
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var response pluginpb.CodeGeneratorResponse
	if err := proto.Unmarshal(data, &response); err != nil {
		return nil, err
	}
	if response.GetError() != "" {
		return nil, fmt.Errorf("protoc-gen-go: %s", response.GetError())
	}
	if len(response.File) != 1 {
		return nil, fmt.Errorf("expected one Go binding, got %d files", len(response.File))
	}
	return &response, nil
}

// Merge complete declarations from the two standard outputs, addressing
// declarations through Go syntax rather than compiler-version-specific text.
type source struct {
	text  string
	files *token.FileSet
	file  *ast.File
}

func parse(text string) (source, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "options.pb.go", text, parser.ParseComments)
	return source{text, files, file}, err
}
func (s source) slice(start, end token.Pos) string {
	return s.text[s.files.Position(start).Offset:s.files.Position(end).Offset]
}

func project(openText, opaqueText string, schema *descriptorpb.FileDescriptorProto) (string, error) {
	open, err := parse(openText)
	if err != nil {
		return "", err
	}
	opaque, err := parse(opaqueText)
	if err != nil {
		return "", err
	}
	var rawDesc string
	builders := map[string]string{}
	for _, decl := range opaque.file.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || len(g.Specs) != 1 {
			continue
		}
		switch v := g.Specs[0].(type) {
		case *ast.ValueSpec:
			if len(v.Names) == 1 && strings.HasSuffix(v.Names[0].Name, "_rawDesc") {
				rawDesc = opaque.slice(g.Pos(), g.End())
			}
		case *ast.TypeSpec:
			if name, ok := strings.CutSuffix(v.Name.Name, "_builder"); ok {
				builders[name] = opaque.slice(g.Pos(), g.End())
			}
		}
	}
	if rawDesc == "" {
		return "", fmt.Errorf("missing original file descriptor")
	}
	messages := map[string]*descriptorpb.DescriptorProto{}
	for _, msg := range schema.MessageType {
		if len(msg.ExtensionRange) != 0 || len(msg.OneofDecl) != 0 {
			return "", fmt.Errorf("%s: option projection requires ordinary fields", msg.GetName())
		}
		messages[msg.GetName()] = msg
	}
	var out, methods strings.Builder
	start := token.Pos(1)
	for _, decl := range open.file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if len(d.Specs) != 1 {
				continue
			}
			switch v := d.Specs[0].(type) {
			case *ast.ValueSpec:
				if len(v.Names) != 1 || !strings.HasSuffix(v.Names[0].Name, "_rawDesc") {
					continue
				}
				out.WriteString(open.slice(start, d.Pos()))
				out.WriteString(rawDesc)
				start = d.End()
			case *ast.TypeSpec:
				name := v.Name.Name
				msg, ok := messages[name]
				if !ok {
					continue
				}
				st := v.Type.(*ast.StructType)
				pos := st.Fields.Closing
				out.WriteString(open.slice(start, pos))
				fmt.Fprintf(&out, "explicitPresence [%d]uint32\n", (len(msg.Field)+31)/32)
				start = pos
				err := writeMethods(&methods, open, name, msg, st, builders[name])
				if err != nil {
					return "", err
				}
			}
		case *ast.FuncDecl:
			if d.Name.Name != "ProtoReflect" {
				continue
			}
			// Preserve protoc-gen-go's nil handling. For a real message wrap
			// the reflection state so explicit zero fields participate in I/O.
			var stateReturn *ast.ReturnStmt
			ast.Inspect(d.Body, func(node ast.Node) bool {
				stmt, ok := node.(*ast.ReturnStmt)
				if !ok || len(stmt.Results) != 1 {
					return true
				}
				if id, ok := stmt.Results[0].(*ast.Ident); ok && id.Name == "ms" {
					stateReturn = stmt
				}
				return true
			})
			if stateReturn == nil {
				return "", fmt.Errorf("unknown ProtoReflect body for %s", open.slice(d.Recv.Pos(), d.Recv.End()))
			}
			out.WriteString(open.slice(start, stateReturn.Pos()))
			out.WriteString("return optionMessage{ms,x.explicitPresence[:]}")
			start = stateReturn.End()
		}
	}
	out.WriteString(open.text[open.files.Position(start).Offset:])
	out.WriteString(methods.String())
	data, err := format.Source([]byte(out.String()))
	return string(data), err
}

func writeMethods(out *strings.Builder, src source, name string, msg *descriptorpb.DescriptorProto, st *ast.StructType, builder string) error {
	if builder == "" {
		return fmt.Errorf("%s: missing opaque builder", name)
	}
	fmt.Fprintln(out, "\n"+builder)
	var build strings.Builder
	fmt.Fprintf(&build, "\nfunc(b %s_builder)Build()*%s{x:=new(%s)\n", name, name, name)
	index := 0
	for _, field := range st.Fields.List {
		if field.Tag == nil || !strings.Contains(field.Tag.Value, "protobuf:\"") {
			continue
		}
		if index >= len(msg.Field) {
			return fmt.Errorf("%s: too many Go fields", name)
		}
		fd := msg.Field[index]
		fieldName := field.Names[0].Name
		goType := src.slice(field.Type.Pos(), field.Type.End())
		// All six option messages have ordinary scalar, collection and
		// message fields. A scalar builder member is a pointer (nil = unset).
		collection := fd.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REPEATED
		scalar := !collection && fd.GetType() != descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
		fmt.Fprintf(out, "\nfunc(x *%s)Set%s(v %s){x.%s=v\n", name, fieldName, goType, fieldName)
		if scalar {
			fmt.Fprintf(out, "optionPresence(x.explicitPresence[:]).set(%d)\n", index)
		}
		fmt.Fprintln(out, "}")
		if scalar {
			zero := "0"
			if goType == "string" {
				zero = "\"\""
			} else if goType == "bool" {
				zero = "false"
			}
			fmt.Fprintf(out, "func(x *%s)Has%s()bool{return x!=nil&&(x.%s!=%s||optionPresence(x.explicitPresence[:]).has(%d))}\n", name, fieldName, fieldName, zero, index)
			fmt.Fprintf(out, "func(x *%s)Clear%s(){x.%s=%s;optionPresence(x.explicitPresence[:]).clear(%d)}\n", name, fieldName, fieldName, zero, index)
			fmt.Fprintf(&build, "if b.%s!=nil{x.Set%s(*b.%s)}\n", fieldName, fieldName, fieldName)
		} else {
			if !collection {
				fmt.Fprintf(out, "func(x *%s)Has%s()bool{return x!=nil&&x.%s!=nil}\n", name, fieldName, fieldName)
				fmt.Fprintf(out, "func(x *%s)Clear%s(){x.%s=nil}\n", name, fieldName, fieldName)
			}
			fmt.Fprintf(&build, "x.%s=b.%s\n", fieldName, fieldName)
		}
		index++
	}
	if index != len(msg.Field) {
		return fmt.Errorf("%s: expected %d Go fields, got %d", name, len(msg.Field), index)
	}
	fmt.Fprintln(&build, "return x}")
	out.WriteString(build.String())
	return nil
}
