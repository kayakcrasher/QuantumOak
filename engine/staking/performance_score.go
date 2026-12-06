package staking

import (
	"fmt"
	"math/bits"
)

const PerformanceScale uint64 = 10000

func (p ValidatorPerformance) ParticipationBPS() (uint64, error) {
	if p.Signed > p.Expected ||
		p.Missed != p.Expected-p.Signed {
		return 0, fmt.Errorf("invalid performance counters")
	}

	if p.Expected == 0 {
		return 0, nil
	}

	hi, lo := bits.Mul64(p.Signed, PerformanceScale)
	score, _ := bits.Div64(hi, lo, p.Expected)

	return score, nil
}

func (p ValidatorPerformance) MeetsParticipation(
	minimumBPS uint64,
) (bool, error) {
	if minimumBPS > PerformanceScale {
		return false, fmt.Errorf("invalid participation threshold")
	}

	score, err := p.ParticipationBPS()
	if err != nil {
		return false, err
	}

	return p.Expected > 0 && score >= minimumBPS, nil
}
