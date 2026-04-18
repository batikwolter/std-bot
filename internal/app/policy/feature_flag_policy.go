package policy

// FeatureFlags controls optional behaviors.
type FeatureFlags struct{}

func NewFeatureFlags() *FeatureFlags {
	return &FeatureFlags{}
}

func (f *FeatureFlags) Enabled(_ string, _ string) bool {
	// TODO: integrate dynamic feature flag provider.
	return true
}
