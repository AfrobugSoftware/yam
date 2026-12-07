package ycore

import (
	"slices"
	"sync"
	"yam/y3d"
	"yam/yphy"
	"yam/ywd"
)

var (
	wg sync.WaitGroup
)

func UpdateGS(w *ywd.World) {
	entities := w.Query(ywd.RootComponent)
	for _, e := range entities {
		wg.Go(func() {
			UpdateHierarchyTransform(w, e)
			UpdateHierarchyBoundingVolume(w, e)
		})
	}
	wg.Wait()
}

func UpdateHierarchyTransform(w *ywd.World, root ywd.EntityId) {
	q := make([]ywd.EntityId, 0)
	q = append(q, root)
	for len(q) > 0 {
		e := q[0]
		q = q[1:]
		transform := y3d.Transform{}
		scale := w.GetComponent(e, ywd.ScaleComponent).(y3d.Vec3)
		position := w.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
		orientation := w.GetComponent(e, ywd.OrientationComponent).(y3d.Quaternion)
		transform.Local = y3d.TRS(position,
			orientation,
			scale)
		//the tensor is still local to the entity in,
		//need to figure out a way to transform it to the world space of the parent
		if w.HasComponent(e, ywd.InertiaTensorComponent) {
			t := w.GetComponent(e, ywd.InertiaTensorComponent).(yphy.InertiaTensor)
			t.Transform(orientation)
			w.SetComponent(e, ywd.InertiaTensorComponent, t)
		}
		if w.HasComponent(e, ywd.HierarchyComponent) {
			h := w.GetComponent(e, ywd.HierarchyComponent).(ywd.Hierarchy)
			if h.Parent == ywd.NullEntity {
				transform.World = transform.Local
			} else {
				ptransform := w.GetComponent(h.Parent, ywd.TransformComponent).(y3d.Transform)
				transform.World = ptransform.World.Mul(transform.Local)
			}
			q = append(q, h.Children...)
		} else {
			transform.World = transform.Local
		}
		w.SetComponent(e, ywd.TransformComponent, transform)
	}
}

func UpdateHierarchyBoundingVolume(w *ywd.World, root ywd.EntityId) {
	stack := []ywd.EntityId{root}
	order := []ywd.EntityId{}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		order = append(order, n)
		if w.HasComponent(n, ywd.HierarchyComponent) {
			h := w.GetComponent(n, ywd.HierarchyComponent).(ywd.Hierarchy)
			if len(h.Children) > 0 {
				stack = append(stack, h.Children...)
			}
		}
	}
	for i := len(order) - 1; i > 0; i-- {
		e := order[i]
		transform := w.GetComponent(e, ywd.TransformComponent).(y3d.Transform)
		box := w.GetComponent(e, ywd.BoundingVolumeComponent).(yphy.Box)
		box = box.Transform(transform.World).(yphy.Box)
		if w.HasComponent(e, ywd.HierarchyComponent) {
			h := w.GetComponent(e, ywd.HierarchyComponent).(ywd.Hierarchy)
			if len(h.Children) > 0 {
				for _, c := range h.Children {
					b := w.GetComponent(c, ywd.BoundingVolumeComponent).(yphy.Box)
					box.World.Max = y3d.Max(box.World.Max, b.World.Max)
					box.World.Min = y3d.Min(box.World.Min, b.World.Min)
				}
			}
		}
		w.SetComponent(e, ywd.BoundingVolumeComponent, box)
	}
}

func RemoveFromWorld(w *ywd.World) {
	entites := w.Query(ywd.PositionComponent)
	for _, e := range entites {
		position := w.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
		if position.Y < -10 {
			if w.HasComponent(e, ywd.InstanceOfComponent) {
				i := w.GetComponent(e, ywd.InstanceOfComponent).(ywd.EntityId)
				intances := w.GetComponent(i, ywd.InstanceComponent).([]ywd.EntityId)
				intances = slices.DeleteFunc(intances, func(ie ywd.EntityId) bool {
					return ie == e
				})
				w.SetComponent(i, ywd.InstanceComponent, intances)
			}
			w.DestroyEntity(e)
		}
	}
}

func UpdateTranform(w *ywd.World) {
	entites := w.Query(
		ywd.PositionComponent,
		ywd.OrientationComponent,
		ywd.ScaleComponent,
		ywd.TransformComponent,
		ywd.BoundingVolumeComponent,
	)
	for _, e := range entites {
		wg.Go(func() {
			scale := w.GetComponent(e, ywd.ScaleComponent).(y3d.Vec3)
			position := w.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
			orientation := w.GetComponent(e, ywd.OrientationComponent).(y3d.Quaternion)
			box := w.GetComponent(e, ywd.BoundingVolumeComponent).(yphy.Box)
			transform := y3d.Transform{}
			transform.World = y3d.TRS(position,
				orientation,
				scale)
			if w.HasComponent(e, ywd.InertiaTensorComponent) {
				t := w.GetComponent(e, ywd.InertiaTensorComponent).(yphy.InertiaTensor)
				t.Transform(orientation)
				w.SetComponent(e, ywd.InertiaTensorComponent, t)
			}
			box = box.TransformScale(position, scale)
			w.SetComponent(e, ywd.BoundingVolumeComponent, box)
			w.SetComponent(e, ywd.TransformComponent, transform)
		})
	}
	wg.Wait()
}

func UpdateColliders(w *ywd.World) {
	entites := w.Query(ywd.ColliderComponent,
		ywd.TransformComponent)
	for _, e := range entites {
		wg.Go(func() {
			collider := w.GetComponent(e, ywd.ColliderComponent).(yphy.Collider)
			transform := w.GetComponent(e, ywd.TransformComponent).(y3d.Transform)
			collider = collider.Transform(transform.World)
			w.SetComponent(e, ywd.ColliderComponent, collider)
		})
	}
	wg.Wait()
}

func UpdateBVH(w *ywd.World, bvh *yphy.BVHTreee) {
	*bvh = (*bvh)[:0] //clear tree
	entites := w.Query(ywd.BoundingVolumeComponent)
	for _, e := range entites {
		bvh.Insert(w, e)
	}
}

// no broad phase, need to find how to build the BVH for board phase
func GetContacts(cq *yphy.ContactQueue, bvh *yphy.BVHTreee, w *ywd.World) {
	pc := bvh.GetPotentialContacts()
	for _, p := range pc {
		e := p[0]
		f := p[1]
		if w.HasComponent(e, ywd.ColliderComponent) &&
			w.HasComponent(f, ywd.ColliderComponent) {
			colliderE := w.GetComponent(e, ywd.ColliderComponent).(yphy.Collider)
			colliderF := w.GetComponent(f, ywd.ColliderComponent).(yphy.Collider)
			if colliderE.Intersects(colliderF) {
				colliderE.GenerateContact(colliderF, cq)
			}
		}
	}

}

func UpdateMovement(w *ywd.World, deltaTime float32) {
	entites := w.Query(ywd.MoveComponent,
		ywd.PositionComponent,
		ywd.OrientationComponent)
	for _, e := range entites {
		//change to go routine pool
		wg.Go(
			func() {
				movement := w.GetComponent(e, ywd.MoveComponent).(*Move)
				movement.Update(w, e, deltaTime)
			})
	}
	wg.Wait()
}
