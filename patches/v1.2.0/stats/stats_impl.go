package stats

import (
	"net"
	"time"

	"go.stablerpc.io/grpc/metadata"
)

// ── Begin ────────────────────────────────────────────────────────────

type beginAdapter struct{ e *BeginEvent }

func (a *beginAdapter) isRPCStats()                       {}
func (a *beginAdapter) privateBegin()                     {}
func (a *beginAdapter) IsClient() bool                    { return a.e.Client }
func (a *beginAdapter) BeginTime() time.Time              { return a.e.BeginTime }
func (a *beginAdapter) FailFast() bool                    { return a.e.FailFast }
func (a *beginAdapter) IsClientStream() bool              { return a.e.IsClientStream }
func (a *beginAdapter) IsServerStream() bool              { return a.e.IsServerStream }
func (a *beginAdapter) IsTransparentRetryAttempt() bool   { return a.e.IsTransparentRetryAttempt }

// NewBegin creates a Begin stats event from the given data.
func NewBegin(e *BeginEvent) Begin { return &beginAdapter{e: e} }

// ── End ──────────────────────────────────────────────────────────────

type endAdapter struct{ e *EndEvent }

func (a *endAdapter) isRPCStats()          {}
func (a *endAdapter) privateEnd()          {}
func (a *endAdapter) IsClient() bool       { return a.e.Client }
func (a *endAdapter) BeginTime() time.Time { return a.e.BeginTime }
func (a *endAdapter) EndTime() time.Time   { return a.e.EndTime }
func (a *endAdapter) Trailer() metadata.MD { return a.e.Trailer }
func (a *endAdapter) Error() error         { return a.e.Error }

// NewEnd creates an End stats event from the given data.
func NewEnd(e *EndEvent) End { return &endAdapter{e: e} }

// ── InPayload ────────────────────────────────────────────────────────

type inPayloadAdapter struct{ e *InPayloadEvent }

func (a *inPayloadAdapter) isRPCStats()           {}
func (a *inPayloadAdapter) privateInPayload()     {}
func (a *inPayloadAdapter) IsClient() bool        { return a.e.Client }
func (a *inPayloadAdapter) Payload() any          { return a.e.Payload }
func (a *inPayloadAdapter) Data() []byte          { return a.e.Data }
func (a *inPayloadAdapter) Length() int            { return a.e.Length }
func (a *inPayloadAdapter) CompressedLength() int  { return a.e.CompressedLength }
func (a *inPayloadAdapter) WireLength() int        { return a.e.WireLength }
func (a *inPayloadAdapter) RecvTime() time.Time    { return a.e.RecvTime }

// NewInPayload creates an InPayload stats event from the given data.
func NewInPayload(e *InPayloadEvent) InPayload { return &inPayloadAdapter{e: e} }

// ── OutPayload ───────────────────────────────────────────────────────

type outPayloadAdapter struct{ e *OutPayloadEvent }

func (a *outPayloadAdapter) isRPCStats()           {}
func (a *outPayloadAdapter) privateOutPayload()    {}
func (a *outPayloadAdapter) IsClient() bool        { return a.e.Client }
func (a *outPayloadAdapter) Payload() any          { return a.e.Payload }
func (a *outPayloadAdapter) Data() []byte          { return a.e.Data }
func (a *outPayloadAdapter) Length() int            { return a.e.Length }
func (a *outPayloadAdapter) CompressedLength() int  { return a.e.CompressedLength }
func (a *outPayloadAdapter) WireLength() int        { return a.e.WireLength }
func (a *outPayloadAdapter) SentTime() time.Time    { return a.e.SentTime }

// NewOutPayload creates an OutPayload stats event from the given data.
func NewOutPayload(e *OutPayloadEvent) OutPayload { return &outPayloadAdapter{e: e} }

// ── InHeader ─────────────────────────────────────────────────────────

type inHeaderAdapter struct{ e *InHeaderEvent }

func (a *inHeaderAdapter) isRPCStats()            {}
func (a *inHeaderAdapter) privateInHeader()       {}
func (a *inHeaderAdapter) IsClient() bool         { return a.e.Client }
func (a *inHeaderAdapter) WireLength() int         { return a.e.WireLength }
func (a *inHeaderAdapter) Compression() string     { return a.e.Compression }
func (a *inHeaderAdapter) Header() metadata.MD     { return a.e.Header }
func (a *inHeaderAdapter) FullMethod() string      { return a.e.FullMethod }
func (a *inHeaderAdapter) RemoteAddr() net.Addr    { return a.e.RemoteAddr }
func (a *inHeaderAdapter) LocalAddr() net.Addr     { return a.e.LocalAddr }

// NewInHeader creates an InHeader stats event from the given data.
func NewInHeader(e *InHeaderEvent) InHeader { return &inHeaderAdapter{e: e} }

// ── OutHeader ────────────────────────────────────────────────────────

type outHeaderAdapter struct{ e *OutHeaderEvent }

func (a *outHeaderAdapter) isRPCStats()            {}
func (a *outHeaderAdapter) privateOutHeader()      {}
func (a *outHeaderAdapter) IsClient() bool         { return a.e.Client }
func (a *outHeaderAdapter) Compression() string     { return a.e.Compression }
func (a *outHeaderAdapter) Header() metadata.MD     { return a.e.Header }
func (a *outHeaderAdapter) FullMethod() string      { return a.e.FullMethod }
func (a *outHeaderAdapter) RemoteAddr() net.Addr    { return a.e.RemoteAddr }
func (a *outHeaderAdapter) LocalAddr() net.Addr     { return a.e.LocalAddr }
func (a *outHeaderAdapter) WireLength() int         { return a.e.WireLength }

// NewOutHeader creates an OutHeader stats event from the given data.
func NewOutHeader(e *OutHeaderEvent) OutHeader { return &outHeaderAdapter{e: e} }

// ── InTrailer ────────────────────────────────────────────────────────

type inTrailerAdapter struct{ e *InTrailerEvent }

func (a *inTrailerAdapter) isRPCStats()            {}
func (a *inTrailerAdapter) privateInTrailer()      {}
func (a *inTrailerAdapter) IsClient() bool         { return a.e.Client }
func (a *inTrailerAdapter) WireLength() int         { return a.e.WireLength }
func (a *inTrailerAdapter) Trailer() metadata.MD    { return a.e.Trailer }

// NewInTrailer creates an InTrailer stats event from the given data.
func NewInTrailer(e *InTrailerEvent) InTrailer { return &inTrailerAdapter{e: e} }

// ── OutTrailer ───────────────────────────────────────────────────────

type outTrailerAdapter struct{ e *OutTrailerEvent }

func (a *outTrailerAdapter) isRPCStats()            {}
func (a *outTrailerAdapter) privateOutTrailer()     {}
func (a *outTrailerAdapter) IsClient() bool         { return a.e.Client }
func (a *outTrailerAdapter) WireLength() int         { return a.e.WireLength }
func (a *outTrailerAdapter) Trailer() metadata.MD    { return a.e.Trailer }

// NewOutTrailer creates an OutTrailer stats event from the given data.
func NewOutTrailer(e *OutTrailerEvent) OutTrailer { return &outTrailerAdapter{e: e} }

// ── ConnBegin ────────────────────────────────────────────────────────

type connBeginAdapter struct{ e *ConnBeginEvent }

func (a *connBeginAdapter) isConnStats()          {}
func (a *connBeginAdapter) privateConnBegin()     {}
func (a *connBeginAdapter) IsClient() bool        { return a.e.Client }

// NewConnBegin creates a ConnBegin stats event from the given data.
func NewConnBegin(e *ConnBeginEvent) ConnBegin { return &connBeginAdapter{e: e} }

// ── ConnEnd ──────────────────────────────────────────────────────────

type connEndAdapter struct{ e *ConnEndEvent }

func (a *connEndAdapter) isConnStats()          {}
func (a *connEndAdapter) privateConnEnd()       {}
func (a *connEndAdapter) IsClient() bool        { return a.e.Client }

// NewConnEnd creates a ConnEnd stats event from the given data.
func NewConnEnd(e *ConnEndEvent) ConnEnd { return &connEndAdapter{e: e} }

// ── DelayedPickComplete ──────────────────────────────────────────────

type delayedPickCompleteAdapter struct{}

func (delayedPickCompleteAdapter) isRPCStats()                  {}
func (delayedPickCompleteAdapter) privateDelayedPickComplete()  {}
func (delayedPickCompleteAdapter) IsClient() bool               { return true }

// NewDelayedPickComplete creates a DelayedPickComplete stats event.
func NewDelayedPickComplete() DelayedPickComplete { return delayedPickCompleteAdapter{} }
