package model

func SupplyCanPressurize(mode SupplyMode) bool {
	return mode == SupplyIdle
}

func SupplyCanStop(mode SupplyMode) bool {
	return mode == SupplyPressurizing || mode == SupplyConstant
}

func TankCanFill(phase TankPhase) bool {
	return phase == TankLow || phase == TankIdle
}

func RotateCanSwap(phase RotatePhase) bool {
	return phase == RotateIdle || phase == RotateSettled
}

func NextSupplyMode(mode SupplyMode) SupplyMode {
	switch mode {
	case SupplyIdle:
		return SupplyPressurizing
	case SupplyPressurizing:
		return SupplyConstant
	case SupplyConstant:
		return SupplyStopping
	case SupplyStopping:
		return SupplyIdle
	default:
		return SupplyIdle
	}
}

func NextTankPhase(phase TankPhase) TankPhase {
	switch phase {
	case TankIdle:
		return TankFilling
	case TankFilling:
		return TankHigh
	case TankHigh:
		return TankIdle
	case TankLow:
		return TankFilling
	default:
		return TankIdle
	}
}

func NextRotatePhase(phase RotatePhase) RotatePhase {
	switch phase {
	case RotateIdle:
		return RotateSwapping
	case RotateSwapping:
		return RotateSettled
	case RotateSettled:
		return RotateIdle
	default:
		return RotateIdle
	}
}
