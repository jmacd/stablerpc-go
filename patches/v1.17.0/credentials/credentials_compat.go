package credentials

// GetChannelzSecurityValue returns security info requested by channelz.
//
// Deprecated: use GetSecurityValue instead. Renamed upstream at v1.17.0.
func (t TLSInfo) GetChannelzSecurityValue() ChannelzSecurityValue {
	return t.GetSecurityValue()
}
