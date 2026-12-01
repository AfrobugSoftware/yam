package y3d

import (
	"math"
)

var (
	FORWARD = UNIT_Z
	UP      = UNIT_Y
	RIGHT   = UNIT_X
)

type Transform struct {
	Local Mat4
	World Mat4
}

func NewTransform() Transform {
	return Transform{
		Local: Identity,
		World: Identity,
	}
}

func (trans *Transform) UpdateWorld(parent *Transform) {
	trans.World = parent.World.Mul(trans.Local)
}

func (t *Transform) TransformAABB(b AABB) AABB {
	translate := Vec3{
		X: t.World[12],
		Y: t.World[13],
		Z: t.World[14],
	}
	max := Add(b.Max, translate)
	min := Add(b.Min, translate)
	return AABB{
		Min: min,
		Max: max,
	}
}

func (t *Transform) TransformOBB(b OBB) OBB {
	return b.Transform(t.World)
}

func RotateToFoward(forward Vec3) Quaternion {
	dot := Dot(FORWARD, forward)
	angle := math.Acos(float64(dot))
	var rot Quaternion
	if dot > 0.9999 {
		rot = IdenQuat()
	} else if dot < -0.9999 {
		rot = FromAngleAxis(UP, math.Pi)
	} else {
		axis := Cross(FORWARD, forward)
		axis = Normalize(axis)
		rot = FromAngleAxis(axis, float32(angle))
	}
	return rot
}
