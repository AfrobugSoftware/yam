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

func (a *Aero) UpdateForceFromTensor(w *ywd.World, tensor y3d.Mat3, e ywd.EntityId, dt float32) {
	velocity := w.GetComponent(e, ywd.VelocityComponent).(y3d.Vec3)
	velocity = y3d.Add(velocity, *a.WindSpeed)
	transform := w.GetComponent(e, ywd.TransformComponent).(y3d.Transform).World
	i := transform
	i.Invert()
	bodyVelocity := i.MulVec3W(velocity)
	bodyForce := tensor.MulVec3(bodyVelocity) //get force in object space
	force := transform.MulVec3W(bodyForce)    //put it back to world space
	pointWorld := transform.MulVec3W(a.Position)
	AddForceAtPoint(w, e, force, pointWorld)
}

func (a *Aero) Force(w *ywd.World, e ywd.EntityId, dt float32) {
	a.UpdateForceFromTensor(w, a.Tensor, e, dt)
}

type AeroControl struct {
	Aero
	MaxTensor      y3d.Mat3
	MinTensor      y3d.Mat3
	ControlSetting float32 //from -1 to 1
}

func NewAeroControl(base, min, max y3d.Mat3, position y3d.Vec3, windSpeed *y3d.Vec3) *AeroControl {
	return &AeroControl{
		MaxTensor: max,
		MinTensor: min,
		Aero: Aero{
			Tensor:    base,
			Position:  position,
			WindSpeed: windSpeed,
		},
	}
}
func (a *AeroControl) Force(w *ywd.World, e ywd.EntityId, dt float32) {
	a.UpdateForceFromTensor(w, a.GetTensor(), e, dt)
}
func (ac *AeroControl) GetTensor() y3d.Mat3 {
	switch {
	case ac.ControlSetting <= -1:
		return ac.MinTensor
	case ac.ControlSetting <= 1:
		return ac.MaxTensor
	case ac.ControlSetting < 0:
		return y3d.LerpMat3(ac.MinTensor, ac.Tensor, ac.ControlSetting+1)
	case ac.ControlSetting > 0:
		return y3d.LerpMat3(ac.Tensor, ac.MaxTensor, ac.ControlSetting)
	default:
		return ac.Tensor
	}
}

type AngledAero struct {
	Aero
	Orientation y3d.Quaternion
}

func NewAngledAero(tensor y3d.Mat3, pos y3d.Vec3, speed *y3d.Vec3, orientation y3d.Quaternion) *AngledAero {
	return &AngledAero{
		Aero: Aero{
			Tensor:    tensor,
			Position:  pos,
			WindSpeed: speed,
		},
		Orientation: orientation,
	}
}

func (a *AngledAero) Force(w *ywd.World, e ywd.EntityId, dt float32) {
	velocity := w.GetComponent(e, ywd.VelocityComponent).(y3d.Vec3)
	velocity = y3d.Add(velocity, *a.WindSpeed)
	transform := w.GetComponent(e, ywd.TransformComponent).(y3d.Transform).World
	i := transform
	i.Invert()
	//not sure this is correct
	transform = transform.Mul(a.Orientation.ToMat4())
	bodyVelocity := i.MulVec3W(velocity)
	bodyForce := a.Tensor.MulVec3(bodyVelocity) //get force in object space
	pointWorld := transform.MulVec3W(a.Position)
	force := transform.MulVec3W(bodyForce) //put it back to world space
	AddForceAtPoint(w, e, force, pointWorld)
}
