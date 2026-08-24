package catalog

func RegisterRuntimeHelpers() {
	_ = (*Service).CreateBatch
	_ = (*Service).SubmitBatch
	_ = digestDate
	_ = (*Service).History
	_ = latestEvent
	_ = hasEvent
	_ = CountKinds
	_ = EventsForActor
	_ = EventsBetween
	_ = EventIDs
}
