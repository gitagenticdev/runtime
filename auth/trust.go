package auth

import (
	"math"
	"time"
)

type TrustInput struct {
	FirstCommit   time.Time
	MergedPRs90d  int
	VoucherScores []float64
	RevokedUCANs  int
}

func ComputeTrustScore(input TrustInput) float64 {
	longevity := math.Log(float64(time.Since(input.FirstCommit).Hours()/24)+1) * 0.2 / math.Log(365)
	activity := math.Min(float64(input.MergedPRs90d)*0.03, 0.3)
	vouching := 0.0
	for _, v := range input.VoucherScores {
		vouching += v * 0.05
	}
	if vouching > 0.3 {
		vouching = 0.3
	}
	penalty := float64(input.RevokedUCANs) * 0.2
	score := longevity + activity + vouching - penalty
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return math.Round(score*100) / 100
}
