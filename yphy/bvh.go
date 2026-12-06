package yphy

import (
	"yam/y3d"
	"yam/ywd"
)

type PotentialContact [2]ywd.EntityId

const (
	CONTACT_A = iota
	CONTACT_B
)

type BVHNode struct {
	Children       [2]int
	Parent         int
	BoundingVolume Collider
	Body           ywd.EntityId
	World          *ywd.World
}
type BVHTreee []BVHNode

const (
	BVH_ROOT = 0
	BVH_NIL  = -1
)

var (
	bvhQ = make([]int, 0)
)

func (bt BVHTreee) Traverse(m *[]y3d.Mat4) {
	bvhQ = append(bvhQ[:0], BVH_ROOT)
	for len(bvhQ) > 0 {
		nl := len(bvhQ)
		n := bvhQ[nl-1]
		bvhQ = bvhQ[:nl-1]
		if n == BVH_NIL {
			continue
		}
		bvhQ = append(bvhQ, bt[n].Children[:]...)
		box := bt[n].BoundingVolume.(Box)
		*m = append(*m, box.RenderBoxMatrix())
	}
}

func (bt BVHTreee) GetPotentialContacts(pc *[]PotentialContact) {
	if len(bt) == 0 || bt[BVH_ROOT].IsLeaf() {
		return
	}
	bvhQ = append(bvhQ[:0], BVH_ROOT, BVH_ROOT)
	for len(bvhQ) > 0 {
		n := len(bvhQ)
		a, b := bvhQ[n-2], bvhQ[n-1]
		bvhQ = bvhQ[:n-2]
		na, nb := &bt[a], &bt[b]
		if a == b {
			if na.IsLeaf() {
				continue
			}
			c0, c1 := na.Children[0], na.Children[1]
			bvhQ = append(bvhQ, c0, c0, c1, c1, c0, c1)
			continue
		}
		if !na.BoundingVolume.Intersects(nb.BoundingVolume) {
			continue
		}
		aLeaf, bLeaf := na.IsLeaf(), nb.IsLeaf()
		if aLeaf && bLeaf {
			*pc = append(*pc, PotentialContact{na.Body, nb.Body})
			continue
		}
		if bLeaf || (!aLeaf && na.BoundingVolume.GetSize() >= nb.BoundingVolume.GetSize()) {
			bvhQ = append(bvhQ, na.Children[0], b, na.Children[1], b)
		} else {
			bvhQ = append(bvhQ, a, nb.Children[0], a, nb.Children[1])
		}
	}
}

func (bt *BVHTreee) Insert(w *ywd.World, e ywd.EntityId) {
	bv := w.GetComponent(e, ywd.BoundingVolumeComponent).(Collider)
	if len(*bt) == 0 {
		//no nodes, add entity as the only node
		*bt = append(*bt, BVHNode{
			World:          w,
			BoundingVolume: bv,
			Parent:         BVH_NIL,
			Children:       [2]int{BVH_NIL, BVH_NIL},
			Body:           e,
		})
	} else {
		bvhQ = append(bvhQ[:0], BVH_ROOT)
		for len(bvhQ) > 0 {
			nl := len(bvhQ)
			n := bvhQ[nl-1]
			bvhQ = bvhQ[:nl-1]

			if (*bt)[n].IsLeaf() {
				newNode := BVHNode{
					World:          w,
					Parent:         n,
					BoundingVolume: bv,
					Children:       [2]int{BVH_NIL, BVH_NIL},
					Body:           e,
				}
				bv2 := w.GetComponent((*bt)[n].Body, ywd.BoundingVolumeComponent).(Collider)
				oldNode := BVHNode{
					World:          w,
					Parent:         n,
					BoundingVolume: bv2,
					Children:       [2]int{BVH_NIL, BVH_NIL},
					Body:           (*bt)[n].Body,
				}
				i := len(*bt)
				*bt = append(*bt, newNode, oldNode)
				(*bt)[n].Body = ywd.NullEntity
				(*bt)[n].Children = [2]int{i, i + 1}
				(*bt)[n].BoundingVolume = (*bt)[n].BoundingVolume.Grow(bv, bv2)
			} else {
				a := (*bt)[n].Children[0]
				b := (*bt)[n].Children[1]
				if (*bt)[a].BoundingVolume.Growth(bv) <= (*bt)[b].BoundingVolume.Growth(bv) {
					bvhQ = append(bvhQ, a)
				} else {
					bvhQ = append(bvhQ, b)
				}
			}
		}
	}
}
func (s *BVHNode) IsLeaf() bool {
	return s.Body != ywd.NullEntity
}
