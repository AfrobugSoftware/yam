package yphy

import (
	"yam/y3d"
	"yam/ywd"
)

const (
	SleepElipson float32 = 0.005
)

type SleepState struct {
	Motion   float32
	IsAwake  bool
	CanSleep bool
}

func NewSleepState() SleepState {
	return SleepState{
		CanSleep: true,
		IsAwake:  true,
	}
}

func SetEntityWake(w *ywd.World, e ywd.EntityId, wake bool) {
	sleep := w.GetComponent(e, ywd.SleepStateComponent).(SleepState)
	sleep.IsAwake = wake
	if wake {
		sleep.Motion = SleepElipson * 0.2
	} else {
		w.SetComponent(e, ywd.VelocityComponent, y3d.ZEROV3)
		w.SetComponent(e, ywd.AngularVelocityComponent, y3d.ZEROV3)
	}
	w.SetComponent(e, ywd.SleepStateComponent, sleep)
}
