package config

func defaults() Overrides {
	return merge(Overrides{
		Preset:             new(defaultPreset),
		Threads:            new(1),
		Symmetry:           new(1),
		Seed:               new(uint64(5)),
		BufferBudgetBytes:  new(uint64(1 << 30)),
		Gamma:              new(2.2),
		ViewportHalfExtent: new(1.25),
		Output:             new("result.png"),
	}, chillPreset())
}
