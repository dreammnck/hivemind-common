package app

import (
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

const traceparentHeaderKey = "traceparent"
const supportedVersion = 0
const TraceFlagsSampled = 1

type TraceID [16]byte
type SpanID [8]byte
type TraceFlags byte

func (id SpanID) String() string {
	return hex.EncodeToString(id[:])
}

func (id TraceID) String() string {
	return hex.EncodeToString(id[:])
}

type TraceParent struct {
	TraceID    TraceID
	SpanID     SpanID
	TraceFlags TraceFlags
}

var (
	ErrEmptyTraceParent = errors.New("empty traceparent")
	ErrWrongTraceParent = errors.New("wrong traceparent")
	ErrInvalidTraceID   = errors.New("invalid trace ID (all zeros)")
	ErrInvalidSpanID    = errors.New("invalid span ID (all zeros)")
)

func NewTraceParent() TraceParent {
	sp := TraceParent{}
	id := defIDGenerator()
	sp.TraceID = id.NewTraceID()
	sp.SpanID = id.NewSpanID()
	sp.TraceFlags = TraceFlagsSampled

	return sp
}

func (tp TraceParent) String() string {
	return fmt.Sprintf("%02x-%s-%s-%02x",
		supportedVersion,
		tp.TraceID.String(),
		tp.SpanID.String(),
		tp.TraceFlags)
}

var emptyTrace = TraceParent{}

func (id TraceID) IsValid() bool {
	for _, b := range id {
		if b != 0 {
			return true
		}
	}
	return false
}

func (id SpanID) IsValid() bool {
	for _, b := range id {
		if b != 0 {
			return true
		}
	}
	return false
}

func Parse(parent string) (TraceParent, error) {
	if parent == "" {
		return emptyTrace, ErrEmptyTraceParent
	}

	token := strings.Split(parent, "-")
	if len(token) != 4 {
		return emptyTrace, ErrWrongTraceParent
	}
	if len(token[0]) != 2 {
		return emptyTrace, ErrWrongTraceParent
	}
	version, err := strconv.ParseUint(token[0], 16, 8)
	if err != nil {
		return emptyTrace, ErrWrongTraceParent
	}
	if int(version) != supportedVersion {
		return emptyTrace, ErrWrongTraceParent
	}

	traceIDBytes, err := hex.DecodeString(token[1])
	if err != nil {
		return emptyTrace, err
	}
	if len(traceIDBytes) != 16 {
		return emptyTrace, ErrWrongTraceParent
	}

	spanIDBytes, err := hex.DecodeString(token[2])
	if err != nil {
		return emptyTrace, err
	}
	if len(spanIDBytes) != 8 {
		return emptyTrace, ErrWrongTraceParent
	}

	traceFlagsBytes, err := hex.DecodeString(token[3])
	if err != nil {
		return emptyTrace, err
	}
	if len(traceFlagsBytes) != 1 {
		return emptyTrace, ErrWrongTraceParent
	}

	var sp TraceParent
	copy(sp.TraceID[:], traceIDBytes)
	copy(sp.SpanID[:], spanIDBytes)
	sp.TraceFlags = TraceFlags(traceFlagsBytes[0])
	if !sp.TraceID.IsValid() {
		return emptyTrace, ErrInvalidTraceID
	}
	if !sp.SpanID.IsValid() {
		return emptyTrace, ErrInvalidSpanID
	}

	return sp, nil
}

var (
	globalIDGenerator *defaultIDGenerator
	idGeneratorOnce   sync.Once
)

func defIDGenerator() *defaultIDGenerator {
	idGeneratorOnce.Do(func() {
		gen := &defaultIDGenerator{}
		var seed [32]byte
		if _, err := crand.Read(seed[:]); err != nil {
			slog.Error("failed to seed trace generator", "error", err)
			seed[0] = 1
		}
		gen.randSource = rand.NewChaCha8(seed)
		globalIDGenerator = gen
	})
	return globalIDGenerator
}

type defaultIDGenerator struct {
	sync.Mutex
	randSource *rand.ChaCha8
}

func (gen *defaultIDGenerator) NewSpanID() SpanID {
	gen.Lock()
	defer gen.Unlock()
	var sid SpanID
	if _, err := gen.randSource.Read(sid[:]); err != nil {
		slog.Error("failed to generate span ID", "error", err)
		sid[7] = 1
		return sid
	}
	if !sid.IsValid() {
		// W3C Trace Context forbids all-zero IDs; force non-zero deterministically.
		sid[7] = 1
	}
	return sid
}

// NewTraceID returns a non-zero trace ID from a randomly-chosen sequence.
// mu should be held while this function is called.
func (gen *defaultIDGenerator) NewTraceID() TraceID {
	gen.Lock()
	defer gen.Unlock()
	var tid TraceID
	if _, err := gen.randSource.Read(tid[:]); err != nil {
		slog.Error("failed to generate trace ID", "error", err)
		tid[15] = 1
		return tid
	}
	if !tid.IsValid() {
		// W3C Trace Context forbids all-zero IDs; force non-zero deterministically.
		tid[15] = 1
	}
	return tid
}

func TraceContextTraceIDMiddleware(headerKey string) gin.HandlerFunc {
	hk := headerKey
	if hk == "" {
		hk = traceparentHeaderKey
	}

	return func(c *gin.Context) {
		if refID, ok := c.Request.Context().Value(refIDKey).(string); ok && refID != "" {
			c.Next()
			return
		}

		parent := c.Request.Header.Get(hk)
		if parent == "" {
			slog.DebugContext(c.Request.Context(), "missing traceparent", slog.String("header-key", hk))
			refID := NewTraceParent().TraceID.String()
			c.Request = c.Request.WithContext(newRefIDContext(c.Request.Context(), refID))
			c.Next()
			return
		}

		tp, err := Parse(parent)
		if err != nil {
			slog.DebugContext(c.Request.Context(), "invalid traceparent", slog.String("header-key", hk), slog.Any("error", err))
			refID := NewTraceParent().TraceID.String()
			c.Request = c.Request.WithContext(newRefIDContext(c.Request.Context(), refID))
			c.Next()
			return
		}

		c.Request = c.Request.WithContext(newRefIDContext(c.Request.Context(), tp.TraceID.String()))
		c.Next()
	}
}
