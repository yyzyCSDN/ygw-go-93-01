package tank

import "waterbooster/internal/model"

func classify(level, target, lowMargin float64) model.TankPhase {
	if target <= 0 {
		return model.TankIdle
	}
	if level < target-lowMargin {
		return model.TankLow
	}
	if level >= target {
		return model.TankHigh
	}
	return model.TankIdle
}
