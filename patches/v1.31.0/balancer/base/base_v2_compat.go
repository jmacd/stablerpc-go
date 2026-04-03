package base

// NewBalancerBuilderV2 is retained for backward compatibility.
//
// Deprecated: use NewBalancerBuilder directly instead. Removed upstream at v1.31.0.
var NewBalancerBuilderV2 = NewBalancerBuilder

// V2PickerBuilder is retained for backward compatibility.
//
// Deprecated: use PickerBuilder directly instead. Removed upstream at v1.31.0.
//go:fix inline
type V2PickerBuilder = PickerBuilder
