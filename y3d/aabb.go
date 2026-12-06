package y3d

import (
	"math"
)

var (
	UnitAABB = AABB{
		Min: Vec3{
			X: -1,
			Y: -1,
			Z: -1,
		},
		Max: Vec3{
			X: 1,
			Y: 1,
			Z: 1,
		},
	}
)

type AABB struct {
	Min Vec3
	Max Vec3
}

func AABBFromPoints(verts []Vec3) AABB {
	if len(verts) == 0 {
		return UnitAABB
	}
	box := AABB{
		Min: Vec3{
			X: 999999.99,
			Y: 999999.99,
			Z: 999999.99,
		},
		Max: Vec3{
			X: -999999.99,
			Y: -999999.99,
			Z: -999999.99,
		},
	}
	for _, v := range verts {
		box.Max = Max(box.Max, v)
		box.Min = Min(box.Min, v)
	}
	return box
}

func AABBFromOBB(obb OBB) AABB {
	var a [3]Vec3
	ex := obb.Extents
	a[0] = Smul(obb.Axes[0], ex.X)
	a[1] = Smul(obb.Axes[1], ex.Y)
	a[2] = Smul(obb.Axes[2], ex.Z)

	xMax := max(a[0].X, a[1].X, a[2].X)
	yMax := max(a[0].Y, a[1].Y, a[2].Y)
	zMax := max(a[0].Z, a[1].Z, a[2].Z)

	xMin := -xMax
	yMin := -yMax
	zMin := -zMax

	return AABB{
		Max: Add(Vec3{
			X: xMax,
			Y: yMax,
			Z: zMax,
		}, obb.Center),
		Min: Add(Vec3{
			X: xMin,
			Y: yMin,
			Z: zMin,
		}, obb.Center),
	}
}

func (a AABB) Overlaps(b AABB) bool {
	no := (a.Max.X < b.Min.X ||
		a.Max.Y < b.Min.Y ||
		a.Max.Z < b.Min.Z ||
		b.Max.X < a.Min.X ||
		b.Max.Y < a.Min.Y ||
		b.Max.Z < a.Min.Z)
	return !no
}

func (box AABB) GetCenter() Vec3 {
	return Vec3{
		X: (box.Min.X + box.Max.X) * 0.5,
		Y: (box.Min.Y + box.Max.Y) * 0.5,
		Z: (box.Min.Z + box.Max.Z) * 0.5,
	}
}

func (box AABB) GetHalfSize() Vec3 {
	return Vec3{
		X: (box.Max.X - box.Min.X) * 0.5,
		Y: (box.Max.Y - box.Min.Y) * 0.5,
		Z: (box.Max.Z - box.Min.Z) * 0.5,
	}
}

func (aabb AABB) GetPlanes() []Plane {
	planes := make([]Plane, 0)
	//right
	planes = append(planes, Plane{
		N: UNIT_X,
		D: -Dot(UNIT_X, aabb.Max),
	})
	//left
	planes = append(planes, Plane{
		N: NegateVec3(UNIT_X),
		D: -Dot(NegateVec3(UNIT_X), aabb.Min),
	})
	//top
	planes = append(planes, Plane{
		N: UNIT_Y,
		D: -Dot(UNIT_Y, aabb.Max),
	})
	//bottom
	planes = append(planes, Plane{
		N: NegateVec3(UNIT_Y),
		D: -Dot(NegateVec3(UNIT_Y), aabb.Min),
	})
	//front
	planes = append(planes, Plane{
		N: UNIT_Z,
		D: -Dot(UNIT_Z, aabb.Min),
	})
	//back
	planes = append(planes, Plane{
		N: NegateVec3(UNIT_Z),
		D: -Dot(NegateVec3(UNIT_Z), aabb.Max),
	})
	return planes
}

func (a AABB) ContainRay(r Ray, len float32) bool {
	end := Add(r.O, Smul(r.D, len))
	return (a.Contains(end) && a.Contains(r.O))
}

func (b AABB) WhichSide(p Plane) Side {
	c := b.GetCenter()
	e := b.GetHalfSize()

	r := math.Abs(float64(e.X*p.N.X)) +
		math.Abs(float64(e.Y*p.N.Y)) +
		math.Abs(float64(e.Z*p.N.Z))
	projc := Dot(p.N, c)

	if projc-float32(r) > p.D {
		return FRONT
	} else if projc+float32(r) < p.D {
		return BACK
	}
	return PLANER
}

func (b AABB) Contains(point Vec3) bool {
	outside := (point.X < b.Min.X ||
		point.Y < b.Min.Y ||
		point.Z < b.Min.Z ||
		point.X > b.Max.X ||
		point.Y > b.Max.Y ||
		point.Z > b.Max.Z)
	return !outside
}

func (b *AABB) Translate(pos Vec3) {
	b.Max = Add(b.Max, pos)
	b.Min = Add(b.Min, pos)
}

func (b *AABB) Scale(scale Vec3) {
	b.Max = Mul(b.Max, scale)
	b.Min = Mul(b.Min, scale)
}

func (b AABB) MinDistSq(point Vec3) float32 {
	dx := max((b.Min.X - point.X), 0.0)
	dx = max(dx, (point.X - b.Max.X))

	dy := max((b.Min.Y - point.Y), 0.0)
	dy = max(dy, (point.Y - b.Max.Y))

	dz := max((b.Min.Z - point.Z), 0.0)
	dz = max(dz, (point.Z - b.Max.Z))

	return (dx * dx) + (dy * dy) + (dz * dz)
}

func (b AABB) IntersectsSphere(sphere Sphere) bool {
	distSq := b.MinDistSq(sphere.C)
	return distSq <= (sphere.R * sphere.R)
}

func (b AABB) GetVertices() [8]Vec3 {
	min := b.Min
	max := b.Max
	return [8]Vec3{
		b.Min,
		{X: max.X, Y: min.Y, Z: min.Z},
		{X: min.X, Y: max.Y, Z: min.Z},
		{X: max.X, Y: max.Y, Z: min.Z},
		{X: min.X, Y: min.Y, Z: max.Z},
		{X: max.X, Y: min.Y, Z: max.Z},
		{X: min.X, Y: max.Y, Z: max.Z},
		b.Max,
	}
}

func (b AABB) ClosestPoint(point Vec3) Vec3 {
	return Vec3{
		X: Clamp(point.X, b.Min.X, b.Max.X),
		Y: Clamp(point.Y, b.Min.Y, b.Max.Y),
		Z: Clamp(point.Z, b.Min.Z, b.Max.Z),
	}
}

func (b AABB) ToOBB() OBB {
	center := b.GetCenter()
	halfSize := b.GetHalfSize()
	return OBB{
		Center:  center,
		Extents: halfSize,
		Axes: [3]Vec3{
			UNIT_X,
			UNIT_Y,
			UNIT_Z,
		},
	}
}
