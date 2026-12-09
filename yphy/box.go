package yphy

import (
	"bytes"
	"unsafe"
	"yam/y3d"
	"yam/ywd"
)

type Box struct {
	Local  y3d.AABB
	World  y3d.AABB
	Offset y3d.Mat4
	Body   ywd.EntityId
}

func NewBox() Box {
	return Box{
		Local:  y3d.UnitAABB,
		World:  y3d.UnitAABB,
		Offset: y3d.Identity4x4,
	}
}
func (b Box) Pick(ray y3d.Ray) (bool, y3d.Vec3) {
	return ray.IntersectsAABB(b.World)
}

func (b Box) Transform(m y3d.Mat4) Collider {
	translate := y3d.Vec3{
		X: m[12],
		Y: m[13],
		Z: m[14],
	}
	scale := m.GetMaxScale() // this is wrong, need to find a fix
	max := y3d.Smul(b.Local.Max, scale)
	min := y3d.Smul(b.Local.Min, scale)
	max = y3d.Add(b.Local.Max, translate)
	min = y3d.Add(b.Local.Min, translate)
	b.World = y3d.AABB{
		Min: min,
		Max: max,
	}
	return b
}

func (b Box) GetSize() float32 {
	hs := b.World.GetHalfSize()
	return hs.X * 2 * hs.Y * 2 * hs.Z * 2
}
func (bb Box) Grow(a, b Collider) Collider {
	ab := a.(Box)
	cb := b.(Box)
	bb.World.Max = y3d.Vec3{
		X: max(ab.World.Max.X, cb.World.Max.X),
		Y: max(ab.World.Max.Y, cb.World.Max.Y),
		Z: max(ab.World.Max.Z, cb.World.Max.Z),
	}
	bb.World.Min = y3d.Vec3{
		X: min(ab.World.Min.X, cb.World.Min.X),
		Y: min(ab.World.Min.Y, cb.World.Min.Y),
		Z: min(ab.World.Min.Z, cb.World.Min.Z),
	}
	return bb
}

func (b Box) TransformScale(p, s y3d.Vec3) Box {
	m := y3d.Mat4{
		s.X, 0, 0, 0,
		0, s.Y, 0, 0,
		0, 0, s.Z, 0,
		p.X, p.Y, p.Z, 1,
	}
	max := m.MulVec3W(b.Local.Max)
	min := m.MulVec3W(b.Local.Min)
	b.World = y3d.AABB{
		Min: min,
		Max: max,
	}
	return b
}

func (b Box) GetColliderType() ColliderType {
	return COLLIDER_AABB
}

func (b Box) Intersects(c Collider) bool {
	switch t := c.(type) {
	case Box:
		return b.World.Overlaps(t.World)
	case Plane:
		return t.World.IntersectsAABB(b.World)
	case Sphere:
		return b.World.IntersectsSphere(t.World)
	}
	return false
}

func (b Box) Growth(a Collider) float32 {
	ab := a.(Box)
	nb := y3d.AABB{
		Max: y3d.Max(ab.World.Max, b.World.Max),
		Min: y3d.Max(ab.World.Min, b.World.Min),
	}
	hs := nb.GetHalfSize()
	return hs.X * 2 * hs.Y * 2 * hs.Z * 2
}

func (b Box) ToOBB() Collider {
	return OrientedBox{
		Local:  b.Local.ToOBB(),
		World:  b.World.ToOBB(),
		Body:   b.Body,
		Offset: b.Offset,
	}
}

func (b Box) GenerateContact(c Collider, cq *ContactQueue) {
	switch t := c.(type) {
	case Box:
		ab := OrientedBox{World: b.World.ToOBB()}
		bb := OrientedBox{World: t.World.ToOBB()}
		GenerateContactOrientedBoxOrientedBox(cq, ab, bb)
	case OrientedBox:
		ab := OrientedBox{World: b.World.ToOBB()}
		GenerateContactOrientedBoxOrientedBox(cq, ab, t)
	case Plane:
		GenerateContactBoxPlane(cq, b, t)
	case Sphere:
		GenerateContactBoxSphere(cq, b, t)
	}

}

func BoundBox(stride, relativeOffset int, dataV, dataI *bytes.Buffer) Box {
	bd := dataV.Bytes()
	getPos := func(i int) y3d.Vec3 {
		off := (int(stride) * i) + relativeOffset
		end := off + 3*int(unsafe.Sizeof(float32(0)))
		v := bd[off:end]
		vp := unsafe.Slice((*float32)(unsafe.Pointer(unsafe.SliceData(v))), 3)
		return y3d.Vec3{
			X: vp[0],
			Y: vp[1],
			Z: vp[2],
		}
	}
	box := y3d.AABB{
		Min: y3d.Vec3{
			X: 999999.99,
			Y: 999999.99,
			Z: 999999.99,
		},
		Max: y3d.Vec3{
			X: -999999.99,
			Y: -999999.99,
			Z: -999999.99,
		},
	}
	count := dataI.Len() / 4
	i := dataI.Bytes()
	indices := unsafe.Slice((*uint32)(unsafe.Pointer(unsafe.SliceData(i))), count)
	for _, i := range indices {
		vertex := getPos(int(i))
		box.Max.X = max(vertex.X, box.Max.X)
		box.Max.Y = max(vertex.Y, box.Max.Y)
		box.Max.Z = max(vertex.Z, box.Max.Z)

		box.Min.X = min(vertex.X, box.Min.X)
		box.Min.Y = min(vertex.Y, box.Min.Y)
		box.Min.Z = min(vertex.Z, box.Min.Z)
	}
	return Box{
		Local:  box,
		Offset: y3d.Identity4x4,
	}
}

func (b Box) IsVisiable(planes []y3d.Vec4) bool {
	max := y3d.Vec4{
		X: b.World.Max.X,
		Y: b.World.Max.Y,
		Z: b.World.Max.Z,
		W: 1,
	}
	min := y3d.Vec4{
		X: b.World.Min.X,
		Y: b.World.Min.Y,
		Z: b.World.Min.Z,
		W: 1,
	}
	for _, f := range planes {
		if y3d.DotV4(f, min) < 0.0 &&
			y3d.DotV4(f, y3d.Vec4{X: max.X, Y: min.Y, Z: min.Z, W: 1.0}) < 0.0 &&
			y3d.DotV4(f, y3d.Vec4{X: min.X, Y: max.Y, Z: min.Z, W: 1.0}) < 0.0 &&
			y3d.DotV4(f, y3d.Vec4{X: max.X, Y: max.Y, Z: min.Z, W: 1.0}) < 0.0 &&
			y3d.DotV4(f, y3d.Vec4{X: min.X, Y: min.Y, Z: max.Z, W: 1.0}) < 0.0 &&
			y3d.DotV4(f, y3d.Vec4{X: max.X, Y: min.Y, Z: max.Z, W: 1.0}) < 0.0 &&
			y3d.DotV4(f, y3d.Vec4{X: min.X, Y: max.Y, Z: max.Z, W: 1.0}) < 0.0 &&
			y3d.DotV4(f, max) < 0.0 {
			return false
		}
	}
	return true
}

func (b Box) RenderBoxMatrix() y3d.Mat4 {
	c := b.World.GetCenter()
	s := b.World.GetHalfSize()
	return y3d.Mat4{
		s.X, 0, 0, 0,
		0, s.Y, 0, 0,
		0, 0, s.Z, 0,
		c.X, c.Y, c.Z, 1.0,
	}
}
