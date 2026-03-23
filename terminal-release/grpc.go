// Terminal release of google.golang.org/grpc.
// All symbols forward to go.stablerpc.io/grpc with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package grpc

import (
	stablerpc "go.stablerpc.io/grpc"
	"context"
	"go.stablerpc.io/grpc/balancer"
	"go.stablerpc.io/grpc/codes"
	"go.stablerpc.io/grpc/credentials"
	"go.stablerpc.io/grpc/encoding"
	"go.stablerpc.io/grpc/keepalive"
	"go.stablerpc.io/grpc/metadata"
	"go.stablerpc.io/grpc/naming"
	"go.stablerpc.io/grpc/peer"
	"go.stablerpc.io/grpc/resolver"
	"go.stablerpc.io/grpc/stats"
	"go.stablerpc.io/grpc/tap"
	"net"
	"time"
)

// Types

//go:fix inline
type AddrMetadataGRPCLB = stablerpc.AddrMetadataGRPCLB

//go:fix inline
type Address = stablerpc.Address

//go:fix inline
type AddressType = stablerpc.AddressType

//go:fix inline
type BackoffConfig = stablerpc.BackoffConfig

//go:fix inline
type Balancer = stablerpc.Balancer

//go:fix inline
type BalancerConfig = stablerpc.BalancerConfig

//go:fix inline
type BalancerGetOptions = stablerpc.BalancerGetOptions

//go:fix inline
type BidiStreamingClient[Req any, Res any] = stablerpc.BidiStreamingClient[Req, Res]

//go:fix inline
type BidiStreamingServer[Req any, Res any] = stablerpc.BidiStreamingServer[Req, Res]

//go:fix inline
type CallOption = stablerpc.CallOption

//go:fix inline
type ClientConn = stablerpc.ClientConn

//go:fix inline
type ClientConnInterface = stablerpc.ClientConnInterface

//go:fix inline
type ClientStream = stablerpc.ClientStream

//go:fix inline
type ClientStreamingClient[Req any, Res any] = stablerpc.ClientStreamingClient[Req, Res]

//go:fix inline
type ClientStreamingServer[Req any, Res any] = stablerpc.ClientStreamingServer[Req, Res]

//go:fix inline
type Codec = stablerpc.Codec

//go:fix inline
type Compressor = stablerpc.Compressor

//go:fix inline
type CompressorCallOption = stablerpc.CompressorCallOption

//go:fix inline
type ConnectParams = stablerpc.ConnectParams

//go:fix inline
type ConnectivityState = stablerpc.ConnectivityState

//go:fix inline
type ContentSubtypeCallOption = stablerpc.ContentSubtypeCallOption

//go:fix inline
type CustomCodecCallOption = stablerpc.CustomCodecCallOption

//go:fix inline
type Decompressor = stablerpc.Decompressor

//go:fix inline
type DialOption = stablerpc.DialOption

//go:fix inline
type EmptyCallOption = stablerpc.EmptyCallOption

//go:fix inline
type EmptyDialOption = stablerpc.EmptyDialOption

//go:fix inline
type EmptyServerOption = stablerpc.EmptyServerOption

//go:fix inline
type FailFastCallOption = stablerpc.FailFastCallOption

//go:fix inline
type ForceCodecCallOption = stablerpc.ForceCodecCallOption

//go:fix inline
type ForceCodecV2CallOption = stablerpc.ForceCodecV2CallOption

//go:fix inline
type GenericClientStream[Req any, Res any] = stablerpc.GenericClientStream[Req, Res]

//go:fix inline
type GenericServerStream[Req any, Res any] = stablerpc.GenericServerStream[Req, Res]

//go:fix inline
type HeaderCallOption = stablerpc.HeaderCallOption

//go:fix inline
type MaxHeaderListSizeDialOption = stablerpc.MaxHeaderListSizeDialOption

//go:fix inline
type MaxHeaderListSizeServerOption = stablerpc.MaxHeaderListSizeServerOption

//go:fix inline
type MaxRecvMsgSizeCallOption = stablerpc.MaxRecvMsgSizeCallOption

//go:fix inline
type MaxRetryRPCBufferSizeCallOption = stablerpc.MaxRetryRPCBufferSizeCallOption

//go:fix inline
type MaxSendMsgSizeCallOption = stablerpc.MaxSendMsgSizeCallOption

//go:fix inline
type MethodConfig = stablerpc.MethodConfig

//go:fix inline
type MethodDesc = stablerpc.MethodDesc

//go:fix inline
type MethodHandler = stablerpc.MethodHandler

//go:fix inline
type MethodInfo = stablerpc.MethodInfo

//go:fix inline
type OnFinishCallOption = stablerpc.OnFinishCallOption

//go:fix inline
type PeerCallOption = stablerpc.PeerCallOption

//go:fix inline
type PerRPCCredsCallOption = stablerpc.PerRPCCredsCallOption

//go:fix inline
type PreparedMsg = stablerpc.PreparedMsg

//go:fix inline
type RetryPolicy = stablerpc.RetryPolicy

//go:fix inline
type Server = stablerpc.Server

//go:fix inline
type ServerOption = stablerpc.ServerOption

//go:fix inline
type ServerStream = stablerpc.ServerStream

//go:fix inline
type ServerStreamingClient[Res any] = stablerpc.ServerStreamingClient[Res]

//go:fix inline
type ServerStreamingServer[Res any] = stablerpc.ServerStreamingServer[Res]

//go:fix inline
type ServerTransportStream = stablerpc.ServerTransportStream

//go:fix inline
type ServiceConfig = stablerpc.ServiceConfig

//go:fix inline
type ServiceDesc = stablerpc.ServiceDesc

//go:fix inline
type ServiceInfo = stablerpc.ServiceInfo

//go:fix inline
type ServiceRegistrar = stablerpc.ServiceRegistrar

//go:fix inline
type SharedBufferPool = stablerpc.SharedBufferPool

//go:fix inline
type StaticMethodCallOption = stablerpc.StaticMethodCallOption

//go:fix inline
type Stream = stablerpc.Stream

//go:fix inline
type StreamClientInterceptor = stablerpc.StreamClientInterceptor

//go:fix inline
type StreamDesc = stablerpc.StreamDesc

//go:fix inline
type StreamHandler = stablerpc.StreamHandler

//go:fix inline
type StreamServerInfo = stablerpc.StreamServerInfo

//go:fix inline
type StreamServerInterceptor = stablerpc.StreamServerInterceptor

//go:fix inline
type Streamer = stablerpc.Streamer

//go:fix inline
type TrailerCallOption = stablerpc.TrailerCallOption

//go:fix inline
type UnaryClientInterceptor = stablerpc.UnaryClientInterceptor

//go:fix inline
type UnaryHandler = stablerpc.UnaryHandler

//go:fix inline
type UnaryInvoker = stablerpc.UnaryInvoker

//go:fix inline
type UnaryServerInfo = stablerpc.UnaryServerInfo

//go:fix inline
type UnaryServerInterceptor = stablerpc.UnaryServerInterceptor

// Constants

//go:fix inline
const Backend = stablerpc.Backend

//go:fix inline
const Connecting = stablerpc.Connecting

//go:fix inline
const GRPCLB = stablerpc.GRPCLB

//go:fix inline
const Idle = stablerpc.Idle

//go:fix inline
const Ready = stablerpc.Ready

//go:fix inline
const Shutdown = stablerpc.Shutdown

//go:fix inline
const SupportPackageIsVersion3 = stablerpc.SupportPackageIsVersion3

//go:fix inline
const SupportPackageIsVersion4 = stablerpc.SupportPackageIsVersion4

//go:fix inline
const SupportPackageIsVersion5 = stablerpc.SupportPackageIsVersion5

//go:fix inline
const SupportPackageIsVersion6 = stablerpc.SupportPackageIsVersion6

//go:fix inline
const SupportPackageIsVersion7 = stablerpc.SupportPackageIsVersion7

//go:fix inline
const SupportPackageIsVersion8 = stablerpc.SupportPackageIsVersion8

//go:fix inline
const SupportPackageIsVersion9 = stablerpc.SupportPackageIsVersion9

//go:fix inline
const TransientFailure = stablerpc.TransientFailure

// Variables (not inline-able)

var DefaultBackoffConfig = stablerpc.DefaultBackoffConfig

var EnableTracing = stablerpc.EnableTracing

var ErrClientConnClosing = stablerpc.ErrClientConnClosing

var ErrClientConnTimeout = stablerpc.ErrClientConnTimeout

var ErrServerStopped = stablerpc.ErrServerStopped

var PickFirstBalancerName = stablerpc.PickFirstBalancerName

// Functions

//go:fix inline
func CallContentSubtype(contentSubtype string) CallOption {
	return stablerpc.CallContentSubtype(contentSubtype)
}

//go:fix inline
func CallCustomCodec(codec Codec) CallOption {
	return stablerpc.CallCustomCodec(codec)
}

//go:fix inline
func ChainStreamInterceptor(interceptors ...StreamServerInterceptor) ServerOption {
	return stablerpc.ChainStreamInterceptor(interceptors...)
}

//go:fix inline
func ChainUnaryInterceptor(interceptors ...UnaryServerInterceptor) ServerOption {
	return stablerpc.ChainUnaryInterceptor(interceptors...)
}

//go:fix inline
func ClientSupportedCompressors(ctx context.Context) ([]string, error) {
	return stablerpc.ClientSupportedCompressors(ctx)
}

//go:fix inline
func Code(err error) codes.Code {
	return stablerpc.Code(err)
}

//go:fix inline
func ConnectionTimeout(d time.Duration) ServerOption {
	return stablerpc.ConnectionTimeout(d)
}

//go:fix inline
func Creds(c credentials.TransportCredentials) ServerOption {
	return stablerpc.Creds(c)
}

//go:fix inline
func CustomCodec(codec Codec) ServerOption {
	return stablerpc.CustomCodec(codec)
}

//go:fix inline
func Dial(target string, opts ...DialOption) (*ClientConn, error) {
	return stablerpc.Dial(target, opts...)
}

//go:fix inline
func DialContext(ctx context.Context, target string, opts ...DialOption) (conn *ClientConn, err error) {
	return stablerpc.DialContext(ctx, target, opts...)
}

//go:fix inline
func ErrorDesc(err error) string {
	return stablerpc.ErrorDesc(err)
}

//go:fix inline
func Errorf(c codes.Code, format string, a ...any) error {
	return stablerpc.Errorf(c, format, a...)
}

//go:fix inline
func FailFast(failFast bool) CallOption {
	return stablerpc.FailFast(failFast)
}

//go:fix inline
func FailOnNonTempDialError(f bool) DialOption {
	return stablerpc.FailOnNonTempDialError(f)
}

//go:fix inline
func ForceCodec(codec encoding.Codec) CallOption {
	return stablerpc.ForceCodec(codec)
}

//go:fix inline
func ForceCodecV2(codec encoding.CodecV2) CallOption {
	return stablerpc.ForceCodecV2(codec)
}

//go:fix inline
func ForceServerCodec(codec encoding.Codec) ServerOption {
	return stablerpc.ForceServerCodec(codec)
}

//go:fix inline
func ForceServerCodecV2(codecV2 encoding.CodecV2) ServerOption {
	return stablerpc.ForceServerCodecV2(codecV2)
}

//go:fix inline
func Header(md *metadata.MD) CallOption {
	return stablerpc.Header(md)
}

//go:fix inline
func HeaderTableSize(s uint32) ServerOption {
	return stablerpc.HeaderTableSize(s)
}

//go:fix inline
func InTapHandle(h tap.ServerInHandle) ServerOption {
	return stablerpc.InTapHandle(h)
}

//go:fix inline
func InitialConnWindowSize(s int32) ServerOption {
	return stablerpc.InitialConnWindowSize(s)
}

//go:fix inline
func InitialWindowSize(s int32) ServerOption {
	return stablerpc.InitialWindowSize(s)
}

//go:fix inline
func Invoke(ctx context.Context, method string, args any, reply any, cc *ClientConn, opts ...CallOption) error {
	return stablerpc.Invoke(ctx, method, args, reply, cc, opts...)
}

//go:fix inline
func KeepaliveEnforcementPolicy(kep keepalive.EnforcementPolicy) ServerOption {
	return stablerpc.KeepaliveEnforcementPolicy(kep)
}

//go:fix inline
func KeepaliveParams(kp keepalive.ServerParameters) ServerOption {
	return stablerpc.KeepaliveParams(kp)
}

//go:fix inline
func MaxCallRecvMsgSize(bytes int) CallOption {
	return stablerpc.MaxCallRecvMsgSize(bytes)
}

//go:fix inline
func MaxCallSendMsgSize(bytes int) CallOption {
	return stablerpc.MaxCallSendMsgSize(bytes)
}

//go:fix inline
func MaxConcurrentStreams(n uint32) ServerOption {
	return stablerpc.MaxConcurrentStreams(n)
}

//go:fix inline
func MaxHeaderListSize(s uint32) ServerOption {
	return stablerpc.MaxHeaderListSize(s)
}

//go:fix inline
func MaxMsgSize(m int) ServerOption {
	return stablerpc.MaxMsgSize(m)
}

//go:fix inline
func MaxRecvMsgSize(m int) ServerOption {
	return stablerpc.MaxRecvMsgSize(m)
}

//go:fix inline
func MaxRetryRPCBufferSize(bytes int) CallOption {
	return stablerpc.MaxRetryRPCBufferSize(bytes)
}

//go:fix inline
func MaxSendMsgSize(m int) ServerOption {
	return stablerpc.MaxSendMsgSize(m)
}

//go:fix inline
func Method(ctx context.Context) (string, bool) {
	return stablerpc.Method(ctx)
}

//go:fix inline
func MethodFromServerStream(stream ServerStream) (string, bool) {
	return stablerpc.MethodFromServerStream(stream)
}

//go:fix inline
func NewClient(target string, opts ...DialOption) (conn *ClientConn, err error) {
	return stablerpc.NewClient(target, opts...)
}

//go:fix inline
func NewClientStream(ctx context.Context, desc *StreamDesc, cc *ClientConn, method string, opts ...CallOption) (ClientStream, error) {
	return stablerpc.NewClientStream(ctx, desc, cc, method, opts...)
}

//go:fix inline
func NewContextWithServerTransportStream(ctx context.Context, stream ServerTransportStream) context.Context {
	return stablerpc.NewContextWithServerTransportStream(ctx, stream)
}

//go:fix inline
func NewGRPCLBBalancer(p0 naming.Resolver) Balancer {
	return stablerpc.NewGRPCLBBalancer(p0)
}

//go:fix inline
func NewGZIPCompressor() Compressor {
	return stablerpc.NewGZIPCompressor()
}

//go:fix inline
func NewGZIPCompressorWithLevel(level int) (Compressor, error) {
	return stablerpc.NewGZIPCompressorWithLevel(level)
}

//go:fix inline
func NewGZIPDecompressor() Decompressor {
	return stablerpc.NewGZIPDecompressor()
}

//go:fix inline
func NewLBBuilderWithFallbackTimeout(p0 time.Duration) balancer.Builder {
	return stablerpc.NewLBBuilderWithFallbackTimeout(p0)
}

//go:fix inline
func NewServer(opt ...ServerOption) *Server {
	return stablerpc.NewServer(opt...)
}

//go:fix inline
func NewServiceConfig(methods map[string]MethodConfig) ServiceConfig {
	return stablerpc.NewServiceConfig(methods)
}

//go:fix inline
func NewSharedBufferPool() SharedBufferPool {
	return stablerpc.NewSharedBufferPool()
}

//go:fix inline
func NumStreamWorkers(numServerWorkers uint32) ServerOption {
	return stablerpc.NumStreamWorkers(numServerWorkers)
}

//go:fix inline
func OnFinish(onFinish func(err error)) CallOption {
	return stablerpc.OnFinish(onFinish)
}

//go:fix inline
func Peer(p *peer.Peer) CallOption {
	return stablerpc.Peer(p)
}

//go:fix inline
func PerRPCCredentials(creds credentials.PerRPCCredentials) CallOption {
	return stablerpc.PerRPCCredentials(creds)
}

//go:fix inline
func RPCCompressor(cp Compressor) ServerOption {
	return stablerpc.RPCCompressor(cp)
}

//go:fix inline
func RPCDecompressor(dc Decompressor) ServerOption {
	return stablerpc.RPCDecompressor(dc)
}

//go:fix inline
func ReadBufferSize(s int) ServerOption {
	return stablerpc.ReadBufferSize(s)
}

//go:fix inline
func RecvBufferPool(bufferPool SharedBufferPool) ServerOption {
	return stablerpc.RecvBufferPool(bufferPool)
}

//go:fix inline
func RoundRobin(p0 naming.Resolver) Balancer {
	return stablerpc.RoundRobin(p0)
}

//go:fix inline
func SendHeader(ctx context.Context, md metadata.MD) error {
	return stablerpc.SendHeader(ctx, md)
}

//go:fix inline
func ServerTransportStreamFromContext(ctx context.Context) ServerTransportStream {
	return stablerpc.ServerTransportStreamFromContext(ctx)
}

//go:fix inline
func SetHeader(ctx context.Context, md metadata.MD) error {
	return stablerpc.SetHeader(ctx, md)
}

//go:fix inline
func SetSendCompressor(ctx context.Context, name string) error {
	return stablerpc.SetSendCompressor(ctx, name)
}

//go:fix inline
func SetTrailer(ctx context.Context, md metadata.MD) error {
	return stablerpc.SetTrailer(ctx, md)
}

//go:fix inline
func SharedWriteBuffer(val bool) ServerOption {
	return stablerpc.SharedWriteBuffer(val)
}

//go:fix inline
func StaticMethod() CallOption {
	return stablerpc.StaticMethod()
}

//go:fix inline
func StatsHandler(h stats.Handler) ServerOption {
	return stablerpc.StatsHandler(h)
}

//go:fix inline
func StreamInterceptor(i StreamServerInterceptor) ServerOption {
	return stablerpc.StreamInterceptor(i)
}

//go:fix inline
func Trailer(md *metadata.MD) CallOption {
	return stablerpc.Trailer(md)
}

//go:fix inline
func UnaryInterceptor(i UnaryServerInterceptor) ServerOption {
	return stablerpc.UnaryInterceptor(i)
}

//go:fix inline
func UnknownServiceHandler(streamHandler StreamHandler) ServerOption {
	return stablerpc.UnknownServiceHandler(streamHandler)
}

//go:fix inline
func UseCompressor(name string) CallOption {
	return stablerpc.UseCompressor(name)
}

//go:fix inline
func Version() string {
	return stablerpc.Version()
}

//go:fix inline
func WaitForHandlers(w bool) ServerOption {
	return stablerpc.WaitForHandlers(w)
}

//go:fix inline
func WaitForReady(waitForReady bool) CallOption {
	return stablerpc.WaitForReady(waitForReady)
}

//go:fix inline
func WithAuthority(a string) DialOption {
	return stablerpc.WithAuthority(a)
}

//go:fix inline
func WithBackoffConfig(b BackoffConfig) DialOption {
	return stablerpc.WithBackoffConfig(b)
}

//go:fix inline
func WithBackoffMaxDelay(md time.Duration) DialOption {
	return stablerpc.WithBackoffMaxDelay(md)
}

//go:fix inline
func WithBalancer(b Balancer) DialOption {
	return stablerpc.WithBalancer(b)
}

//go:fix inline
func WithBalancerBuilder(p0 balancer.Builder) DialOption {
	return stablerpc.WithBalancerBuilder(p0)
}

//go:fix inline
func WithBalancerName(balancerName string) DialOption {
	return stablerpc.WithBalancerName(balancerName)
}

//go:fix inline
func WithBlock() DialOption {
	return stablerpc.WithBlock()
}

//go:fix inline
func WithChainStreamInterceptor(interceptors ...StreamClientInterceptor) DialOption {
	return stablerpc.WithChainStreamInterceptor(interceptors...)
}

//go:fix inline
func WithChainUnaryInterceptor(interceptors ...UnaryClientInterceptor) DialOption {
	return stablerpc.WithChainUnaryInterceptor(interceptors...)
}

//go:fix inline
func WithChannelzParentID(p0 int64) DialOption {
	return stablerpc.WithChannelzParentID(p0)
}

//go:fix inline
func WithCodec(c Codec) DialOption {
	return stablerpc.WithCodec(c)
}

//go:fix inline
func WithCompressor(cp Compressor) DialOption {
	return stablerpc.WithCompressor(cp)
}

//go:fix inline
func WithConnectParams(p ConnectParams) DialOption {
	return stablerpc.WithConnectParams(p)
}

//go:fix inline
func WithContextDialer(f func(context.Context, string) (net.Conn, error)) DialOption {
	return stablerpc.WithContextDialer(f)
}

//go:fix inline
func WithCredentialsBundle(b credentials.Bundle) DialOption {
	return stablerpc.WithCredentialsBundle(b)
}

//go:fix inline
func WithDecompressor(dc Decompressor) DialOption {
	return stablerpc.WithDecompressor(dc)
}

//go:fix inline
func WithDefaultCallOptions(cos ...CallOption) DialOption {
	return stablerpc.WithDefaultCallOptions(cos...)
}

//go:fix inline
func WithDefaultServiceConfig(s string) DialOption {
	return stablerpc.WithDefaultServiceConfig(s)
}

//go:fix inline
func WithDialer(f func(string, time.Duration) (net.Conn, error)) DialOption {
	return stablerpc.WithDialer(f)
}

//go:fix inline
func WithDisableHealthCheck() DialOption {
	return stablerpc.WithDisableHealthCheck()
}

//go:fix inline
func WithDisableRetry() DialOption {
	return stablerpc.WithDisableRetry()
}

//go:fix inline
func WithDisableServiceConfig() DialOption {
	return stablerpc.WithDisableServiceConfig()
}

//go:fix inline
func WithIdleTimeout(d time.Duration) DialOption {
	return stablerpc.WithIdleTimeout(d)
}

//go:fix inline
func WithInitialConnWindowSize(s int32) DialOption {
	return stablerpc.WithInitialConnWindowSize(s)
}

//go:fix inline
func WithInitialWindowSize(s int32) DialOption {
	return stablerpc.WithInitialWindowSize(s)
}

//go:fix inline
func WithInsecure() DialOption {
	return stablerpc.WithInsecure()
}

//go:fix inline
func WithKeepaliveParams(kp keepalive.ClientParameters) DialOption {
	return stablerpc.WithKeepaliveParams(kp)
}

//go:fix inline
func WithLocalDNSResolution() DialOption {
	return stablerpc.WithLocalDNSResolution()
}

//go:fix inline
func WithMaxCallAttempts(n int) DialOption {
	return stablerpc.WithMaxCallAttempts(n)
}

//go:fix inline
func WithMaxHeaderListSize(s uint32) DialOption {
	return stablerpc.WithMaxHeaderListSize(s)
}

//go:fix inline
func WithMaxMsgSize(s int) DialOption {
	return stablerpc.WithMaxMsgSize(s)
}

//go:fix inline
func WithNoProxy() DialOption {
	return stablerpc.WithNoProxy()
}

//go:fix inline
func WithPerRPCCredentials(creds credentials.PerRPCCredentials) DialOption {
	return stablerpc.WithPerRPCCredentials(creds)
}

//go:fix inline
func WithReadBufferSize(s int) DialOption {
	return stablerpc.WithReadBufferSize(s)
}

//go:fix inline
func WithRecvBufferPool(bufferPool SharedBufferPool) DialOption {
	return stablerpc.WithRecvBufferPool(bufferPool)
}

//go:fix inline
func WithResolverUserOptions(p0 interface{}) DialOption {
	return stablerpc.WithResolverUserOptions(p0)
}

//go:fix inline
func WithResolvers(rs ...resolver.Builder) DialOption {
	return stablerpc.WithResolvers(rs...)
}

//go:fix inline
func WithReturnConnectionError() DialOption {
	return stablerpc.WithReturnConnectionError()
}

//go:fix inline
func WithServiceConfig(p0 <-chan ServiceConfig) DialOption {
	return stablerpc.WithServiceConfig(p0)
}

//go:fix inline
func WithSharedWriteBuffer(val bool) DialOption {
	return stablerpc.WithSharedWriteBuffer(val)
}

//go:fix inline
func WithStatsHandler(h stats.Handler) DialOption {
	return stablerpc.WithStatsHandler(h)
}

//go:fix inline
func WithStreamInterceptor(f StreamClientInterceptor) DialOption {
	return stablerpc.WithStreamInterceptor(f)
}

//go:fix inline
func WithTimeout(d time.Duration) DialOption {
	return stablerpc.WithTimeout(d)
}

//go:fix inline
func WithTransportCredentials(creds credentials.TransportCredentials) DialOption {
	return stablerpc.WithTransportCredentials(creds)
}

//go:fix inline
func WithUnaryInterceptor(f UnaryClientInterceptor) DialOption {
	return stablerpc.WithUnaryInterceptor(f)
}

//go:fix inline
func WithUserAgent(s string) DialOption {
	return stablerpc.WithUserAgent(s)
}

//go:fix inline
func WithWaitForHandshake() DialOption {
	return stablerpc.WithWaitForHandshake()
}

//go:fix inline
func WithWriteBufferSize(s int) DialOption {
	return stablerpc.WithWriteBufferSize(s)
}

//go:fix inline
func WriteBufferSize(s int) ServerOption {
	return stablerpc.WriteBufferSize(s)
}

