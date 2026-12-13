package ycore

import (
	"bytes"
	"errors"
	"reflect"
	"unsafe"
	"yam/y3d"

	"github.com/go-gl/gl/v4.3-core/gl"
)

const (
	ENTITY_SELECTED = 1 << iota
)

const (
	MAX_PRIMITIVE = 100
)

// render flags
const (
	FLAG_SELECTED = 1 << iota
	FLAG_TEXTURED_ALBEO
	FLAG_TEXTURED_SPECULAR
	FLAG_TEXTURED_NORMAL
	FLAG_COLORED
	FLAG_ANIMATED
)

type PerObjectRenderState struct {
	Alpha         float32
	Flag          uint32
	Tex1          uint32
	Tex2          uint32
	Tex3          uint32
	Tex4          uint32
	BaseJointIdx  uint32
	BasePbrMatIdx uint32
}

func (p *PerObjectRenderState) SetFlag(flag uint32) {
	p.Flag |= flag
}

func (p *PerObjectRenderState) ClearFlag(flag uint32) {
	p.Flag &^= flag
}

type VertexFormat struct {
	ComponentSize  int32
	Type           uint32
	RelativeOffset uint32
	Normalized     bool
	BindingIndex   uint32
}

type DrawCommand struct {
	Count         uint32
	InstanceCount uint32
	FirstIndex    uint32
	BaseVertex    uint32
	BaseInstance  uint32
}

type VertexCache struct {
	Vao               uint32
	VertexVbo         uint32
	IndexVbo          uint32
	DrawCommandBo     uint32
	DrawIndexVbo      uint32
	PPVbo             uint32
	WorldMatrixSSBO   uint32
	RenderStateSSBO   uint32
	JointSSBO         uint32
	TagSSBO           uint32
	PBRMaterialSSBO   uint32
	MaxVertices       int32
	MaxIndices        int32
	MaxDrawCommands   int32
	MaxInstances      int32
	MaxJoints         int32
	MaxTags           int32
	NumVertics        int32
	NumIndices        int32
	NumDrawCommands   int32
	NumOfInstances    int32
	NumOfJoints       int32
	NumOfTags         int32
	NumOfPbrMaterials int32
	Stride            int32
	DrawMode          uint32
	Id                int
	Textures          []uint32
	Samplers          []int32
	Units             int32
	ShadowMap         uint32
	EnviromentMap     uint32
	Format            []VertexFormat
	SkinManager       *TextureManager
	VManager          *VertexCacheManager
}

func NewVertexCache(
	skinmanager *TextureManager,
	vertexManger *VertexCacheManager,
	maxVertex, maxIndex, maxDraws, maxInstances, maxJoints int32,
	stride int32,
	drawMode uint32,
	id int,
	format []VertexFormat,
) *VertexCache {
	var vao, vvbo, ivbo, dcbo, divbo, mssbo, rfssobo, jssbo, pickSSBO, pbrSSBO, ppVbo uint32
	gl.CreateVertexArrays(1, &vao)
	gl.BindVertexArray(vao)

	gl.CreateBuffers(1, &vvbo)
	gl.NamedBufferStorage(vvbo, int(maxVertex*stride), nil, gl.DYNAMIC_STORAGE_BIT)
	UpdateGPUMem(uint64(maxVertex * stride))
	for _, f := range format {
		gl.VertexArrayAttribBinding(vao, f.BindingIndex, VERTEX_ATTRIBUTE_BINDING)
		switch f.Type {
		case gl.UNSIGNED_INT, gl.UNSIGNED_BYTE, gl.UNSIGNED_SHORT:
			gl.VertexArrayAttribIFormat(vao, f.BindingIndex, f.ComponentSize, f.Type, f.RelativeOffset)
		default:
			gl.VertexArrayAttribFormat(vao, f.BindingIndex, f.ComponentSize, f.Type, f.Normalized, f.RelativeOffset)
		}
		gl.EnableVertexArrayAttrib(vao, f.BindingIndex)
	}
	gl.VertexArrayVertexBuffer(vao, VERTEX_ATTRIBUTE_BINDING, vvbo, 0, stride)

	gl.CreateBuffers(1, &ivbo)
	gl.NamedBufferStorage(ivbo, int(maxIndex*4), nil, gl.DYNAMIC_STORAGE_BIT)
	UpdateGPUMem(uint64(maxIndex * 4))
	gl.VertexArrayElementBuffer(vao, ivbo)

	gl.CreateBuffers(1, &divbo)
	gl.NamedBufferStorage(divbo, int(maxInstances*int32(unsafe.Sizeof(uint32(0)))), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	UpdateGPUMem(uint64(maxInstances * int32(unsafe.Sizeof(uint32(0)))))
	gl.VertexArrayAttribBinding(vao, DRAW_INDEX_BINDING, DRAW_INDEX_BINDING)
	gl.VertexArrayVertexBuffer(vao, DRAW_INDEX_BINDING, divbo, 0, int32(unsafe.Sizeof(uint32(0))))
	gl.VertexArrayAttribIFormat(vao, DRAW_INDEX_BINDING, 1, gl.UNSIGNED_INT, 0)
	gl.VertexArrayVertexAttribDivisorEXT(vao, DRAW_INDEX_BINDING, 1)
	gl.EnableVertexArrayAttrib(vao, DRAW_INDEX_BINDING)

	gl.CreateBuffers(1, &ppVbo)
	gl.NamedBufferStorage(ppVbo, int(maxVertex*int32(unsafe.Sizeof(uint32(0)))), nil, gl.DYNAMIC_STORAGE_BIT)
	zero := uint32(0)
	gl.ClearNamedBufferData(ppVbo, gl.R32UI, gl.RED_INTEGER, gl.UNSIGNED_INT, gl.Ptr(&zero))
	UpdateGPUMem(uint64(maxVertex * int32(unsafe.Sizeof(uint32(0)))))
	gl.VertexArrayAttribBinding(vao, PRIMITIVE_ID_BINDING, PRIMITIVE_ID_BINDING)
	gl.VertexArrayVertexBuffer(vao, PRIMITIVE_ID_BINDING, ppVbo, 0, int32(unsafe.Sizeof(uint32(0))))
	gl.VertexArrayAttribIFormat(vao, PRIMITIVE_ID_BINDING, 1, gl.UNSIGNED_INT, 0)
	gl.EnableVertexArrayAttrib(vao, PRIMITIVE_ID_BINDING)

	gl.CreateBuffers(1, &dcbo)
	gl.NamedBufferStorage(dcbo, int(unsafe.Sizeof(DrawCommand{})*uintptr(maxDraws)), nil, gl.DYNAMIC_STORAGE_BIT)
	UpdateGPUMem(uint64(unsafe.Sizeof(DrawCommand{}) * uintptr(maxDraws)))
	//create the world matrix ssbo
	gl.CreateBuffers(1, &mssbo)
	gl.NamedBufferStorage(mssbo, int((unsafe.Sizeof(y3d.Mat4{})*2)*uintptr(maxInstances)), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	UpdateGPUMem(uint64(unsafe.Sizeof(y3d.Mat4{}) * uintptr(maxInstances)))
	gl.CreateBuffers(1, &rfssobo)
	gl.NamedBufferStorage(rfssobo, int(unsafe.Sizeof(PerObjectRenderState{})*uintptr(maxInstances)), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	UpdateGPUMem(uint64(unsafe.Sizeof(PerObjectRenderState{}) * uintptr(maxInstances)))

	gl.CreateBuffers(1, &jssbo)
	gl.NamedBufferStorage(jssbo, int(unsafe.Sizeof(y3d.Mat4{}))*int(maxJoints),
		nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)

	gl.CreateBuffers(1, &pickSSBO)
	gl.NamedBufferStorage(pickSSBO, int(4*maxInstances), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)

	gl.CreateBuffers(1, &pbrSSBO)
	gl.NamedBufferStorage(pbrSSBO, int(unsafe.Sizeof(PbrMaterialData{})*uintptr(maxInstances*MAX_PRIMITIVE)),
		nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	UpdateGPUMem(uint64(unsafe.Sizeof(PbrMaterialData{}) * uintptr(maxInstances*MAX_PRIMITIVE)))

	err := CheckError()
	if err != nil {
		panic(err)
	}
	var uints int32
	gl.GetIntegerv(gl.MAX_TEXTURE_IMAGE_UNITS, &uints)
	return &VertexCache{
		Vao:             vao,
		VertexVbo:       vvbo,
		IndexVbo:        ivbo,
		DrawCommandBo:   dcbo,
		DrawIndexVbo:    divbo,
		PPVbo:           ppVbo,
		WorldMatrixSSBO: mssbo,
		JointSSBO:       jssbo,
		TagSSBO:         pickSSBO,
		RenderStateSSBO: rfssobo,
		PBRMaterialSSBO: pbrSSBO,
		MaxVertices:     maxVertex,
		MaxIndices:      maxIndex,
		MaxDrawCommands: maxDraws,
		MaxInstances:    maxInstances,
		MaxTags:         maxInstances,
		MaxJoints:       maxJoints,
		Stride:          stride,
		Id:              id,
		DrawMode:        drawMode,
		VManager:        vertexManger,
		Format:          format,
		Textures:        make([]uint32, 0, uints),
		Samplers:        make([]int32, 0, uints),
		Units:           14, //uints,
	}

}
func (v *VertexCache) IsFull(size int) bool {
	n := size / int(v.Stride)
	return v.NumVertics+int32(n) >= v.MaxVertices
}
func (v *VertexCache) AddPolygon(indices []uint32,
	vertices []y3d.PVertex) error {
	if int32(len(vertices)*12) >= (v.Stride*v.MaxVertices) ||
		int32(len(indices)*4) >= (v.MaxIndices*4) {
		return errors.New("cannot add data, please check parameters sizes")
	}
	if v.Stride != int32(unsafe.Sizeof(y3d.PVertex{})) {
		return errors.New("cannot write to this cache, stride size not 36")
	}
	for i, x := range indices {
		indices[i] = x + uint32(v.NumVertics)
	}
	asBytes := func(v reflect.Value, count int) []byte {
		addr := unsafe.Pointer(v.Index(0).UnsafeAddr())
		return unsafe.Slice((*byte)(addr), count)
	}
	size := len(vertices) * int(unsafe.Sizeof(y3d.PVertex{}))
	vb := asBytes(reflect.ValueOf(vertices), size)
	ib := asBytes(reflect.ValueOf(indices), len(indices)*4)
	count := len(vertices)
	gl.NamedBufferSubData(v.VertexVbo,
		int(v.Stride*v.NumVertics),
		size,
		gl.Ptr(vb))
	v.NumVertics += int32(count)
	gl.NamedBufferSubData(v.IndexVbo,
		int(4*v.NumIndices),
		len(ib),
		gl.Ptr(ib))
	v.NumIndices += int32(len(indices))
	return CheckError()
}
func (v *VertexCache) GrowVextexBuffer() {
	var size int32
	gl.GetNamedBufferParameteriv(v.VertexVbo, gl.BUFFER_SIZE, &size)
	newSize := size * 2
	var s uint32
	gl.CreateBuffers(1, &s)
	gl.NamedBufferStorage(s, int(newSize), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	gl.NamedCopyBufferSubDataEXT(v.VertexVbo, s, 0, 0, int(size))
	gl.VertexArrayVertexBuffer(v.Vao, VERTEX_ATTRIBUTE_BINDING, s, 0, v.Stride)
	gl.DeleteBuffers(1, &v.VertexVbo)
	v.VertexVbo = s
	v.MaxVertices = v.MaxVertices * 2
	err := CheckError()
	if err != nil {
		panic(err)
	}
}

func (v *VertexCache) GrowIndexBuffer() {
	var size int32
	gl.GetNamedBufferParameteriv(v.IndexVbo, gl.BUFFER_SIZE, &size)
	newSize := size * 2
	var s uint32
	gl.CreateBuffers(1, &s)
	gl.NamedBufferStorage(s, int(newSize), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	gl.NamedCopyBufferSubDataEXT(v.IndexVbo, s, 0, 0, int(size))
	gl.VertexArrayElementBuffer(v.Vao, s)
	gl.DeleteBuffers(1, &v.IndexVbo)
	v.IndexVbo = s
	v.MaxIndices = v.MaxIndices * 2
	err := CheckError()
	if err != nil {
		panic(err)
	}
}

func (v *VertexCache) Add(command *DrawCommand,
	dataV, dataI, dataP *bytes.Buffer) error {
	if dataV == nil || dataI == nil {
		return errors.New("cannot load empty vertex or index buffer")
	}
	if dataV.Len()+int(v.Stride*v.NumVertics) >= int(v.Stride)*int(v.MaxVertices) {
		v.GrowVextexBuffer()
	}
	if dataI.Len()+int(4*v.NumIndices) > int(4*v.MaxIndices) {
		v.GrowIndexBuffer()
	}
	gl.NamedBufferSubData(v.VertexVbo,
		int(v.Stride*v.NumVertics),
		dataV.Len(),
		gl.Ptr(dataV.Bytes()))
	gl.NamedBufferSubData(v.IndexVbo,
		int(4*v.NumIndices),
		dataI.Len(),
		gl.Ptr(dataI.Bytes()))
	if dataP != nil && dataP.Len() > 0 {
		gl.NamedBufferSubData(v.PPVbo,
			int(v.NumVertics*int32(unsafe.Sizeof(uint32(0)))),
			dataP.Len(),
			gl.Ptr(dataP.Bytes()))
	}
	command.BaseVertex = uint32(v.NumVertics)
	command.FirstIndex = uint32(v.NumIndices)
	command.Count = uint32(dataI.Len() / 4)
	command.InstanceCount = 1 //always set to one
	v.NumVertics += int32(dataV.Len() / int(v.Stride))
	v.NumIndices += int32(dataI.Len() / 4)
	return CheckError()
}

func (v *VertexCache) AddPbrMaterialData(data ...PbrMaterialData) (uint32, error) {
	if len(data) >= int(v.MaxInstances*MAX_PRIMITIVE) {
		return 0, errors.New("no space for pbr material data")
	}
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(reflect.ValueOf(data).Index(0).UnsafeAddr())),
		len(data)*int(unsafe.Sizeof(PbrMaterialData{})))
	gl.NamedBufferSubData(v.PBRMaterialSSBO,
		int(v.NumOfPbrMaterials)*int(unsafe.Sizeof(PbrMaterialData{})),
		len(data)*int(unsafe.Sizeof(PbrMaterialData{})),
		gl.Ptr(bytes))
	baseIndex := uint32(v.NumOfPbrMaterials)
	v.NumOfPbrMaterials += int32(len(data))
	return baseIndex, CheckError()
}

func (v *VertexCache) IsEmpty() bool {
	return v.NumVertics == 0 || v.NumDrawCommands == 0
}

func (v *VertexCache) AddSkeleton(s *Skeleton) (int, error) {
	if v.NumOfJoints >= v.MaxJoints {
		return 0, errors.New("cannot add more joints to the cache")
	}
	addr := unsafe.Slice((*byte)(unsafe.Pointer(reflect.ValueOf(s.JointP).Index(0).UnsafeAddr())),
		int(unsafe.Sizeof(y3d.Mat4{}))*len(s.JointP))
	gl.NamedBufferSubData(v.JointSSBO, int(unsafe.Sizeof(y3d.Mat4{}))*int(v.NumOfJoints), len(addr), gl.Ptr(addr))
	baseJoint := v.NumOfJoints
	v.NumOfJoints += int32(len(s.Joints))
	return int(baseJoint), CheckError()
}

func (v *VertexCache) AddTag(baseInstance int, tag ...uint32) error {
	if len(tag) == 0 {
		return nil
	}
	if v.NumOfTags >= v.MaxTags {
		return errors.New("cannot add more tags") //we should make this growable
	}
	if baseInstance+len(tag) >= int(v.MaxTags) {
		return errors.New("invalid tag range")
	}
	ptr := gl.MapNamedBufferRange(
		v.TagSSBO,
		int(unsafe.Sizeof(uint32(0)))*int(baseInstance),
		int(len(tag)*int(unsafe.Sizeof(uint32(0)))),
		gl.MAP_WRITE_BIT|gl.MAP_INVALIDATE_RANGE_BIT,
	)
	if ptr == nil {
		CheckError()
		return errors.New("cannot load world matrix")
	}
	slice := unsafe.Slice((*uint32)(ptr), len(tag))
	copy(slice, tag)
	if !gl.UnmapNamedBuffer(v.TagSSBO) {
		CheckError()
		return errors.New("cannot release tag buffer")
	}
	v.NumOfTags += int32(len(tag))
	return CheckError()
}

func (v *VertexCache) AddInstances(command *DrawCommand) error {
	if v.NumOfInstances >= v.MaxInstances {
		return errors.New("no space for new instances")
	}
	command.BaseInstance = uint32(v.NumOfInstances)
	instanceCount := int(command.InstanceCount)
	ptr := gl.MapNamedBufferRange(
		v.DrawIndexVbo,
		int(unsafe.Sizeof(uint32(0)))*int(command.BaseInstance),
		int(unsafe.Sizeof(uint32(0)))*instanceCount,
		gl.MAP_WRITE_BIT|gl.MAP_INVALIDATE_RANGE_BIT,
	)
	if ptr == nil {
		return CheckError()
	}
	id := unsafe.Slice((*uint32)(ptr), instanceCount)
	for i := range instanceCount {
		id[i] = uint32(i + int(command.BaseInstance))
	}
	if !gl.UnmapNamedBuffer(v.DrawIndexVbo) {
		return CheckError()
	}
	v.NumOfInstances += int32(instanceCount)
	return CheckError()
}

func (v *VertexCache) AddDrawCommand(command DrawCommand) error {
	if v.NumDrawCommands >= v.MaxDrawCommands {
		return errors.New("no space for command")
	}
	gl.NamedBufferSubData(v.DrawCommandBo, int(unsafe.Sizeof(command)*uintptr(v.NumDrawCommands)),
		int(unsafe.Sizeof(command)), unsafe.Pointer(&command))
	v.NumDrawCommands++
	return CheckError()
}

func (v *VertexCache) AddRenderState(baseInstance int, flag ...PerObjectRenderState) error {
	if len(flag) == 0 {
		return nil
	}
	if baseInstance+len(flag) >= int(v.MaxInstances) {
		return errors.New("invalid render buffer instance range")
	}
	ptr := gl.MapNamedBufferRange(
		v.RenderStateSSBO,
		int(unsafe.Sizeof(PerObjectRenderState{}))*int(baseInstance),
		int(len(flag)*int(unsafe.Sizeof(PerObjectRenderState{}))),
		gl.MAP_WRITE_BIT|gl.MAP_INVALIDATE_RANGE_BIT,
	)
	if ptr == nil {
		CheckError()
		return errors.New("cannot load render state buffer")
	}
	slice := unsafe.Slice((*PerObjectRenderState)(ptr), len(flag))
	copy(slice, flag)
	if !gl.UnmapNamedBuffer(v.RenderStateSSBO) {
		CheckError()
		return errors.New("cannot release render state buffer")
	}
	return CheckError()
}

func (v *VertexCache) AddMatrix(baseInstance int, world ...y3d.Mat4) error {
	if len(world) == 0 {
		return nil
	}
	if baseInstance+len(world) >= int(v.MaxInstances) {
		return errors.New("invalid matrix instance range")
	}
	type outObject struct {
		world  y3d.Mat4
		normal y3d.Mat4
	}
	ptr := gl.MapNamedBufferRange(
		v.WorldMatrixSSBO,
		int(unsafe.Sizeof(outObject{}))*int(baseInstance),
		int(len(world)*int(unsafe.Sizeof(outObject{}))),
		gl.MAP_WRITE_BIT|gl.MAP_INVALIDATE_RANGE_BIT,
	)
	if ptr == nil {
		CheckError()
		return errors.New("cannot load world matrix")
	}
	out := unsafe.Slice((*outObject)(ptr), len(world))
	for i := range world {
		hold := world[i]
		out[i].world = hold
		hold[12] = 0
		hold[13] = 0
		hold[14] = 0
		out[i].normal = hold
		out[i].normal.Invert()
		out[i].normal.Transpose()
	}
	if !gl.UnmapNamedBuffer(v.WorldMatrixSSBO) {
		CheckError()
		return errors.New("cannot release world matrix buffer")
	}
	return CheckError()
}

func (v *VertexCache) AddTexture(texId uint32) (int, error) {
	if texId == 0 {
		return 0, errors.New("cannot add a 0 texture")
	}

	i := len(v.Textures)
	if i >= int(v.Units) {
		return 0, errors.New("no space for additional texture")
	}
	//see if the texture is already in
	for i, t := range v.Textures {
		if t == texId {
			return i, nil
		}
	}
	v.Textures = append(v.Textures, texId)
	return i, nil
}

func (v *VertexCache) BindTextures() {
	if v.ShadowMap != 0 {
		gl.BindTextureUnit(SHADOWMAP_UNIT_BINING, v.ShadowMap)
	}
	if v.EnviromentMap != 0 {
		gl.BindTextureUnit(ENVIROMENTMAP_UNIT_BINDING, v.EnviromentMap)
	}
	if len(v.Textures) == 0 {
		return
	}
	var lastProg int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &lastProg)
	tex_location := gl.GetUniformLocation(uint32(lastProg), gl.Str("textures"+"\x00"))
	if tex_location != -1 {
		for i, t := range v.Textures {
			v.Samplers = append(v.Samplers, int32(i))
			gl.BindTextureUnit(uint32(i), t)
			err := CheckError()
			if err != nil {
				panic(err)
			}
		}
		gl.Uniform1iv(tex_location, int32(len(v.Samplers)), &v.Samplers[0])
	}
}

func (v *VertexCache) DrawCache() error {
	if v.IsEmpty() {
		return nil
	}
	if v.NumDrawCommands != 0 {
		//how to handle framebuffer operations ??? in pipelines
		//does this skipping matter, if we are rendering the buffers in turn ?
		var lastVAO int32
		gl.GetIntegerv(gl.VERTEX_ARRAY_BINDING, &lastVAO)
		if v.Vao != uint32(lastVAO) {
			v.BindTextures()
			gl.BindVertexArray(v.Vao)
			gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, WORLD_MATRIX_BINDING, v.WorldMatrixSSBO)
			gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, JOINTS_SSBO_BINDING, v.JointSSBO)
			gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, RENDER_FLAG_BINDING, v.RenderStateSSBO)
			gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, TAG_BUFFER_BINDING, v.TagSSBO)
			gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, PBR_MATERIAL_BINDING, v.PBRMaterialSSBO)
			gl.BindBuffer(gl.DRAW_INDIRECT_BUFFER, v.DrawCommandBo)
		}
		switch v.DrawMode {
		case gl.TRIANGLES, gl.LINES, gl.LINE_STRIP:
			gl.MultiDrawElementsIndirect(v.DrawMode,
				gl.UNSIGNED_INT, nil, v.NumDrawCommands, int32(unsafe.Sizeof(DrawCommand{})))
		case gl.POINTS:
			gl.MultiDrawArraysIndirect(v.DrawMode, nil, int32(v.NumDrawCommands),
				int32(unsafe.Sizeof(DrawCommand{})))
		}
		//reset draw command buffer
		v.NumOfTags = 0
		v.NumDrawCommands = 0
		v.NumOfJoints = 0
		v.NumOfInstances = 0
		v.NumOfPbrMaterials = 0
		v.Textures = v.Textures[:0]
		v.Samplers = v.Samplers[:0]
		v.ShadowMap = 0
		v.EnviromentMap = 0
	}
	return CheckError()
}

func (v *VertexCache) Reset() {
	v.NumIndices = 0
	v.NumVertics = 0
	v.NumDrawCommands = 0
	v.NumOfInstances = 0
	v.NumOfTags = 0
	v.NumOfPbrMaterials = 0
	v.Textures = v.Textures[:0]
	v.Samplers = v.Samplers[:0]
}

func (v *VertexCache) Destroy() {
	gl.DeleteBuffers(1, &v.IndexVbo)
	gl.DeleteBuffers(1, &v.VertexVbo)
	gl.DeleteBuffers(1, &v.DrawCommandBo)
	gl.DeleteBuffers(1, &v.DrawIndexVbo)
	gl.DeleteBuffers(1, &v.WorldMatrixSSBO)
	gl.DeleteBuffers(1, &v.RenderStateSSBO)
	gl.DeleteBuffers(1, &v.JointSSBO)
	gl.DeleteBuffers(1, &v.TagSSBO)
	gl.DeleteBuffers(1, &v.PBRMaterialSSBO)
	gl.DeleteVertexArrays(1, &v.Vao)
}
