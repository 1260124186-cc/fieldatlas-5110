package storage

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"strings"
)

type Index struct {
	species map[string]map[string]bool
	regions map[string]map[string]bool
}

func NewIndex() *Index {
	return &Index{species: map[string]map[string]bool{}, regions: map[string]map[string]bool{}}
}
func (i *Index) Add(o domain.Observation) {
	s := strings.ToLower(o.Species)
	r := strings.ToLower(o.Region)
	if i.species[s] == nil {
		i.species[s] = map[string]bool{}
	}
	if i.regions[r] == nil {
		i.regions[r] = map[string]bool{}
	}
	i.species[s][o.ID] = true
	i.regions[r][o.ID] = true
}
func (i *Index) Remove(o domain.Observation) {
	s := strings.ToLower(o.Species)
	r := strings.ToLower(o.Region)
	if ids := i.species[s]; ids != nil {
		delete(ids, o.ID)
	}
	if ids := i.regions[r]; ids != nil {
		delete(ids, o.ID)
	}
}
func (i *Index) Candidates(ctx context.Context, f domain.Filter) []string {
	select {
	case <-ctx.Done():
		return nil
	default:
	}
	out := map[string]bool{}
	if f.Species != "" {
		for id := range i.species[strings.ToLower(f.Species)] {
			out[id] = true
		}
	}
	if f.Region != "" {
		for id := range i.regions[strings.ToLower(f.Region)] {
			out[id] = true
		}
	}
	ids := make([]string, 0, len(out))
	for id := range out {
		ids = append(ids, id)
	}
	return ids
}

func (i *Index) AddMany(items []domain.Observation) {
	for _, item := range items {
		i.Add(item)
	}
}

func (i *Index) RemoveMany(items []domain.Observation) {
	for _, item := range items {
		i.Remove(item)
	}
}

func (i *Index) SpeciesCount() int {
	return len(i.species)
}

func (i *Index) RegionCount() int {
	return len(i.regions)
}

func (i *Index) HasSpecies(species string) bool {
	_, ok := i.species[strings.ToLower(species)]
	return ok
}

func (i *Index) HasRegion(region string) bool {
	_, ok := i.regions[strings.ToLower(region)]
	return ok
}

func (i *Index) Clear() {
	i.species = map[string]map[string]bool{}
	i.regions = map[string]map[string]bool{}
}

func (i *Index) Rebuild(items []domain.Observation) {
	i.Clear()
	i.AddMany(items)
}

func (i *Index) Snapshot() (map[string][]string, map[string][]string) {
	species := map[string][]string{}
	regions := map[string][]string{}
	for name, ids := range i.species {
		for id := range ids {
			species[name] = append(species[name], id)
		}
	}
	for name, ids := range i.regions {
		for id := range ids {
			regions[name] = append(regions[name], id)
		}
	}
	return species, regions
}
