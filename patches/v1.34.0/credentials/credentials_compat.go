package credentials

// Invalid is the old name for InvalidSecurityLevel.
//
// Deprecated: use InvalidSecurityLevel instead.
const Invalid = InvalidSecurityLevel

// GetChannelzSecurityValue returns security info requested by channelz.
//
// Deprecated: use GetSecurityValue instead. Renamed upstream at v1.17.0.
func (t TLSInfo) GetChannelzSecurityValue() ChannelzSecurityValue {
	return t.GetSecurityValue()
}
