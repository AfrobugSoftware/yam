package yphy

import (
	"bytes"
	"fmt"
	"yam/y3d"
	"yam/ywd"
)

type OrientedBox struct {
	Local  y3d.OBB
	World  y3d.OBB
	Offset y3d.Mat4
	Body   ywd.EntityId
}

func BoundOrientedBox(stride, relativeOffset int, dataV, dataI *bytes.Buffer) OrientedBox {
	return OrientedBox{}
}

func (b OrientedBox) Intersects(c Collider) bool {
	switch t := c.(type) {
	case Box:
		fmt.Println(t.World)
		return false
	case Plane:
		radius := b.World.Project(t.World.N)
		dist := y3d.Dot(t.World.N, b.World.Center) - radius
		return dist <= t.World.D
	}
	return false
}

func (b OrientedBox) Transform(m y3d.Mat4) Collider {
	b.World = b.Local.Transform(m)
	return b
}

func (b OrientedBox) SetBody(e ywd.EntityId) {
	b.Body = e
}

func (b OrientedBox) Growth(a Collider) float32 {
	return 0
}

func (b OrientedBox) GenerateContact(c Collider, cq *ContactQueue) {
	switch t := c.(type) {
	case Box:
		fmt.Println(t.World)
	case Plane:
		GenerateContactOrientedBoxPlane(cq, b, t)
	}

}

func (b OrientedBox) GetSize() float32 {
	return 0
}
func (bb OrientedBox) Grow(a, b Collider) Collider {
	return bb
}

func (b OrientedBox) Pick(ray y3d.Ray) (bool, y3d.Vec3) {
	bt, t := ray.IntersectsOBB(b.World, false)
	if !bt {
		return false, y3d.Vec3{}
	}
	point := ray.O.AddScale(ray.D, t)
	return bt, point
}

func (b OrientedBox) GetColliderType() ColliderType {
	return COLLIDER_OBB
}
