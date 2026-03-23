// Terminal release of google.golang.org/grpc/credentials.
// All symbols forward to go.stablerpc.io/grpc/credentials with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package credentials

import (
	stablecredentials "go.stablerpc.io/grpc/credentials"
	"context"
	"crypto/tls"
	"crypto/x509"
)

// Types

type AuthInfo = stablecredentials.AuthInfo

type Bundle = stablecredentials.Bundle

type ChannelzSecurityInfo = stablecredentials.ChannelzSecurityInfo

type ChannelzSecurityValue = stablecredentials.ChannelzSecurityValue

type ClientHandshakeInfo = stablecredentials.ClientHandshakeInfo

type CommonAuthInfo = stablecredentials.CommonAuthInfo

type OtherChannelzSecurityValue = stablecredentials.OtherChannelzSecurityValue

type PerRPCCredentials = stablecredentials.PerRPCCredentials

type ProtocolInfo = stablecredentials.ProtocolInfo

type RequestInfo = stablecredentials.RequestInfo

type SecurityLevel = stablecredentials.SecurityLevel

type TLSChannelzSecurityValue = stablecredentials.TLSChannelzSecurityValue

type TLSInfo = stablecredentials.TLSInfo

type TransportCredentials = stablecredentials.TransportCredentials

// Constants

//go:fix inline
const IntegrityOnly = stablecredentials.IntegrityOnly

//go:fix inline
const Invalid = stablecredentials.Invalid

//go:fix inline
const InvalidSecurityLevel = stablecredentials.InvalidSecurityLevel

//go:fix inline
const NoSecurity = stablecredentials.NoSecurity

//go:fix inline
const PrivacyAndIntegrity = stablecredentials.PrivacyAndIntegrity

// Variables (not inline-able)

var ErrConnDispatched = stablecredentials.ErrConnDispatched

// Functions

//go:fix inline
func CheckSecurityLevel(ai AuthInfo, level SecurityLevel) error {
	return stablecredentials.CheckSecurityLevel(ai, level)
}

//go:fix inline
func ClientHandshakeInfoFromContext(ctx context.Context) ClientHandshakeInfo {
	return stablecredentials.ClientHandshakeInfoFromContext(ctx)
}

//go:fix inline
func NewClientTLSFromCert(cp *x509.CertPool, serverNameOverride string) TransportCredentials {
	return stablecredentials.NewClientTLSFromCert(cp, serverNameOverride)
}

//go:fix inline
func NewClientTLSFromFile(certFile string, serverNameOverride string) (TransportCredentials, error) {
	return stablecredentials.NewClientTLSFromFile(certFile, serverNameOverride)
}

//go:fix inline
func NewServerTLSFromCert(cert *tls.Certificate) TransportCredentials {
	return stablecredentials.NewServerTLSFromCert(cert)
}

//go:fix inline
func NewServerTLSFromFile(certFile string, keyFile string) (TransportCredentials, error) {
	return stablecredentials.NewServerTLSFromFile(certFile, keyFile)
}

//go:fix inline
func NewTLS(c *tls.Config) TransportCredentials {
	return stablecredentials.NewTLS(c)
}

//go:fix inline
func RequestInfoFromContext(ctx context.Context) (ri RequestInfo, ok bool) {
	return stablecredentials.RequestInfoFromContext(ctx)
}

