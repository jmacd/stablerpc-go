// historical-check exercises the grpc-go API surface that
// opentelemetry-go uses, compiled against stablerpc-go.
package main

import (
"context"
"fmt"

"go.stablerpc.io/grpc"
"go.stablerpc.io/grpc/backoff"
"go.stablerpc.io/grpc/codes"
"go.stablerpc.io/grpc/credentials"
"go.stablerpc.io/grpc/credentials/insecure"
"go.stablerpc.io/grpc/metadata"
"go.stablerpc.io/grpc/status"
)

// Exercises the API surface OTel uses across versions
func main() {
// Connection (modern API)
conn, err := grpc.NewClient("localhost:4317",
grpc.WithTransportCredentials(insecure.NewCredentials()),
grpc.WithUserAgent("otel-test/1.0"),
grpc.WithConnectParams(grpc.ConnectParams{
Backoff: backoff.DefaultConfig,
}),
)
if err != nil {
panic(err)
}
defer conn.Close()

// Types that OTel uses
var _ *grpc.ClientConn = conn
var _ []grpc.DialOption
var _ credentials.TransportCredentials

// Metadata
md := metadata.New(map[string]string{"key": "val"})
ctx := metadata.NewOutgoingContext(context.Background(), md)
md2, _ := metadata.FromOutgoingContext(ctx)
_ = metadata.Join(md, md2)

// Status codes (used for retry logic)
for _, c := range []codes.Code{
codes.OK, codes.Canceled, codes.DeadlineExceeded,
codes.Aborted, codes.OutOfRange, codes.Unavailable,
codes.DataLoss, codes.ResourceExhausted,
} {
_ = c.String()
}

// Status (error handling)
err = status.Error(codes.Unavailable, "test")
s := status.Convert(err)
_ = s.Code()
_ = s.Message()

fmt.Println("OK")
}
