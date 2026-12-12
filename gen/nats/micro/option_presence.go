package micro

import (
	"sync/atomic"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/runtime/protoiface"
)

// Direct field writes have proto3 value semantics. A setter, builder or decoder
// can also mark an explicit default. Keep that bit separate from the value so
// reading or marshaling an old-style literal never changes its presence.
type optionPresence []uint32

func (p optionPresence) has(index int) bool {
	return atomic.LoadUint32(&p[index/32])&(1<<uint(index%32)) != 0
}
func (p optionPresence) set(index int) { atomic.OrUint32(&p[index/32], 1<<uint(index%32)) }
func (p optionPresence) clear(index int) {
	atomic.AndUint32(&p[index/32], ^(uint32(1) << uint(index%32)))
}

type optionMessage struct {
	protoreflect.Message
	presence optionPresence
}

func scalarPresence(fd protoreflect.FieldDescriptor) bool {
	return fd.HasPresence() && fd.Message() == nil
}

// Use reflection for this small family of descriptor options. The standard
// open-layout fast paths cannot see an explicitly present zero scalar.
func (optionMessage) ProtoMethods() *protoiface.Methods { return nil }

func (m optionMessage) Range(yield func(protoreflect.FieldDescriptor, protoreflect.Value) bool) {
	fields := m.Descriptor().Fields()
	for i := range fields.Len() {
		fd := fields.Get(i)
		if m.Has(fd) && !yield(fd, m.Get(fd)) {
			return
		}
	}
}

func (m optionMessage) Has(fd protoreflect.FieldDescriptor) bool {
	return m.Message.Has(fd) || (scalarPresence(fd) && m.presence.has(fd.Index()))
}

func (m optionMessage) Set(fd protoreflect.FieldDescriptor, v protoreflect.Value) {
	m.Message.Set(fd, v)
	if scalarPresence(fd) {
		m.presence.set(fd.Index())
	}
}

func (m optionMessage) Clear(fd protoreflect.FieldDescriptor) {
	m.Message.Clear(fd)
	if scalarPresence(fd) {
		m.presence.clear(fd.Index())
	}
}
