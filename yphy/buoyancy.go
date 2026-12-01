package yphy

import (
	"yam/y3d"
	"yam/ywd"
)

type BuoyancyForce struct {
	World            *ywd.World
	MaxDepth         float32
	Volume           float32
	WaterHeight      float32
	LiquidDensity    float32
	CenterOfBuoyancy y3d.Vec3
}

func NewBuoyancyForce(world *ywd.World, centerOfBuoyancy y3d.Vec3,
	maxDepth, volume, waterHeight, liquidDensity float32) *BuoyancyForce {
	return &BuoyancyForce{
		World:            world,
		MaxDepth:         maxDepth,
		Volume:           volume,
		WaterHeight:      waterHeight,
		LiquidDensity:    liquidDensity,
		CenterOfBuoyancy: centerOfBuoyancy,
	}
}

func (b *BuoyancyForce) Force(w *ywd.World, e ywd.EntityId, dt float32) {
	transform := w.GetComponent(e, ywd.TransformComponent).(y3d.Transform).World
	pointWorld := transform.MulVec3W(b.CenterOfBuoyancy)
	depth := pointWorld.Y
	if depth >= b.WaterHeight+b.MaxDepth {
		return
	}
	f := y3d.Vec3{}
	if depth <= b.WaterHeight-b.MaxDepth {
		f = y3d.Vec3{X: 0, Y: b.LiquidDensity * b.Volume, Z: 0}
	} else {
		fy := b.LiquidDensity * b.Volume * (depth - b.MaxDepth - b.WaterHeight) / (2 * b.MaxDepth)
		f = y3d.Vec3{X: 0, Y: fy, Z: 0}
	}
	AddForceAtPoint(w, e, f, pointWorld)
}
