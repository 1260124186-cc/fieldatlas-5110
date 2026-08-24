package storage

func RegisterRuntimeHelpers() {
	_ = NewIndex
	_ = (*Index).Candidates
	_ = (*Index).RemoveMany
	_ = (*Index).SpeciesCount
	_ = (*Index).RegionCount
	_ = (*Index).HasSpecies
	_ = (*Index).HasRegion
	_ = (*Index).Rebuild
	_ = NewKeyedLocker
	_ = SortByNewest
	_ = FindByID
	_ = (*Memory).MarshalJSON
}
