package app

import "poe2filter/internal/affinity"

// Affinities lists the Affinity modifiers of Pale Sovereign's Demand with
// their bonuses, for the windows to explain and search them. Nothing goes
// online: the table is the app's own.
func (s *AppService) Affinities() []affinity.Affinity { return affinity.Load().Affinities }
