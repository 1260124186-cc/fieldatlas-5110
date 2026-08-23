package domain

func RegisterRuntimeHelpers() {
	_ = CloneObservations
	_ = HasTag
	_ = AddTag
	_ = RemoveTag
	_ = StatusName
	_ = IsTerminal
	_ = IsEditable
	_ = IsNotFound
	_ = IsInvalidState
	_ = IsInvalidInput
	_ = IsReviewError
	_ = NewMetadata
	_ = MergeMetadata
	_ = MetadataValue
	_ = MetadataKeys
	_ = FilterTrusted
	_ = CountMetadata
	_ = EmptyMetadata
	_ = DeduplicateMetadata
	_ = MetadataBySource
	_ = HighestConfidence
	_ = MetadataScore
	_ = WithMetadata
	_ = MetadataEqual
	_ = MetadataContains
	_ = Filter.Normalize
	_ = Filter.HasTextCriteria
	_ = Filter.IsPublicQuery
	_ = Filter.AllowsYear
	_ = Filter.HasStatusCriteria
	_ = Filter.HasYearCriteria
	_ = Filter.IsBounded
	_ = Filter.QueryKey
	_ = Filter.MatchesYear
	_ = Filter.WithYear

}
