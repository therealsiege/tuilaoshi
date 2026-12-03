package wiki

import "slices"

// NewlyEarned takes the achievements earned now, by name, and returns the
// ones not celebrated before, recording them as celebrated. The first call
// celebrates none: what was earned before it is taken as already known,
// so an update doesn't celebrate a year of achievements at once.
func (s *Store) NewlyEarned(earned []string) ([]string, error) {
	rec, err := s.readStudy()
	if err != nil {
		return nil, err
	}
	var fresh []string
	added := false
	for _, name := range earned {
		if !slices.Contains(rec.Celebrated, name) {
			rec.Celebrated = append(rec.Celebrated, name)
			added = true
			if rec.Celebrating {
				fresh = append(fresh, name)
			}
		}
	}
	if !added && rec.Celebrating {
		return nil, nil // nothing new, nothing to write
	}
	rec.Celebrating = true
	return fresh, s.writeStudy(rec)
}
