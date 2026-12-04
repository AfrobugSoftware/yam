package yphy

import (
	"yam/ywd"
)

type PotentialContact [2]ywd.EntityId

const (
	CONTACT_A = iota
	CONTACT_B
)

type BVHNode struct {
	Children       [2]*BVHNode
	Parent         *BVHNode
	BoundingVolume Collider
	Body           ywd.EntityId
	World          *ywd.World
}

func NewSphereBVHNode(w *ywd.World, p, r, l *BVHNode, volume Collider, body ywd.EntityId) *BVHNode {
	return &BVHNode{
		World:          w,
		Children:       [2]*BVHNode{r, l},
		BoundingVolume: volume,
		Body:           body,
		Parent:         p,
	}
}

func (s *BVHNode) IsLeaf() bool {
	return s.Body != ywd.NullEntity
}

func (s *BVHNode) GetPotentialContacts(pc []PotentialContact) {
	if s.IsLeaf() {
		return
	}
	s.Children[0].GetPotentialContactWith(s.Children[1], pc)
}

func (s *BVHNode) GetPotentialContactWith(other *BVHNode, pc []PotentialContact) {
	if !s.BoundingVolume.Intersects(
		other.BoundingVolume) {
		return
	}
	if s.IsLeaf() && other.IsLeaf() {
		pc = append(pc, PotentialContact{s.Body, other.Body})
		return
	}
	if other.IsLeaf() || (!s.IsLeaf() && s.BoundingVolume.GetSize() >= other.BoundingVolume.GetSize()) {
		s.Children[0].GetPotentialContactWith(other, pc)
		s.Children[1].GetPotentialContactWith(other, pc)
	} else {
		s.GetPotentialContactWith(other.Children[0], pc)
		s.GetPotentialContactWith(other.Children[1], pc)
	}
}

func (s *BVHNode) Insert(e ywd.EntityId) {
	if s.IsLeaf() {
		newNode := NewSphereBVHNode(s.World, s.Parent, nil, nil, s.BoundingVolume, s.Body)
		s.Children[0] = newNode
		s.Children[1] = NewSphereBVHNode(s.World, s, nil, nil,
			s.World.GetComponent(e, ywd.ColliderComponent).(Collider), e)
		s.Body = ywd.NullEntity
		s.BoundingVolume.Grow(newNode.BoundingVolume, s.Children[1].BoundingVolume)
	} else {
		if s.Children[0].BoundingVolume.Growth(s.World.GetComponent(e, ywd.ColliderComponent).(Collider)) <=
			s.Children[1].BoundingVolume.Growth(s.World.GetComponent(e, ywd.ColliderComponent).(Collider)) {
			s.Children[0].Insert(e)
		} else {
			s.Children[1].Insert(e)
		}
	}
}
