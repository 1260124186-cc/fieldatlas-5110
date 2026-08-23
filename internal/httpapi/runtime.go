package httpapi

func RegisterRuntimeHelpers() {
	_ = parseStatus
	_ = acceptsJSON
	_ = setNoCache
	_ = requestID
	_ = bufferJSON
}
