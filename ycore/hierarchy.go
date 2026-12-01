package ycore

import (
	"yam/y3d"
	"yam/yphy"
	"yam/ywd"
)

func RenderSceneGraph(w *ywd.World, r *RenderManager, root ywd.EntityId) {
	vm := r.VertextManager
	q := make([]ywd.EntityId, 0, 1000)
	q = append(q, root)
	for len(q) > 0 {
		f := q[0]
		q = q[1:]
		box := w.GetComponent(f, ywd.BoundingBoxComponent).(yphy.Box)
		c := r.GetFrustumPlanes()
		if !box.IsVisiable(c) {
			continue
		}
		if w.HasComponent(f, ywd.HierarchyComponent) {
			hierarchy := w.GetComponent(f, ywd.HierarchyComponent).(ywd.Hierarchy)
			q = append(q, hierarchy.Children...)
		}
		if w.HasComponent(f, ywd.RenderableComponent, ywd.TransformComponent) {
			renderable := w.GetComponent(f, ywd.RenderableComponent).(Renderable)
			v, err := vm.GetCache(renderable.VertexType, renderable.VertexCacheId)
			if err != nil {
				continue //no cache for this entity
			}
			transform := w.GetComponent(f, ywd.TransformComponent).(y3d.Transform)
			if w.HasComponent(f, ywd.InstanceComponent) {
				instances := r.World.GetComponent(f, ywd.InstanceComponent).([]ywd.EntityId)
				renderable.DrawCmd.InstanceCount = uint32(len(instances))
				mats := make([]y3d.Mat4, len(instances))
				rs := make([]PerObjectRenderState, len(instances))
				tags := make([]uint32, len(instances))
				for i, ie := range instances {
					mats[i] = r.World.GetComponent(ie, ywd.TransformComponent).(y3d.Transform).World
					rs[i] = renderable.RenderParams
					tags[i] = uint32(ie)
				}
				v.AddInstances(&renderable.DrawCmd)
				v.AddRenderState(int(renderable.DrawCmd.BaseInstance), rs...)
				v.AddMatrix(int(renderable.DrawCmd.BaseInstance), mats...)
				v.AddTag(int(renderable.DrawCmd.BaseInstance), tags...)
			} else {
				v.AddInstances(&renderable.DrawCmd)
				v.AddMatrix(int(renderable.DrawCmd.BaseInstance), transform.World) //this needs to be world
				v.AddRenderState(int(renderable.DrawCmd.BaseInstance), renderable.RenderParams)
				v.AddTag(int(renderable.DrawCmd.BaseInstance), uint32(f))
			}
			v.AddDrawCommand(renderable.DrawCmd)
		}
	}
}
