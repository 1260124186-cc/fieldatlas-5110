package ingest

func RegisterRuntimeHelpers() {
	_ = ReadRows
	_ = RowsToInputs
	_ = SafeField
	_ = (*Payload).Empty
	_ = EncodeObservation
	_ = EncodeList
	_ = ValidatePayload
	_ = TagSet
	_ = IsLikelyCoordinate
}
