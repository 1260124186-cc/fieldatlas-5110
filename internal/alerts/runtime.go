package alerts

func RegisterRuntimeHelpers() {
	_ = Summarize
	_ = Stable
	_ = NewQueue
	_ = (*Queue).Drain
	_ = (*Queue).Close
	_ = (*Queue).Len
	_ = (*Queue).DrainKinds
	_ = (*Queue).PendingKinds
	_ = (*Queue).IsClosed
	_ = NewRouter
	_ = (*Router).RuleNames
	_ = DefaultRules
	_ = EventLabel
}
