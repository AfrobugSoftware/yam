package yphy

import (
	"yam/y3d"
	"yam/ywd"
)

type Aero struct {
	Tensor    y3d.Mat3
	Position  y3d.Vec3
	WindSpeed *y3d.Vec3
}

func NewAero(tensor y3d.Mat3, pos y3d.Vec3, speed *y3d.Vec3) *Aero {
	return &Aero{
		Tensor:    tensor,
		WindSpeed: speed,
		Position:  pos,
	}
}

func (a *Aero) Force(w *ywd.World, e ywd.EntityId, dt float32) {
	velocity := w.GetComponent(e, ywd.VelocityComponent).(y3d.Vec3)
	velocity = y3d.Add(velocity, *a.WindSpeed)
	velocity = TransformPointToWorldSpace(w, e, velocity)

}
