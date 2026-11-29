package ycore

import (
	"sync"
	"yam/y3d"
	"yam/yphy"
	"yam/ywd"
)

var (
	wg sync.WaitGroup
)

func UpdateGS(w *ywd.World, owner ywd.EntityId, hierarchy ywd.Hierarchy) {
	transform := w.GetComponent(owner, ywd.TransformComponent).(Transform)
	box := w.GetComponent(owner, ywd.BoundingBoxComponent).(yphy.Box)
	if hierarchy.Parent == ywd.NullEntity {
		transform.World = transform.Local
	} else {
		ptransform := w.GetComponent(hierarchy.Parent, ywd.TransformComponent).(Transform)
		transform.World = ptransform.World.Mul(transform.Local)
		box.World = transform.TransformAABB(box.Local)
	}
	w.SetComponent(owner, ywd.TransformComponent, transform)
	for _, c := range hierarchy.Children {
		h := w.GetComponent(c, ywd.HierarchyComponent).(ywd.Hierarchy)
		UpdateGS(w, c, h)
		b := w.GetComponent(c, ywd.BoundingBoxComponent).(yphy.Box)
		box.World.Max = y3d.Max(box.World.Max, b.World.Max)
		box.World.Min = y3d.Min(box.World.Min, b.World.Min)
	}
	w.SetComponent(owner, ywd.BoundingBoxComponent, box)
}

func UpdateTranform(w *ywd.World) {
	entites := w.Query(
		ywd.PositionComponent,
		ywd.OrientationComponent,
		ywd.ScaleComponent,
		ywd.TransformComponent,
		ywd.BoundingBoxComponent,
	)
	for _, e := range entites {
		wg.Go(func() {
			transform := w.GetComponent(e, ywd.TransformComponent).(Transform)
			scale := w.GetComponent(e, ywd.ScaleComponent).(y3d.Vec3)
			position := w.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
			orientation := w.GetComponent(e, ywd.OrientationComponent).(y3d.Quaternion)
			box := w.GetComponent(e, ywd.BoundingBoxComponent).(yphy.Box)

			transform.World = y3d.TRS(position,
				orientation,
				scale)
			box = box.TransformScale(position, scale)
			w.SetComponent(e, ywd.BoundingBoxComponent, box)
			w.SetComponent(e, ywd.TransformComponent, transform)
		})
	}
	wg.Wait()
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
