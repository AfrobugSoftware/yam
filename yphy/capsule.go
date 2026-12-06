package yphy

import (
	"bytes"
	"fmt"
	"yam/y3d"
	"yam/ywd"
)

type Capsule struct {
	Local  y3d.Capsule
	World  y3d.Capsule
	Offset y3d.Mat4
	Body   ywd.EntityId
}

func BoundCapsule(stride, relativeOffset int, dataV, dataI *bytes.Buffer) Capsule {
	return Capsule{}
}

func (c Capsule) Transform(m y3d.Mat4) Collider {
	c.World = c.Local.Transform(m)
	return c
}

func (b Capsule) SetBody(e ywd.EntityId) {
	b.Body = e
}

func (b Capsule) GetSize() float32 {
	return 0
}
func (bb Capsule) Grow(a, b Collider) Collider {
	return bb
}

func (cp Capsule) Intersects(c Collider) bool {
	return false
}

func (cp Capsule) Growth(a Collider) float32 {
	return 0
}
func (cp Capsule) GenerateContact(c Collider, cq *ContactQueue) {
	switch t := c.(type) {
	case Box:
		fmt.Println(t.World)
	}

}

func (cp Capsule) Pick(ray y3d.Ray) (bool, y3d.Vec3) {

	return false, y3d.Vec3{}
}

func (cp Capsule) GetColliderType() ColliderType {
	return COLLIDER_CAPSULE
}
