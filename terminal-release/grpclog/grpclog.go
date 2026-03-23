// Terminal release of google.golang.org/grpc/grpclog.
// All symbols forward to go.stablerpc.io/grpc/grpclog with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package grpclog

import (
	stablegrpclog "go.stablerpc.io/grpc/grpclog"
	"io"
)

// Types

//go:fix inline
type DepthLoggerV2 = stablegrpclog.DepthLoggerV2

//go:fix inline
type Logger = stablegrpclog.Logger

//go:fix inline
type LoggerV2 = stablegrpclog.LoggerV2

// Functions

//go:fix inline
func Component(componentName string) DepthLoggerV2 {
	return stablegrpclog.Component(componentName)
}

//go:fix inline
func Error(args ...any) {
	stablegrpclog.Error(args...)
}

//go:fix inline
func ErrorDepth(depth int, args ...any) {
	stablegrpclog.ErrorDepth(depth, args...)
}

//go:fix inline
func Errorf(format string, args ...any) {
	stablegrpclog.Errorf(format, args...)
}

//go:fix inline
func Errorln(args ...any) {
	stablegrpclog.Errorln(args...)
}

//go:fix inline
func Fatal(args ...any) {
	stablegrpclog.Fatal(args...)
}

//go:fix inline
func FatalDepth(depth int, args ...any) {
	stablegrpclog.FatalDepth(depth, args...)
}

//go:fix inline
func Fatalf(format string, args ...any) {
	stablegrpclog.Fatalf(format, args...)
}

//go:fix inline
func Fatalln(args ...any) {
	stablegrpclog.Fatalln(args...)
}

//go:fix inline
func Info(args ...any) {
	stablegrpclog.Info(args...)
}

//go:fix inline
func InfoDepth(depth int, args ...any) {
	stablegrpclog.InfoDepth(depth, args...)
}

//go:fix inline
func Infof(format string, args ...any) {
	stablegrpclog.Infof(format, args...)
}

//go:fix inline
func Infoln(args ...any) {
	stablegrpclog.Infoln(args...)
}

//go:fix inline
func NewLoggerV2(infoW io.Writer, warningW io.Writer, errorW io.Writer) LoggerV2 {
	return stablegrpclog.NewLoggerV2(infoW, warningW, errorW)
}

//go:fix inline
func NewLoggerV2WithVerbosity(infoW io.Writer, warningW io.Writer, errorW io.Writer, v int) LoggerV2 {
	return stablegrpclog.NewLoggerV2WithVerbosity(infoW, warningW, errorW, v)
}

//go:fix inline
func Print(args ...any) {
	stablegrpclog.Print(args...)
}

//go:fix inline
func Printf(format string, args ...any) {
	stablegrpclog.Printf(format, args...)
}

//go:fix inline
func Println(args ...any) {
	stablegrpclog.Println(args...)
}

//go:fix inline
func SetLogger(l Logger) {
	stablegrpclog.SetLogger(l)
}

//go:fix inline
func SetLoggerV2(l LoggerV2) {
	stablegrpclog.SetLoggerV2(l)
}

//go:fix inline
func V(l int) bool {
	return stablegrpclog.V(l)
}

//go:fix inline
func Warning(args ...any) {
	stablegrpclog.Warning(args...)
}

//go:fix inline
func WarningDepth(depth int, args ...any) {
	stablegrpclog.WarningDepth(depth, args...)
}

//go:fix inline
func Warningf(format string, args ...any) {
	stablegrpclog.Warningf(format, args...)
}

//go:fix inline
func Warningln(args ...any) {
	stablegrpclog.Warningln(args...)
}

