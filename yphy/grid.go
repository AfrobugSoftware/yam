package yphy

import (
	"slices"
	"yam/y3d"
	"yam/ywd"
)

type Grid struct {
	World           *ywd.World
	XExtent         int
	YExtent         int
	InverseCellSize float32
	Origin          y3d.Vec3
	Objects         []ywd.EntityId
	ActiveSet       []ywd.EntityId
}

func (g *Grid) GetLocationIndex(objCenter y3d.Vec3) int {
	square := y3d.Smul(objCenter, g.InverseCellSize)
	return int(square.X) + g.XExtent*int(int(square.Z))
}

func (g *Grid) Add(e ywd.EntityId) {
	position := g.World.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
	location := g.GetLocationIndex(position)
	g.Objects[location] = e
	g.ActiveSet = append(g.ActiveSet, e)
}

func (g *Grid) Remove(e ywd.EntityId) {
	position := g.World.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
	location := g.GetLocationIndex(position)
	g.Objects[location] = ywd.NullEntity
	g.ActiveSet = slices.DeleteFunc(g.ActiveSet, func(i ywd.EntityId) bool {
		return i == e
	})
}
