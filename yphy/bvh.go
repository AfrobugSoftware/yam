package yphy

import (
	"yam/y3d"
	"yam/ywd"
)

type PotentialContact [2]ywd.EntityId
type ContactT int

const (
	CONTACT_A ContactT = iota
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

func (bt *BVHTreee) GetVisableSet(planes []y3d.Vec4) []ywd.EntityId {
	bvhQ = append(bvhQ[:0], BVH_ROOT)
	entites := make([]ywd.EntityId, 0, len(*bt))
	t := *bt
	for len(bvhQ) > 0 {
		nl := len(bvhQ)
		n := bvhQ[nl-1]
		bvhQ = bvhQ[:nl-1]
		if t[n].IsLeaf() {
			entites = append(entites, t[n].Body)
			continue
		}
		box := t[n].BoundingVolume.(Box)
		if box.IsVisiable(planes) {
			bvhQ = append(bvhQ, t[n].Children[:]...)
		}
	}
	return entites
}

func (bt *BVHTreee) GetPotentialContacts() (pc []PotentialContact) {
	t := *bt
	if len(t) == 0 || t[BVH_ROOT].IsLeaf() {
		return
	}
	pc = make([]PotentialContact, 0, len(*bt)*2)
	bvhQ = append(bvhQ[:0], BVH_ROOT, BVH_ROOT)
	for len(bvhQ) > 0 {
		n := len(bvhQ)
		a, b := bvhQ[n-2], bvhQ[n-1]
		bvhQ = bvhQ[:n-2]
		na, nb := &t[a], &t[b]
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
			pc = append(pc, PotentialContact{na.Body, nb.Body})
			continue
		}
		if bLeaf || (!aLeaf && na.BoundingVolume.GetSize() >=
			nb.BoundingVolume.GetSize()) {
			bvhQ = append(bvhQ, na.Children[0], b, na.Children[1], b)
		} else {
			bvhQ = append(bvhQ, a, nb.Children[0], a, nb.Children[1])
		}
	}
	return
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
		n := BVH_ROOT
		for !(*bt)[n].IsLeaf() {
			(*bt)[n].BoundingVolume = (*bt)[n].BoundingVolume.Grow((*bt)[n].BoundingVolume, bv)
			a := (*bt)[n].Children[0]
			b := (*bt)[n].Children[1]
			if (*bt)[a].BoundingVolume.Growth(bv) <= (*bt)[b].BoundingVolume.Growth(bv) {
				n = a
			} else {
				n = b
			}
		}
		old := (*bt)[n]
		i := len(*bt)
		(*bt) = append((*bt), BVHNode{World: w,
			Parent:         n,
			BoundingVolume: bv,
			Children:       [2]int{BVH_NIL, BVH_NIL},
			Body:           e},
			BVHNode{World: w,
				Parent:         n,
				BoundingVolume: old.BoundingVolume,
				Children:       [2]int{BVH_NIL, BVH_NIL},
				Body:           old.Body})

		(*bt)[n].Body = ywd.NullEntity
		(*bt)[n].Children = [2]int{i, i + 1}
		(*bt)[n].BoundingVolume = (*bt)[n].BoundingVolume.Grow(bv, old.BoundingVolume)
	}
}
func (s *BVHNode) IsLeaf() bool {
	return s.Body != ywd.NullEntity
}
