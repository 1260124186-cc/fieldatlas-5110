package config

func RegisterRuntimeHelpers() {
	_ = IsLoopback
	_ = NormalizeAddr
	_ = Validate
	_ = WithDefault
	_ = AddressParts
	_ = IsValidPort
	_ = DefaultConfig
}
