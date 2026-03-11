package generator

import (
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
)

// W3C Trace Context constants
const (
	TraceSupportedVersion = 0
	TraceFlagsSampled     = 1 // W3C spec: bit 0 (rightmost) for sampled flag
)

// W3C Trace Context types
type TraceID [16]byte
type SpanID [8]byte
type TraceFlags byte

// String methods for trace IDs
func (id TraceID) String() string {
	return hex.EncodeToString(id[:])
}

func (id SpanID) String() string {
	return hex.EncodeToString(id[:])
}

// IsValid checks if TraceID is not all zeros
func (id TraceID) IsValid() bool {
	for _, b := range id {
		if b != 0 {
			return true
		}
	}
	return false
}

// IsValid checks if SpanID is not all zeros
func (id SpanID) IsValid() bool {
	for _, b := range id {
		if b != 0 {
			return true
		}
	}
	return false
}

// TraceParent represents W3C-compliant trace context
type TraceParent struct {
	TraceID TraceID
	SpanID  SpanID
	Flags   TraceFlags
}

// common errors
var (
	ErrEmptyTraceParent = errors.New("empty traceparent")
	ErrWrongTraceParent = errors.New("wrong traceparent format")
	ErrInvalidTraceID   = errors.New("invalid trace ID (all zeros)")
	ErrInvalidSpanID    = errors.New("invalid span ID (all zeros)")
)

// =============================================================================
// OPTIMIZED ID GENERATOR (SINGLETON PATTERN)
// =============================================================================

type idGenerator struct {
	sync.Mutex
	randSource *rand.ChaCha8
}

var (
	globalGenerator *idGenerator
	generatorOnce   sync.Once
)

func getIDGenerator() *idGenerator {
	generatorOnce.Do(func() {
		globalGenerator = &idGenerator{}
		var seed [32]byte
		if _, err := crand.Read(seed[:]); err != nil {
			slog.Error("failed to seed global random generator", "error", err)
			seed[0] = 1 // non-zero deterministic fallback
		}
		globalGenerator.randSource = rand.NewChaCha8(seed)
	})
	return globalGenerator
}

// NewSpanID generates a W3C-compliant span ID
func (gen *idGenerator) NewSpanID() SpanID {
	gen.Lock()
	defer gen.Unlock()

	var sid SpanID
	for {
		_, err := gen.randSource.Read(sid[:])
		if err != nil {
			slog.Error("failed to generate span ID", "error", err)
			sid[7] = 1 // fallback
			break
		}
		if sid.IsValid() {
			break
		}
	}
	return sid
}

// NewTraceID generates a W3C-compliant trace ID
func (gen *idGenerator) NewTraceID() TraceID {
	gen.Lock()
	defer gen.Unlock()

	var tid TraceID
	for {
		_, err := gen.randSource.Read(tid[:])
		if err != nil {
			slog.Error("failed to generate trace ID", "error", err)
			tid[15] = 1 // fallback
			break
		}
		if tid.IsValid() {
			break
		}
	}
	return tid
}

// =============================================================================
// TRACE CONTEXT CREATION
// =============================================================================

func NewTraceParent() TraceParent {
	return NewTraceParentWithFlags(TraceFlagsSampled)
}

func NewTraceParentWithFlags(flags TraceFlags) TraceParent {
	gen := getIDGenerator()
	return TraceParent{
		TraceID: gen.NewTraceID(),
		SpanID:  gen.NewSpanID(),
		Flags:   flags,
	}
}

// =============================================================================
// TRACE CONTEXT METHODS
// =============================================================================

func (tp TraceParent) String() string {
	return fmt.Sprintf("%02x-%s-%s-%02x",
		TraceSupportedVersion,
		tp.TraceID.String(),
		tp.SpanID.String(),
		tp.Flags)
}

func (tp TraceParent) CreateChild() TraceParent {
	gen := getIDGenerator()
	return TraceParent{
		TraceID: tp.TraceID,
		SpanID:  gen.NewSpanID(),
		Flags:   tp.Flags,
	}
}
