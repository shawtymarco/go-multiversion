package mapping

// Pre12670Biome maps Ice Caves (196), introduced with native 1.26.70, to
// Dripstone Caves (188), the closest underground overworld biome every
// pre-1.26.70 registry carries. IDs are locked to Dragonfly's 1.26.70 registry
// (df-mc/dragonfly#1497). All other IDs keep their established adapter policy.
func Pre12670Biome(id uint32) (uint32, bool) {
	if id == 196 {
		return 188, true
	}
	return id, true
}

// Pre12650Biome additionally maps the Dappled Forest (195) to Forest (4).
// IDs are locked to Dragonfly 4c7b5074 and its outgoing 26.45 registry. All other
// IDs retain the established adapter policy; this is a native-upgrade delta.
func Pre12650Biome(id uint32) (uint32, bool) {
	if id == 195 {
		return 4, true
	}
	return Pre12670Biome(id)
}
