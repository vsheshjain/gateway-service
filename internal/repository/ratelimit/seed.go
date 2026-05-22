package ratelimit

func DefaultSeed() []Model {
	return []Model{
		{
			TierName:            "free",
			BucketCapacity:      20,
			RefillRatePerSecond: 0.33,
		},
		{
			TierName:            "pro",
			BucketCapacity:      200,
			RefillRatePerSecond: 3,
		},
		{
			TierName:            "enterprise",
			BucketCapacity:      2000,
			RefillRatePerSecond: 30,
		},
	}
}
