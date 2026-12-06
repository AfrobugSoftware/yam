package ycore

import (
	"yam/y3d"
	"yam/yphy"
	"yam/ywd"
)

// reused data
// per frame allocations
var (
	q              = make([]ywd.EntityId, 0, 1000)
	mats           = make([]y3d.Mat4, 0, 1000)
	rs             = make([]PerObjectRenderState, 0, 1000)
	tags           = make([]uint32, 0, 1000)
	boundingMatrix = make([]y3d.Mat4, 0, 1000)
	es             = make([]ywd.EntityId, 0)
)

func RenderSceneGraph(r *RenderManager) {
	w := r.World
	vm := r.VertextManager
	q = q[:0]
	mats = mats[:0]
	rs = rs[:0]
	tags = tags[:0]

	roots := w.Query(ywd.RootComponent)
	q = append(q, roots...)
	planes := r.GetFrustumPlanes()
	for len(q) > 0 {
		e := q[0]
		q = q[1:]
		if w.HasComponent(e, ywd.HierarchyComponent) {
			hierarchy := w.GetComponent(e, ywd.HierarchyComponent).(ywd.Hierarchy)
			q = append(q, hierarchy.Children...)
		}
		if w.HasComponent(e, ywd.RenderableComponent) {
			renderable := w.GetComponent(e, ywd.RenderableComponent).(Renderable)
			v, err := vm.GetCache(renderable.VertexType, renderable.VertexCacheId)
			if err != nil {
				continue //no cache for this entity
			}
			v.ShadowMap = r.shadowMap //adds the shadow map to cache at binding point 15
			//how to handle instances of a root entity, this here would not work
			//or which is the way it works not, each entity of the graph would have its own instances
			//so you create a graph instance at once
			if w.HasComponent(e, ywd.InstanceComponent) {
				instances := r.World.GetComponent(e, ywd.InstanceComponent).([]ywd.EntityId)
				for _, ie := range instances {
					if !w.IsEntity(ie) || !w.HasComponent(ie, ywd.BoundingVolumeComponent,
						ywd.TransformComponent) {
						//entity has been removed
						continue
					}
					box := w.GetComponent(ie, ywd.BoundingVolumeComponent).(yphy.Box)
					if !box.IsVisiable(planes[:]) {
						continue
					}
					if w.HasComponent(ie, ywd.SkeletonComponent) {
						s := r.World.GetComponent(ie, ywd.SkeletonComponent).(*Skeleton)
						idx, err := v.AddSkeleton(s)
						if err != nil {
							panic(err)
						}
						renderable.RenderParams.BaseJointIdx = uint32(idx)
						renderable.RenderParams.SetFlag(FLAG_ANIMATED)
					}
					if r.World.HasComponent(ie, ywd.PbrMaterialComponent) {
						//if we have textures for materials bound to this entity
						nrs := renderable.RenderParams
						//have only one source of truth for textures
						pbrs := w.GetComponent(ie, ywd.PbrMaterialComponent).([]PbrMaterial)
						if len(pbrs) > 0 {
							pbr := pbrs[0]
							t, err := v.AddTexture(pbr.Albeo)
							if err == nil {
								nrs.SetFlag(FLAG_TEXTURED_ALBEO)
								nrs.Tex1 = uint32(t)
							}
							t, err = v.AddTexture(pbr.Specular)
							if err == nil {
								nrs.SetFlag(FLAG_TEXTURED_SPECULAR)
								nrs.Tex2 = uint32(t)
							}
							t, err = v.AddTexture(pbr.NormalMap)
							if err == nil {
								nrs.SetFlag(FLAG_TEXTURED_NORMAL)
								nrs.Tex1 = uint32(t)
							}
							rs = append(rs, nrs)
						}
					} else {
						rs = append(rs, renderable.RenderParams)
					}
					mats = append(mats, r.World.GetComponent(ie, ywd.TransformComponent).(y3d.Transform).World)
					tags = append(tags, uint32(ie))
				}
				renderable.DrawCmd.InstanceCount = uint32(len(mats))
				v.AddInstances(&renderable.DrawCmd)
				v.AddRenderState(int(renderable.DrawCmd.BaseInstance), rs...)
				v.AddMatrix(int(renderable.DrawCmd.BaseInstance), mats...)
				v.AddTag(int(renderable.DrawCmd.BaseInstance), tags...)
				rs = rs[:0]
				mats = mats[:0]
				tags = tags[:0]
			} else {
				if !w.HasComponent(e, ywd.BoundingVolumeComponent,
					ywd.TransformComponent) {
					//entity cannot be rendered
					continue
				}
				box := w.GetComponent(e, ywd.BoundingVolumeComponent).(yphy.Box)
				if !box.IsVisiable(planes[:]) {
					continue
				}
				transform := w.GetComponent(e, ywd.TransformComponent).(y3d.Transform)
				v.AddInstances(&renderable.DrawCmd)
				v.AddMatrix(int(renderable.DrawCmd.BaseInstance), transform.World) //this needs to be world
				if w.HasComponent(e, ywd.SkeletonComponent) {
					s := r.World.GetComponent(e, ywd.SkeletonComponent).(*Skeleton)
					idx, err := v.AddSkeleton(s)
					if err != nil {
						panic(err)
					}
					renderable.RenderParams.BaseJointIdx = uint32(idx)
					renderable.RenderParams.SetFlag(FLAG_ANIMATED)
				}
				if w.HasComponent(e, ywd.PbrMaterialComponent) {
					//if we have textures for materials bound to this entity
					//TODO: add a layer of indirection so that the textures can have a single source of truth
					nrs := renderable.RenderParams
					pbrs := w.GetComponent(e, ywd.PbrMaterialComponent).([]PbrMaterial)
					var pbr PbrMaterial
					if len(pbrs) > 0 {
						pbr = pbrs[0]
						t, err := v.AddTexture(pbr.Albeo)
						if err == nil {
							nrs.SetFlag(FLAG_TEXTURED_ALBEO)
							nrs.Tex1 = uint32(t)
						}
						t, err = v.AddTexture(pbr.Specular)
						if err == nil {
							nrs.SetFlag(FLAG_TEXTURED_SPECULAR)
							nrs.Tex2 = uint32(t)
						}
						t, err = v.AddTexture(pbr.NormalMap)
						if err == nil {
							nrs.SetFlag(FLAG_TEXTURED_NORMAL)
							nrs.Tex3 = uint32(t)
						}
						if r.World.HasComponent(e, ywd.PbrMaterialDataComponent) {
							pbrDat := r.World.GetComponent(e, ywd.PbrMaterialDataComponent).([]PbrMaterialData)
							indx, err := v.AddPbrMaterialData(pbrDat...)
							if err != nil {
								panic(err)
							}
							nrs.BasePbrMatIdx = uint32(indx)
						}
						v.AddRenderState(int(renderable.DrawCmd.BaseInstance), nrs)
					}
				} else {
					if w.HasComponent(e, ywd.PbrMaterialDataComponent) {
						pbrDat := r.World.GetComponent(e, ywd.PbrMaterialDataComponent).([]PbrMaterialData)
						indx, err := v.AddPbrMaterialData(pbrDat...)
						if err != nil {
							panic(err)
						}
						renderable.RenderParams.BasePbrMatIdx = uint32(indx)
					}
					v.AddRenderState(int(renderable.DrawCmd.BaseInstance), renderable.RenderParams)
				}
				v.AddTag(int(renderable.DrawCmd.BaseInstance), uint32(e))
			}
			v.AddDrawCommand(renderable.DrawCmd)
		}
	}
}
