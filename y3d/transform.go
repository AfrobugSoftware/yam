package y3d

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
		Local: Identity4x4,
		World: Identity4x4,
	}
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

func (t *Transform) TransformPoint(p Vec3) Vec3 {
	return t.World.MulVec3W(p)
}
