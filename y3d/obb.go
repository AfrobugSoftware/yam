package y3d

import (
	"math"
)

var (
	UnitOBB = OBB{
		Center: Vec3{},
		Axes: [3]Vec3{
			UNIT_X,
			UNIT_Y,
			UNIT_Z,
		},
		Extents: Vec3{
			X: 1,
			Y: 1,
			Z: 1,
		},
	}
)

type OBB struct {
	Center  Vec3
	Extents Vec3 //half extents
	Axes    [3]Vec3
}

func (o OBB) Project(axis Vec3) float32 {
	return float32(math.Abs(float64(Dot(o.Axes[0], axis))))*o.Extents.X +
		float32(math.Abs(float64(Dot(o.Axes[1], axis))))*o.Extents.Y +
		float32(math.Abs(float64(Dot(o.Axes[2], axis))))*o.Extents.Z
}

func (o OBB) ObbProj(axis Vec3) (max float32, min float32) {
	radius := float32(math.Abs(float64(Dot(o.Axes[0], axis))))*o.Extents.X +
		float32(math.Abs(float64(Dot(o.Axes[1], axis))))*o.Extents.Y +
		float32(math.Abs(float64(Dot(o.Axes[2], axis))))*o.Extents.Z
	d := Dot(axis, o.Center)
	return d + radius, d - radius
}

func TriProj(axis, a, b, c Vec3) (max float32, min float32) {
	min = Dot(axis, a)
	max = min
	dp := Dot(axis, b)
	if dp < min {
		min = dp
	} else if dp > max {
		max = dp
	}
	dp = Dot(axis, c)
	if dp < min {
		min = dp
	} else if dp > max {
		max = dp
	}
	return
}

func (o OBB) IntersectsTriangle(a, b, c Vec3) bool {
	edge := make([]Vec3, 3)
	edge[0] = Sub(b, a)
	edge[1] = Sub(c, a)

	v := Cross(edge[0], edge[1])
	min0 := Dot(v, a)
	max0 := min0
	max1, min1 := o.ObbProj(v)
	if max1 < min0 || max0 < min1 {
		return false
	}
	//axis 1
	v = o.Axes[0]
	max0, min0 = TriProj(v, a, b, c)
	dc := Dot(v, o.Center)
	min1 = dc - o.Extents.X
	max1 = dc + o.Extents.X
	if max1 < min0 || max0 < min1 {
		return false
	}

	//axis 2
	v = o.Axes[1]
	max0, min0 = TriProj(v, a, b, c)
	dc = Dot(v, o.Center)
	min1 = dc - o.Extents.Y
	max1 = dc + o.Extents.Y
	if max1 < min0 || max0 < min1 {
		return false
	}

	//axis 3
	v = o.Axes[2]
	max0, min0 = TriProj(v, a, b, c)
	dc = Dot(v, o.Center)
	min1 = dc - o.Extents.Z
	max1 = dc + o.Extents.Z
	if max1 < min0 || max0 < min1 {
		return false
	}

	edge[2] = Sub(edge[0], edge[1])
	for i := range 3 {
		for j := range 3 {
			v = Cross(edge[i], o.Axes[j])
			max0, min0 = TriProj(v, a, b, c)
			max1, min1 = o.ObbProj(v)
			if max1 < min0 || max0 < min1 {
				return false
			}
		}
	}
	return true
}

func OBBIntersects(a, b OBB) bool {
	t := Vec3{
		X: b.Center.X - a.Center.X,
		Y: b.Center.Y - a.Center.Y,
		Z: b.Center.Z - a.Center.Z,
	}
	axes := [15]Vec3{
		a.Axes[0],
		a.Axes[1],
		a.Axes[2],
		b.Axes[0],
		b.Axes[1],
		b.Axes[2],
		Normalize(Cross(a.Axes[0], b.Axes[0])),
		Normalize(Cross(a.Axes[0], b.Axes[1])),
		Normalize(Cross(a.Axes[0], b.Axes[2])),
		Normalize(Cross(a.Axes[1], b.Axes[0])),
		Normalize(Cross(a.Axes[1], b.Axes[1])),
		Normalize(Cross(a.Axes[1], b.Axes[2])),
		Normalize(Cross(a.Axes[2], b.Axes[0])),
		Normalize(Cross(a.Axes[2], b.Axes[1])),
		Normalize(Cross(a.Axes[2], b.Axes[2])),
	}

	for _, axis := range axes {
		//can we use the sq len here instead
		if axis.Length() < NearZero {
			continue
		}
		projA := a.Project(axis)
		projB := b.Project(axis)
		projT := Abs(Dot(t, axis))
		if projT > projA+projB {
			return false
		}
	}
	return true
}

func (obb OBB) Transform(m Mat4) OBB {
	vct := Vec3{
		X: m[12],
		Y: m[13],
		Z: m[14],
	}
	obb.Center = m.MulVec3(obb.Center)
	obb.Axes[0] = m.MulVec3(obb.Axes[0])
	obb.Axes[1] = m.MulVec3(obb.Axes[1])
	obb.Axes[2] = m.MulVec3(obb.Axes[2])

	obb.Center = Add(obb.Center, vct)
	return obb
}

func (obb OBB) Cull(planes []Plane) int {
	for _, p := range planes {
		vN := Smul(p.N, 1.0)
		radius := obb.Project(vN)
		test := Dot(vN, obb.Center) - p.D
		if test < -radius {
			return CULLED
		} else if !(test > radius) {
			return CLIPPED
		}
	}
	return VISIBLE
}

func (obb OBB) GetVertices() [8]Vec3 {
	max := Add(obb.Center, Smul(obb.Axes[0], obb.Extents.X), Smul(obb.Axes[1], obb.Extents.Y), Smul(obb.Axes[2], -obb.Extents.Z))
	min := Add(obb.Center, Smul(obb.Axes[0], -obb.Extents.X), Smul(obb.Axes[1], -obb.Extents.Y), Smul(obb.Axes[2], obb.Extents.Z))
	return [8]Vec3{
		min,
		{X: max.X, Y: min.Y, Z: min.Z},
		{X: min.X, Y: max.Y, Z: min.Z},
		{X: max.X, Y: max.Y, Z: min.Z},
		{X: min.X, Y: min.Y, Z: max.Z},
		{X: max.X, Y: min.Y, Z: max.Z},
		{X: min.X, Y: max.Y, Z: max.Z},
		max,
	}
}

func (obb OBB) GetTransform() Mat4 {
	return Mat4{
		obb.Axes[0].X, obb.Axes[1].X, obb.Axes[2].X, 0,
		obb.Axes[0].Y, obb.Axes[1].Y, obb.Axes[2].Y, 0,
		obb.Axes[0].Z, obb.Axes[1].Z, obb.Axes[2].Z, 0,
		obb.Center.X, obb.Center.Y, obb.Center.Z, 1,
	}
}

func (obb OBB) GetInverseTransform() Mat4 {
	return Mat4{
		obb.Axes[0].X, obb.Axes[0].Y, obb.Axes[0].Z, 0,
		obb.Axes[1].X, obb.Axes[1].Y, obb.Axes[1].Z, 0,
		obb.Axes[2].X, obb.Axes[2].Y, obb.Axes[2].Z, 0,
		-obb.Center.X, -obb.Center.Y, -obb.Center.Z, 1,
	}
}

func (obb OBB) ClosestPoint(point Vec3) Vec3 {
	d := Sub(point, obb.Center)
	result := obb.Center
	t1 := Clamp(Dot(d, obb.Axes[0]), -obb.Extents.X, obb.Extents.X)
	t2 := Clamp(Dot(d, obb.Axes[1]), -obb.Extents.Y, obb.Extents.Y)
	t3 := Clamp(Dot(d, obb.Axes[2]), -obb.Extents.Z, obb.Extents.Z)
	result = Add(result,
		Smul(obb.Axes[0], t1),
		Smul(obb.Axes[1], t2),
		Smul(obb.Axes[2], t3))
	return result
}
