package ycore

import (
	"errors"
	"fmt"
	"log"
	"math"
	"reflect"
	"strings"
	"unsafe"
	"yam/y3d"
	"yam/yphy"
	"yam/yui"
	"yam/ywd"

	"github.com/go-gl/gl/v4.3-core/gl"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	MODE_2D             = 0
	MODE_3D_ORTHO       = 1
	MODE_3D_PERSPECTIVE = 2
)

const (
	DEFAULT_STAGE = 0
	SHADOW_STAGE  = 1
)

const (
	MAX_LIGHT                = 100
	VERTEX_ATTRIBUTE_BINDING = 0
	DRAW_INDEX_BINDING       = 10
	PRIMITIVE_ID_BINDING     = 11
)

const TEXTURE_UNITS_LOCATION = 5
const SHADOWMAP_UNIT_BINING = 15

// UBO
const (
	MATERIAL_UBO_BINDING = 2

	VIEW_PROJ_BINDING    = 4
	LEVEL_PARAMETERS_UBO = 5
)

// SSBO
const (
	WORLD_MATRIX_BINDING = iota
	JOINTS_SSBO_BINDING
	RENDER_FLAG_BINDING
	TAG_BUFFER_BINDING
	RENDER_PARAMS_BINDING
	PBR_MATERIAL_BINDING
)

const (
	MAX_LIGHTS                    = 127
	MAX_VERTICES                  = 100000
	MAX_INSTANCES                 = 100000
	MAX_DRAW_COMMAND              = 10000
	MAX_JOINTS                    = 10000
	MAX_BOUDNINGBOX_RENDER_MATRIX = 1000
)

// SHADOW RESOLUTION
const (
	SHADOW_WIDTH  = 2048
	SHADOW_HEIGHT = 2048
)

type RenderParameters struct {
	ViewPos      y3d.Vec3
	GameTime     float32
	shadowMatrix y3d.Mat4
	Lights       [128]y3d.Light
}

type Renderable struct {
	DrawCmd       DrawCommand
	RenderParams  PerObjectRenderState
	VertexCacheId int
	VertexType    string
}

type RenderManager struct {
	Context            sdl.GLContext
	Window             *sdl.Window
	ClearColor         y3d.Vec4
	PixelDepth         uint8
	PixelPerInch       float32
	DoubleBuffer       bool
	MinorVersion       int
	MajorVersion       int
	ViewPort           [4]y3d.Rect
	View2D             y3d.Mat4
	Proj2D             y3d.Mat4
	View3D             [4]y3d.Mat4
	InverseView3D      [4]y3d.Mat4
	ProjP              [4]y3d.Mat4
	ProjO              [4]y3d.Mat4
	ViewProj           y3d.Mat4
	Near               [4]float32
	Far                [4]float32
	Width              int
	Height             int
	Fov                [4]float32
	AspectRatio        [4]float32
	Stage              int
	Mode               int
	TextureManager     *TextureManager
	VertextManager     *VertexCacheManager
	ShaderManager      *ShaderManager
	InputManager       *InputManager
	DrawBoundingBoxes  bool
	DrawBoundingTree   bool
	DrawDebugLines     bool
	EnablePicking      bool
	PickedEntity       ywd.EntityId
	BoundingTree       *yphy.Octree
	PickRay            y3d.Vec3
	World              *ywd.World
	DrawMode           uint32
	ActiveProgram      uint32
	screenVao          uint32
	screenVbo          uint32
	screenEbo          uint32
	gBuffer            uint32
	gNormal            uint32
	gPosition          uint32
	gAlbedoSpec        uint32
	gDepth             uint32
	shadowMap          uint32
	shadowbuffer       uint32
	shadowProgram      uint32
	renderParamsSSBO   uint32
	gridVao            uint32
	gridProgram        uint32
	boundingboxssbo    uint32
	boundingboxssbocap int
	boundingboxprogram uint32
	linevao            uint32
	debugLineBuffer    uint32
	pickBuffer         uint32
	pickTexture        uint32
	pickDepth          uint32
	pickProgram        uint32
	lineCount          int
	testMaterialUbo    uint32
	lineprogram        uint32
	screenprogram      uint32
	ShowShadowMap      bool
	RenderParams       RenderParameters
	Lights             []y3d.Light
	lightSphere        int
	numLight           int
	viewubo            uint32
	RootUI             *yui.UIElement
	Pipelines          map[PipelineType]*Pipeline
}

func CheckError() error {
	ierr := gl.GetError()
	switch ierr {
	case gl.INVALID_ENUM:
		return errors.New("invalid enum")
	case gl.INVALID_VALUE:
		return errors.New("invalid value")
	case gl.INVALID_OPERATION:
		return errors.New("invalid operation")
	case gl.STACK_OVERFLOW:
		return errors.New("stack overflow")
	case gl.STACK_UNDERFLOW:
		return errors.New("stack underflow")
	case gl.OUT_OF_MEMORY:
		return errors.New("out of memory")
	case gl.INVALID_FRAMEBUFFER_OPERATION:
		return errors.New("invalid frame buffer operation")
	default:
		return nil
	}
}
func NewRenderManager(window *sdl.Window, width, height int) *RenderManager {
	rm := &RenderManager{
		Window: window,
		ClearColor: y3d.Vec4{
			X: 1,
			Y: 1,
			Z: 1,
			W: 1,
		},
		View2D: y3d.Identity,
		View3D: [4]y3d.Mat4{
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
		},
		InverseView3D: [4]y3d.Mat4{
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
		},
		Proj2D: y3d.Identity,
		ProjO: [4]y3d.Mat4{
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
		},
		ProjP: [4]y3d.Mat4{
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
			y3d.Identity,
		},
		Mode:           MODE_3D_PERSPECTIVE,
		DrawMode:       gl.TRIANGLES,
		Stage:          -1,
		EnablePicking:  true,
		DrawDebugLines: true,
		Lights:         make([]y3d.Light, 0),
		Pipelines:      make(map[PipelineType]*Pipeline),
	}
	context, err := window.GLCreateContext()
	if err != nil {
		panic(err)
	}
	rm.Context = context
	if err = gl.Init(); err != nil {
		panic(err)
	}
	fmt.Println(gl.GoStr(gl.GetString(gl.VERSION)))
	_, h, _, err := sdl.GetDisplayDPI(0)
	if err != nil {
		panic(err)
	}
	rm.PixelPerInch = h
	gl.ClearColor(rm.ClearColor.X,
		rm.ClearColor.Y,
		rm.ClearColor.Z,
		rm.ClearColor.W)
	rm.TextureManager = NewSkinManager()
	rm.VertextManager = NewVertexCacheManager(rm,
		MAX_VERTICES, MAX_VERTICES*3, MAX_DRAW_COMMAND, MAX_INSTANCES, MAX_JOINTS)
	err = CheckError()
	if err != nil {
		panic(err)
	}
	rm.ShaderManager = NewShaderManager()
	rm.CreateDefaultShader()
	fbW, fbH := window.GLGetDrawableSize()
	rm.Far[DEFAULT_STAGE] = 1000.0
	rm.Near[DEFAULT_STAGE] = 0.1
	rm.InitStage(DEFAULT_STAGE, y3d.Rect{
		X:      0,
		Y:      0,
		Height: int(fbH),
		Width:  int(fbW),
	},
		y3d.Rect{
			X:      10,
			Width:  10,
			Y:      10,
			Height: 10,
		},
		float32(y3d.ToRadians(45)),
	)
	rm.Width = int(fbW)
	rm.Height = int(fbH)

	rm.Far[SHADOW_STAGE] = 1000
	rm.Near[SHADOW_STAGE] = 0.1
	size := 10
	rm.InitStage(SHADOW_STAGE, y3d.Rect{
		X:      0,
		Y:      0,
		Width:  SHADOW_WIDTH,
		Height: SHADOW_HEIGHT,
	},
		y3d.Rect{
			X:      size,
			Width:  size,
			Y:      size,
			Height: size,
		},
		float32(y3d.ToRadians(45)))
	err = yui.Setup()
	if err != nil {
		panic(err)
	}
	gl.CreateBuffers(1, &rm.viewubo)
	gl.NamedBufferStorage(rm.viewubo, int(unsafe.Sizeof(y3d.Mat4{})),
		nil, gl.DYNAMIC_STORAGE_BIT)

	var ssbo uint32
	gl.CreateBuffers(1, &ssbo)
	gl.NamedBufferStorage(ssbo, int(unsafe.Sizeof(RenderParameters{})), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	rm.renderParamsSSBO = ssbo
	rm.Prepare2D(float32(fbW), float32(fbH), 0.1, 1000.0)
	rm.SetStage(MODE_3D_PERSPECTIVE, 0) //SET TO THE 0TH stage
	err = rm.CreateGbuffer()
	if err != nil {
		panic(err)
	}
	err = rm.CreateShadowBuffer()
	if err != nil {
		panic(err)
	}
	err = rm.CreatePickBuffer()
	if err != nil {
		panic(err)
	}

	rm.SetupGrid()

	gl.CreateBuffers(1, &ssbo)
	rm.boundingboxssbocap = int(unsafe.Sizeof(y3d.Mat4{})) * MAX_BOUDNINGBOX_RENDER_MATRIX
	gl.NamedBufferStorage(ssbo, rm.boundingboxssbocap, nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	rm.boundingboxssbo = ssbo

	gl.CreateVertexArrays(1, &rm.linevao)
	gl.CreateBuffers(1, &rm.debugLineBuffer)
	gl.NamedBufferStorage(rm.debugLineBuffer, 2*1000*int(unsafe.Sizeof(y3d.PVertex{})), nil, gl.DYNAMIC_STORAGE_BIT)
	format := rm.VertextManager.Formats[VPNTC]
	stride := rm.VertextManager.Strides[VPNTC]
	for i, f := range format {
		gl.VertexArrayAttribBinding(rm.linevao, uint32(i), VERTEX_ATTRIBUTE_BINDING)
		switch f.Type {
		case gl.UNSIGNED_INT, gl.UNSIGNED_BYTE, gl.UNSIGNED_SHORT:
			gl.VertexArrayAttribIFormat(rm.linevao, uint32(i), f.ComponentSize, f.Type, f.RelativeOffset)
		default:
			gl.VertexArrayAttribFormat(rm.linevao, uint32(i), f.ComponentSize, f.Type, f.Normalized, f.RelativeOffset)
		}
		gl.EnableVertexArrayAttrib(rm.linevao, uint32(i))
	}
	gl.VertexArrayVertexBuffer(rm.linevao, VERTEX_ATTRIBUTE_BINDING, rm.debugLineBuffer, 0, stride)
	gl.CreateBuffers(1, &rm.testMaterialUbo)
	gl.NamedBufferStorage(rm.testMaterialUbo, int(unsafe.Sizeof([16]float32{})), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
	m := unsafe.Slice((*float32)(unsafe.Pointer(&IdentityMaterial)), 16)
	gl.NamedBufferSubData(rm.testMaterialUbo, 0, 64, gl.Ptr(m))

	return rm
}

func (r *RenderManager) CreatePickBuffer() error {
	gl.GenFramebuffers(1, &r.pickBuffer)
	gl.BindFramebuffer(gl.FRAMEBUFFER, r.pickBuffer)
	gl.CreateTextures(gl.TEXTURE_2D, 1, &r.pickTexture)
	gl.TextureStorage2D(r.pickTexture, 1, gl.RGBA32UI,
		int32(r.ViewPort[r.Stage].Width), int32(r.ViewPort[r.Stage].Height))
	gl.TextureParameteri(r.pickTexture, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(r.pickTexture, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, r.pickTexture, 0)

	gl.CreateRenderbuffers(1, &r.pickDepth)
	gl.BindRenderbuffer(gl.RENDERBUFFER, r.pickDepth)
	gl.RenderbufferStorage(gl.RENDERBUFFER, gl.DEPTH24_STENCIL8, int32(r.ViewPort[r.Stage].Width), int32(r.ViewPort[r.Stage].Height))
	gl.BindRenderbuffer(gl.RENDERBUFFER, 0)
	gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.DEPTH_STENCIL_ATTACHMENT, gl.RENDERBUFFER, r.pickDepth)

	attachments := [3]uint32{
		gl.COLOR_ATTACHMENT0,
	}
	gl.DrawBuffers(1, &attachments[0])
	status := gl.CheckFramebufferStatus(gl.FRAMEBUFFER)
	if status != gl.FRAMEBUFFER_COMPLETE {
		return errors.New("failed to create pick buffer")
	}
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	return CheckError()
}

func (r *RenderManager) CreateGbuffer() error {
	gl.GenFramebuffers(1, &r.gBuffer)
	gl.BindFramebuffer(gl.FRAMEBUFFER, r.gBuffer)

	//position
	gl.CreateTextures(gl.TEXTURE_2D, 1, &r.gPosition)
	gl.TextureStorage2D(r.gPosition, 1, gl.RGBA16F, int32(r.ViewPort[r.Stage].Width), int32(r.ViewPort[r.Stage].Height))
	gl.TextureParameteri(r.gPosition, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(r.gPosition, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, r.gPosition, 0)

	//normals
	gl.CreateTextures(gl.TEXTURE_2D, 1, &r.gNormal)
	gl.TextureStorage2D(r.gNormal, 1, gl.RGBA16F, int32(r.ViewPort[r.Stage].Width), int32(r.ViewPort[r.Stage].Height))
	gl.TextureParameteri(r.gNormal, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(r.gNormal, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT1, gl.TEXTURE_2D, r.gNormal, 0)

	//alebo spec
	gl.CreateTextures(gl.TEXTURE_2D, 1, &r.gAlbedoSpec)
	gl.TextureStorage2D(r.gAlbedoSpec, 1, gl.RGBA16F, int32(r.ViewPort[r.Stage].Width), int32(r.ViewPort[r.Stage].Height))
	gl.TextureParameteri(r.gAlbedoSpec, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(r.gAlbedoSpec, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT2, gl.TEXTURE_2D, r.gAlbedoSpec, 0)

	//depth texture
	gl.CreateTextures(gl.TEXTURE_2D, 1, &r.gDepth)
	gl.TextureStorage2D(r.gDepth, 1, gl.DEPTH24_STENCIL8, int32(r.ViewPort[r.Stage].Width), int32(r.ViewPort[r.Stage].Height))
	gl.TextureParameteri(r.gDepth, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(r.gDepth, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.DEPTH_STENCIL_ATTACHMENT, gl.TEXTURE_2D, r.gDepth, 0)

	attachments := [3]uint32{
		gl.COLOR_ATTACHMENT0,
		gl.COLOR_ATTACHMENT1,
		gl.COLOR_ATTACHMENT2,
	}
	gl.DrawBuffers(3, &attachments[0])
	status := gl.CheckFramebufferStatus(gl.FRAMEBUFFER)
	if status != gl.FRAMEBUFFER_COMPLETE {
		return errors.New("failed to create g-buffer")
	}
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	return nil
}

func (r *RenderManager) CreateShadowBuffer() error {
	gl.GenFramebuffers(1, &r.shadowbuffer)
	gl.BindFramebuffer(gl.FRAMEBUFFER, r.shadowbuffer)

	gl.CreateTextures(gl.TEXTURE_2D, 1, &r.shadowMap)
	gl.TextureStorage2D(r.shadowMap, 1, gl.DEPTH_COMPONENT24,
		SHADOW_WIDTH, SHADOW_HEIGHT)
	gl.TextureParameteri(r.shadowMap, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TextureParameteri(r.shadowMap, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TextureParameteri(r.shadowMap, gl.TEXTURE_COMPARE_MODE, gl.COMPARE_REF_TO_TEXTURE)
	gl.TextureParameteri(r.shadowMap, gl.TEXTURE_COMPARE_FUNC, gl.LEQUAL)
	gl.TextureParameteri(r.shadowMap, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_BORDER)
	gl.TextureParameteri(r.shadowMap, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_BORDER)
	borderColor := [4]float32{1.0, 1.0, 1.0, 1.0}
	gl.TextureParameterfv(r.shadowMap, gl.TEXTURE_BORDER_COLOR, &borderColor[0])
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT,
		gl.TEXTURE_2D, r.shadowMap, 0)
	gl.DrawBuffer(gl.NONE)
	gl.ReadBuffer(gl.NONE)
	status := gl.CheckFramebufferStatus(gl.FRAMEBUFFER)
	if status != gl.FRAMEBUFFER_COMPLETE {
		return errors.New("failed to create shadow buffer")
	}
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	return nil
}

func (r *RenderManager) SetupGrid() {
	gl.CreateVertexArrays(1, &r.gridVao)
}

func (l *RenderManager) AddLight(light y3d.Light) {
	if len(l.Lights) >= MAX_LIGHTS {
		return
	}
	l.Lights = append(l.Lights, light)
}

func (r *RenderManager) GetCameraPosition(stage int) y3d.Vec3 {
	view3d := r.View3D[stage]
	tx, ty, tz := view3d[12], view3d[13], view3d[14]
	//fmt.Printf("tx: %.2f, ty: %.2f tz: %.2f\n", tx, ty, tz)
	camX := -(view3d[0]*tx + view3d[1]*ty + view3d[2]*tz)
	camY := -(view3d[4]*tx + view3d[5]*ty + view3d[6]*tz)
	camZ := -(view3d[8]*tx + view3d[9]*ty + view3d[10]*tz)
	return y3d.Vec3{
		X: camX,
		Y: camY,
		Z: camZ,
	}
}

func (r *RenderManager) LoadRenderParameters(viewPos y3d.Vec3) {
	r.RenderParams.ViewPos = viewPos
	copy(r.RenderParams.Lights[:], r.Lights)
	rp := r.RenderParams
	ptr := unsafe.Pointer(&rp)
	size := unsafe.Sizeof(RenderParameters{})
	s := unsafe.Slice((*byte)(ptr), int(size))
	gl.NamedBufferSubData(r.renderParamsSSBO, 0, int(size), gl.Ptr(s))
}

func (r *RenderManager) BindFramebufferTextures() {
	gl.BindTextureUnit(0, r.gPosition)
	gl.BindTextureUnit(1, r.gNormal)
	gl.BindTextureUnit(2, r.gAlbedoSpec)
}

func (r *RenderManager) DestroyFrameBuffer() {
	gl.DeleteFramebuffers(1, &r.gBuffer)
	gl.DeleteFramebuffers(1, &r.shadowbuffer)
	gl.DeleteFramebuffers(1, &r.pickBuffer)
	gl.DeleteTextures(1, &r.gNormal)
	gl.DeleteTextures(1, &r.gPosition)
	gl.DeleteTextures(1, &r.gAlbedoSpec)
	gl.DeleteTextures(1, &r.gDepth)
	gl.DeleteTextures(1, &r.shadowMap)
	gl.DeleteTextures(1, &r.pickTexture)
}

func (r *RenderManager) Prepare2D(width, height, near, far float32) {
	r.View2D = y3d.Identity
	r.Proj2D[0] = 2.0 / float32(width)
	r.Proj2D[5] = 2.0 / float32(height)
	r.Proj2D[10] = 1.0 / (far - near)
	r.Proj2D[11] = -near * (1.0 / (far - near))
	r.Proj2D[15] = 1.0
	//flip the y axis for 2D rendering``
	r.View2D[5] = -1.0
	r.View2D[12] = -float32(width) + float32(width)*0.5
	r.View2D[13] = float32(height) - float32(height)*0.5
	r.View2D[14] = near + 0.1
}

func (r *RenderManager) CalcViewProj() {
	var a, b *y3d.Mat4
	switch r.Mode {
	case MODE_2D:
		a = &r.Proj2D
		b = &r.View2D
	case MODE_3D_ORTHO:
		a = &r.ProjO[r.Stage]
		b = &r.View3D[r.Stage]
	case MODE_3D_PERSPECTIVE:
		a = &r.ProjP[r.Stage]
		b = &r.View3D[r.Stage]
	default:
		a = &y3d.Identity
		b = &y3d.Identity
	}
	r.ViewProj = (*a).Mul(*b)
	m := r.ViewProj
	gl.NamedBufferSubData(r.viewubo, 0, int(unsafe.Sizeof(y3d.Mat4{})),
		gl.Ptr(m[:]))
}
func (r *RenderManager) SetStage(mode int, stage int) {
	if stage < 0 || stage >= 4 {
		stage = 0
	}
	if r.Mode != mode || r.Stage != stage {
		r.Mode = mode
		r.Stage = stage
	}
	gl.Viewport(int32(r.ViewPort[stage].X),
		int32(r.ViewPort[stage].Y),
		int32(r.ViewPort[stage].Width),
		int32(r.ViewPort[stage].Height))
	r.CalcViewProj()
}

func (r *RenderManager) InitStage(stage int, viewport, orthoPort y3d.Rect, fov float32) {
	if stage < 0 || stage >= 4 {
		stage = 0
	}
	r.ViewPort[stage] = viewport
	r.Fov[stage] = fov
	r.AspectRatio[stage] = float32(viewport.Width) / float32(viewport.Height)
	r.ProjP[stage] = y3d.Perspective(fov, r.AspectRatio[stage], r.Near[stage], r.Far[stage])
	r.ProjO[stage] = y3d.Ortho(-float32(orthoPort.X),
		float32(orthoPort.Width), -float32(orthoPort.Y), float32(orthoPort.Height),
		r.Near[stage], r.Far[stage])
}

func (r *RenderManager) Transfrom3Dto2D(pos y3d.Vec3) y3d.Vec2 {
	var width, height float32
	if r.Mode == MODE_2D {
		width, height = float32(r.Width), float32(r.Height)
	} else {
		width, height = float32(r.ViewPort[r.Stage].Width), float32(r.ViewPort[r.Stage].Height)
	}
	clipX := width / 2
	clipY := height / 2

	fXp := r.ViewProj.MulVec4(y3d.Vec4{X: pos.X, Y: pos.Y, Z: pos.Z, W: 1.0})
	Winv := 1.0 / fXp.W
	fXp.X *= Winv
	fXp.Y *= Winv
	fXp.Z *= Winv
	fXp.W = 1.0
	return y3d.Vec2{
		X: (1.0 + fXp.X) * clipX,
		Y: (1.0 + fXp.Y) * clipY,
	}
}

func (r *RenderManager) DragObject(entity ywd.EntityId, pos y3d.Vec2) {
	width, height := float32(r.ViewPort[r.Stage].Width), float32(r.ViewPort[r.Stage].Height)
	ray_clip := y3d.Vec4{
		X: 1.0 - (2.0*pos.X)/width,
		Y: (2.0*pos.Y)/height - 1.0,
		Z: 1.0,
		W: 1.0,
	}
	w := r.World
	InvProj := r.ProjP[r.Stage]
	InvProj.Invert()
	ray_eye := InvProj.MulVec4(ray_clip)
	position := w.GetComponent(entity, ywd.PositionComponent).(y3d.Vec3)
	objView := r.View3D[r.Stage].MulVec3W(position)
	eye := y3d.Vec4{
		X: ray_eye.X * objView.Z,
		Y: ray_eye.Y * objView.Z,
		Z: objView.Z,
		W: 1,
	}
	we := r.InverseView3D[r.Stage].MulVec4(eye)
	w.SetComponent(entity, ywd.PositionComponent, y3d.Vec3{
		X: we.X,
		Y: we.Y,
		Z: we.Z,
	})
}

func (r *RenderManager) GetPickInfo(x, y int32) [4]uint32 {
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, r.pickBuffer)
	gl.ReadBuffer(gl.COLOR_ATTACHMENT0)
	pixels := [4]uint32{}
	flipped := int32(r.ViewPort[r.Stage].Height) - y - 1
	gl.BindBuffer(gl.PIXEL_PACK_BUFFER, 0)

	//this is a problem, the pick buffer uses too much memory, but gl.RED as a format does not work,
	//need to investigate why
	gl.ReadPixels(x, flipped, 1, 1, gl.RGBA_INTEGER, gl.UNSIGNED_INT, unsafe.Pointer(&pixels[0]))
	gl.ReadBuffer(gl.NONE)
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, 0)
	return pixels
}

func (r *RenderManager) GetPickRay(pos y3d.Vec2) y3d.Ray {
	width, height := float32(r.ViewPort[r.Stage].Width), float32(r.ViewPort[r.Stage].Height)
	ray_clip := y3d.Vec4{
		X: (2.0*pos.X)/width - 1.0,
		Y: 1.0 - (2.0*pos.Y)/height,
		Z: -1.0,
		W: 1.0,
	}
	InvProj := r.ProjP[r.Stage]
	(&InvProj).Invert()
	ray_eye := InvProj.MulVec4(ray_clip)

	view3d := r.View3D[r.Stage]
	tx, ty, tz := view3d[12], view3d[13], view3d[14]
	camX := -(view3d[0]*tx + view3d[1]*ty + view3d[2]*tz)
	camY := -(view3d[4]*tx + view3d[5]*ty + view3d[6]*tz)
	camZ := -(view3d[8]*tx + view3d[9]*ty + view3d[10]*tz)

	dirX := (view3d[0]*ray_eye.X + view3d[1]*ray_eye.Y + view3d[2]*ray_eye.Z)
	dirY := (view3d[4]*ray_eye.X + view3d[5]*ray_eye.Y + view3d[6]*ray_eye.Z)
	dirZ := (view3d[8]*ray_eye.X + view3d[9]*ray_eye.Y + view3d[10]*ray_eye.Z)

	origin := y3d.Vec3{
		X: camX,
		Y: camY,
		Z: camZ,
	}
	dir := y3d.Normalize(y3d.Vec3{
		X: dirX,
		Y: dirY,
		Z: dirZ,
	})
	return y3d.Ray{
		O: origin,
		D: dir,
	}
}

func (r *RenderManager) Destroy() {
	if r.TextureManager != nil {
		r.TextureManager.Destroy()
	}
	if r.VertextManager != nil {
		r.VertextManager.Destory()
	}
	r.DestroyFrameBuffer()
	gl.DeleteVertexArrays(1, &r.screenVao)
	gl.DeleteBuffers(1, &r.screenVbo)
	gl.DeleteBuffers(1, &r.screenVbo)
	gl.DeleteFramebuffers(1, &r.gBuffer)
	gl.DeleteTextures(1, &r.gNormal)
	gl.DeleteTextures(1, &r.gPosition)
	gl.DeleteTextures(1, &r.gAlbedoSpec)
	gl.DeleteTextures(1, &r.gDepth)
	gl.DeleteBuffers(1, &r.viewubo)
	gl.DeleteBuffers(1, &r.renderParamsSSBO)
	gl.DeleteVertexArrays(1, &r.linevao)
	gl.DeleteBuffers(1, &r.debugLineBuffer)
	gl.DeleteTextures(1, &r.pickTexture)
	gl.DeleteTextures(1, &r.pickDepth)
	gl.DeleteFramebuffers(1, &r.pickBuffer)
	sdl.GLDeleteContext(r.Context)
}

func (r *RenderManager) Clear() {
	gl.ClearColor(r.ClearColor.X, r.ClearColor.Y, r.ClearColor.Z, r.ClearColor.W)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT | gl.STENCIL_BUFFER_BIT)
}

func (r *RenderManager) SetClearColor(color y3d.Vec4) {
	r.ClearColor = color
	gl.ClearColor(r.ClearColor.X, r.ClearColor.Y, r.ClearColor.Z, r.ClearColor.W)
}

func (r *RenderManager) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Major version: %d\n", r.MajorVersion)
	fmt.Fprintf(&b, "Pixel depth: %d\n", r.PixelDepth)
	fmt.Fprintf(&b, "Doubled buffer: %v\n", r.DoubleBuffer)
	fmt.Fprintf(&b, "Height: %d\n", r.Height)
	fmt.Fprintf(&b, "Width:  %d\n", r.Width)
	fmt.Fprintf(&b, "Far: %.2f\n", r.Far)
	fmt.Fprintf(&b, "Near: %.2f\n", r.Near)
	fmt.Fprintf(&b, "FOV: %.2f\n", r.Fov)

	return b.String()
}

func (r *RenderManager) CreateDefaultShader() {
	s, err := r.ShaderManager.Add("default",
		[]string{genVertex, blingPhongFragment},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.ActiveProgram = s
	p, err := r.ShaderManager.Add("shadow",
		[]string{shadowVertexShader, shadowFragmentShader},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.shadowProgram = p
	g, err := r.ShaderManager.Add("grid", []string{gridVertexShader, gridFragmentShader},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.gridProgram = g
	f, err := r.ShaderManager.Add("bounding-box", []string{boundingBoxVert, boundingBoxFrag},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.boundingboxprogram = f
	l, err := r.ShaderManager.Add("lines", []string{linevert, linefrag},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.lineprogram = l
	p, err = r.ShaderManager.Add("pick", []string{pickVert, pickFrag},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.pickProgram = p
	s, err = r.ShaderManager.Add("screen", []string{screenquadVertex, screenquadShadowFrag},
		[]uint32{gl.VERTEX_SHADER, gl.FRAGMENT_SHADER})
	if err != nil {
		panic(err)
	}
	r.screenprogram = s
}

func (r *RenderManager) SetViewMat(m y3d.Mat4, stage int) {
	r.View3D[stage] = m
	m.Invert()
	r.InverseView3D[stage] = m
}

func (r *RenderManager) ShadowPhase() {
	r.CreateLightViewForShadow()
	r.SetStage(MODE_3D_ORTHO, SHADOW_STAGE)
	gl.BindFramebuffer(gl.FRAMEBUFFER, r.shadowbuffer)
	gl.Clear(gl.DEPTH_BUFFER_BIT)
	r.LoadRenderParameters(r.GetCameraPosition(SHADOW_STAGE))
	gl.BindBufferBase(gl.UNIFORM_BUFFER, VIEW_PROJ_BINDING, r.viewubo)
	gl.UseProgram(r.shadowProgram)
	gl.Enable(gl.CULL_FACE)
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)
	gl.Enable(gl.POLYGON_OFFSET_FILL)
	gl.Disable(gl.BLEND)
	gl.PolygonOffset(1.0, 1.0)
	gl.CullFace(gl.FRONT)
	entities := r.World.Query(
		ywd.RenderableComponent,
		ywd.BoundingBoxComponent)
	r.RenderEntities(true, entities)
	err := r.VertextManager.ForceRenderAll()
	if err != nil {
		log.Println(err)
	}
	//gl.Disable(gl.CULL_FACE)
	r.RenderParams.shadowMatrix = r.ViewProj
	//fmt.Println(r.RenderParams.shadowMatrix)
}

func (r *RenderManager) RenderShadowMap() {
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT | gl.STENCIL_BUFFER_BIT)
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)
	gl.Enable(gl.CULL_FACE)
	gl.CullFace(gl.BACK)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.BindTextureUnit(0, r.shadowMap)
	gl.UseProgram(r.screenprogram)
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
}

func (r *RenderManager) GetConnersOfView() []y3d.Vec3 {
	near := r.Near[DEFAULT_STAGE]
	far := r.Far[DEFAULT_STAGE]
	fov := r.Fov[DEFAULT_STAGE]
	aspect := r.AspectRatio[DEFAULT_STAGE]

	tanHalf := float32(math.Tan(float64(fov / 2)))

	yTop := near * tanHalf
	yBottom := -yTop
	xTop := yTop * aspect
	xBottom := -xTop
	fyTop := far * tanHalf
	fyBottom := -fyTop
	fxTop := fyTop * aspect
	fxBottom := -fxTop

	return []y3d.Vec3{
		{X: xBottom, Y: yBottom, Z: -near},
		{X: xTop, Y: yBottom, Z: -near},
		{X: xTop, Y: yTop, Z: -near},
		{X: xBottom, Y: yTop, Z: -near},
		{X: fxBottom, Y: fyBottom, Z: -far},
		{X: fxTop, Y: fyBottom, Z: -far},
		{X: fxTop, Y: fyTop, Z: -far},
		{X: fxBottom, Y: fyTop, Z: -far},
	}
}

func (r *RenderManager) EntitiesRenderPhase() {
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	r.SetStage(MODE_3D_PERSPECTIVE, DEFAULT_STAGE)
	pos := r.GetCameraPosition(DEFAULT_STAGE)
	//fmt.Println(pos)
	r.LoadRenderParameters(pos)
	gl.BindBufferBase(gl.UNIFORM_BUFFER, VIEW_PROJ_BINDING, r.viewubo)
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, RENDER_PARAMS_BINDING, r.renderParamsSSBO)
	gl.BindBufferBase(gl.UNIFORM_BUFFER, MATERIAL_UBO_BINDING, r.testMaterialUbo)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT | gl.STENCIL_BUFFER_BIT)

	//render grid
	r.RenderGrid()

	gl.UseProgram(r.ActiveProgram)
	gl.BindTextureUnit(0, r.shadowMap)
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)
	gl.Enable(gl.CULL_FACE)
	gl.CullFace(gl.BACK)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.Enable(gl.FRAMEBUFFER_SRGB)
	r.Render()
	gl.Disable(gl.FRAMEBUFFER_SRGB)
}

func (r *RenderManager) Draw() {
	//gl.FrontFace(gl.CW)
	r.GetLightsFromWorld()
	r.ShadowPhase()
	if r.ShowShadowMap {
		r.RenderShadowMap()
	} else {
		if r.EnablePicking {
			r.PickPhase()
		}
		r.EntitiesRenderPhase()
	}
	r.Window.GLSwap()
}

func (r *RenderManager) PickPhase() {
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, r.pickBuffer)
	r.SetStage(MODE_3D_PERSPECTIVE, DEFAULT_STAGE)
	r.LoadRenderParameters(r.GetCameraPosition(DEFAULT_STAGE))
	gl.BindBufferBase(gl.UNIFORM_BUFFER, VIEW_PROJ_BINDING, r.viewubo)
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, RENDER_PARAMS_BINDING, r.renderParamsSSBO)
	zero := [4]uint32{}
	gl.ClearBufferuiv(gl.COLOR, 0, &zero[0])
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT | gl.STENCIL_BUFFER_BIT)

	gl.UseProgram(r.pickProgram)
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)
	gl.Disable(gl.CULL_FACE)
	gl.Disable(gl.BLEND)
	//gl.CullFace(gl.FRONT)
	entities := r.World.Query(
		ywd.RenderableComponent,
		ywd.BoundingBoxComponent)
	r.RenderEntities(true, entities)
	err := r.VertextManager.ForceRenderAll()
	if err != nil {
		log.Println(err)
	}
}

// hmmm
func (r *RenderManager) Render() {
	entities := r.World.Query(
		ywd.RenderableComponent,
		ywd.BoundingBoxComponent)
	r.RenderEntities(true, entities)
	err := r.VertextManager.ForceRenderAll()
	if err != nil {
		log.Println(err)
	}
	r.HighlightPickedEntity()

	if r.DrawBoundingTree {
		r.RenderBoundingTree()
	}
	if r.DrawDebugLines {
		r.RenderLines()
	}
	if r.RootUI != nil {
		yui.Layout(r.RootUI)
		p := r.Proj2D.Mul(r.View2D)
		yui.Draw(r.RootUI, p)
	}
	gl.Flush()
}

func (r *RenderManager) RenderGrid() {
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)
	gl.Disable(gl.CULL_FACE)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.UseProgram(r.gridProgram)
	gl.BindVertexArray(r.gridVao)
	camPos := r.GetCameraPosition(DEFAULT_STAGE)
	cp := unsafe.Slice((*float32)(unsafe.Pointer(&camPos)), 3)
	gl.Uniform3fv(2, 1, &cp[0])
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
}

func (r *RenderManager) RenderLines() {
	gl.BindVertexArray(r.linevao)
	gl.UseProgram(r.lineprogram)
	gl.Disable(gl.DEPTH_TEST)
	gl.Disable(gl.BLEND)
	gl.DrawArrays(gl.LINES, 0, int32(2*r.lineCount))
	r.lineCount = 0
}

func (r *RenderManager) DrawGizmo(pos y3d.Vec3, orientation y3d.Quaternion,
	radius float32) {
	c := pos
	mR := orientation.RotMat()
	Right := y3d.Vec3{
		X: mR[0],
		Y: mR[1],
		Z: mR[2],
	}
	Up := y3d.Vec3{
		X: mR[3],
		Y: mR[4],
		Z: mR[5],
	}
	Dir := y3d.Vec3{
		X: mR[6],
		Y: mR[7],
		Z: mR[8],
	}
	r.AddLine(
		[2]y3d.PVertex{
			{
				Pos:   c,
				Color: y3d.Vec4{X: 1.0, Y: 0.0, Z: 0.0, W: 1.0},
			},
			{
				Pos:   y3d.Add(c, y3d.Smul(Right, radius)),
				Color: y3d.Vec4{X: 1.0, Y: 0.0, Z: 0.0, W: 1.0},
			},
		},
	)
	r.AddLine(
		[2]y3d.PVertex{
			{
				Pos:   c,
				Color: y3d.Vec4{X: 0.0, Y: 1.0, Z: 0.0, W: 1.0},
			},
			{
				Pos:   y3d.Add(c, y3d.Smul(Up, radius)),
				Color: y3d.Vec4{X: 0.0, Y: 1.0, Z: 0.0, W: 1.0},
			},
		},
	)
	r.AddLine(
		[2]y3d.PVertex{
			{
				Pos:   c,
				Color: y3d.Vec4{X: 0.0, Y: 0.0, Z: 1.0, W: 1.0},
			},
			{
				Pos:   y3d.Add(c, y3d.Smul(Dir, radius)),
				Color: y3d.Vec4{X: 0.0, Y: 0.0, Z: 1.0, W: 1.0},
			},
		},
	)
}

func (r *RenderManager) AddLine(line [2]y3d.PVertex) error {
	//line should be in world space already
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(&line[0])), 2*int(unsafe.Sizeof(y3d.PVertex{})))
	gl.NamedBufferSubData(r.debugLineBuffer, (2*r.lineCount)*int(unsafe.Sizeof(y3d.PVertex{})),
		2*int(unsafe.Sizeof(y3d.PVertex{})), gl.Ptr(bytes))
	r.lineCount++
	return CheckError()
}

func (r *RenderManager) CopyDepthToDefault() {
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, r.gBuffer)
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, 0)
	gl.BlitFramebuffer(
		0, 0,
		int32(r.ViewPort[r.Stage].Width),
		int32(r.ViewPort[r.Stage].Height),
		0, 0,
		int32(r.ViewPort[r.Stage].Width),
		int32(r.ViewPort[r.Stage].Height),
		gl.DEPTH_BUFFER_BIT,
		gl.NEAREST,
	)
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
}

func (r *RenderManager) Resize() {
	fbW, fbH := r.Window.GLGetDrawableSize()
	r.InitStage(DEFAULT_STAGE, y3d.Rect{
		X:      0,
		Y:      0,
		Height: int(fbH),
		Width:  int(fbW),
	},
		y3d.Rect{
			X:      10,
			Width:  10,
			Y:      10,
			Height: 10,
		},
		float32(y3d.ToRadians(45)),
	)
	r.Width = int(fbW)
	r.Height = int(fbH)
	r.Prepare2D(float32(fbW), float32(fbH), 0.1, 1000.0)
	gl.DeleteFramebuffers(1, &r.pickBuffer)
	gl.DeleteTextures(1, &r.pickTexture)
	gl.DeleteRenderbuffers(1, &r.pickDepth)
	r.CreatePickBuffer()

}

// might move from here
func (r *RenderManager) HighlightPickedEntity() {
	if r.PickedEntity == ywd.NullEntity {
		return
	}

	e := r.PickedEntity
	w := r.World
	position := w.GetComponent(e, ywd.PositionComponent).(y3d.Vec3)
	orientation := w.GetComponent(e, ywd.OrientationComponent).(y3d.Quaternion)
	box := r.World.GetComponent(e, ywd.BoundingBoxComponent).(yphy.Box)
	r.DrawGizmo(position, orientation, box.World.GetHalfSize().X)

	if r.DrawBoundingBoxes {
		matrix := box.RenderBoxMatrix()
		matrixBytes := unsafe.Slice((*byte)(unsafe.Pointer(&matrix)), 64)
		gl.NamedBufferSubData(r.boundingboxssbo, 0, 64, gl.Ptr(matrixBytes))
		gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 0, r.boundingboxssbo)
		c := [4]float32{0.0, 0.0, 1.0, 1.0}
		//SET UP RENDER STATE
		gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)
		gl.UseProgram(r.boundingboxprogram)
		gl.Uniform4fv(0, 1, &c[0])
		gl.DrawArraysInstanced(gl.TRIANGLES, 0, 36, 1)
		gl.PolygonMode(gl.FRONT_AND_BACK, gl.FILL)
	}
}

func (r *RenderManager) RenderBoundingBoxes() {
	if r.World == nil {
		return
	}
	entities := r.World.Query(ywd.BoundingBoxComponent)
	var total int
	for i, e := range entities {
		box := r.World.GetComponent(e, ywd.BoundingBoxComponent).(yphy.Box)
		matrix := box.RenderBoxMatrix()
		matrixBytes := unsafe.Slice((*byte)(unsafe.Pointer(&matrix)), 64)
		if total+len(matrixBytes) >= r.boundingboxssbocap {
			blockSize := r.boundingboxssbocap * 2
			var s uint32
			gl.CreateBuffers(1, &s)
			gl.NamedBufferStorage(s, int(blockSize), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
			gl.NamedCopyBufferSubDataEXT(r.boundingboxssbo, s, 0, 0, int(blockSize))
			gl.DeleteBuffers(1, &r.boundingboxssbo)
			r.boundingboxssbo = s
			r.boundingboxssbocap = blockSize
			err := CheckError()
			if err != nil {
				panic(err)
			}
		}
		gl.NamedBufferSubData(r.boundingboxssbo, i*64, 64, gl.Ptr(matrixBytes))
		total += len(matrixBytes)
	}

	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 0, r.boundingboxssbo)

	c := [4]float32{1.0, 0.0, 0.0, 1.0}

	//SET UP RENDER STATE
	gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)
	gl.UseProgram(r.boundingboxprogram)
	gl.Uniform4fv(0, 1, &c[0])
	gl.DrawArraysInstanced(gl.TRIANGLES, 0, 36, int32(len(entities)))
	gl.PolygonMode(gl.FRONT_AND_BACK, gl.FILL)
}
func (r *RenderManager) RenderBoundingTree() {
	if r.World == nil {
		return
	}
	matrix := make([]y3d.Mat4, 0, 1000)
	r.BoundingTree.Traverse(&matrix)
	if len(matrix) == 0 {
		return //no bounds to draw
	}
	matrixBytes := unsafe.Slice((*byte)(unsafe.Pointer(reflect.ValueOf(matrix).Index(0).UnsafeAddr())),
		int(unsafe.Sizeof(y3d.Mat4{}))*len(matrix))
	if len(matrixBytes) >= r.boundingboxssbocap {
		blockSize := r.boundingboxssbocap * 2
		var s uint32
		gl.CreateBuffers(1, &s)
		gl.NamedBufferStorage(s, int(blockSize), nil, gl.DYNAMIC_STORAGE_BIT|gl.MAP_WRITE_BIT)
		gl.NamedCopyBufferSubDataEXT(r.boundingboxssbo, s, 0, 0, int(blockSize))
		gl.DeleteBuffers(1, &r.boundingboxssbo)
		r.boundingboxssbo = s
		r.boundingboxssbocap = blockSize
		err := CheckError()
		if err != nil {
			panic(err)
		}
	}
	gl.NamedBufferSubData(r.boundingboxssbo, 0, len(matrixBytes), gl.Ptr(matrixBytes))
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 0, r.boundingboxssbo)

	c := [4]float32{0.0, 1.0, 0.0, 1.0}

	//SET UP RENDER STATE
	gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)
	gl.UseProgram(r.boundingboxprogram)
	gl.Uniform4fv(0, 1, &c[0])
	gl.DrawArraysInstanced(gl.TRIANGLES, 0, 36, int32(len(matrix)))
	gl.PolygonMode(gl.FRONT_AND_BACK, gl.FILL)
}

func (r *RenderManager) SortIntoPipelines(entites []ywd.EntityId) {
	for _, e := range entites {
		pipelineType := r.World.GetComponent(e, ywd.PipelineComponent).(PipelineType)
		pipeline, ok := r.Pipelines[pipelineType]
		if ok && pipeline.DrawFunc != nil {
			pipeline.Entites = append(pipeline.Entites, e)
		}
	}
}

func (r *RenderManager) DrawPipelines() {
	entities := r.World.Query(
		ywd.RenderableComponent,
		ywd.BoundingBoxComponent,
		ywd.PipelineComponent)
	r.SortIntoPipelines(entities)
	for _, p := range r.Pipelines {
		if p.DrawFunc != nil {
			p.DrawFunc(r, p, p.Entites)
			p.Entites = p.Entites[:0]
		}
	}
}

func (r *RenderManager) GetFrustumPlanes() []y3d.Vec4 {
	vpt := r.ViewProj
	vpt.Transpose()
	vs := unsafe.Slice((*y3d.Vec4)(unsafe.Pointer(&vpt[0])), 4)
	ret := make([]y3d.Vec4, 6)
	ret[0] = y3d.AddV4(vs[3], vs[0]) //left
	ret[1] = y3d.SubV4(vs[3], vs[0]) //right
	ret[2] = y3d.AddV4(vs[3], vs[1]) //bottom
	ret[3] = y3d.SubV4(vs[3], vs[1]) //top
	ret[4] = y3d.AddV4(vs[3], vs[2]) //near
	ret[5] = y3d.SubV4(vs[3], vs[2]) //far

	return ret
}

func (r *RenderManager) CreateLightViewForShadow() {
	if len(r.Lights) == 0 {
		r.View3D[SHADOW_STAGE] = y3d.Identity
		return
	}
	l := r.Lights[0] //for now just the 0 index
	r.View3D[SHADOW_STAGE] = y3d.LookAt(y3d.Vec3{
		X: l.Pos.X,
		Y: l.Pos.Y,
		Z: l.Pos.Z}, y3d.Vec3{Z: 0}, y3d.UNIT_Y)
}

func (r *RenderManager) GetLightsFromWorld() {
	lights := r.World.Query(ywd.LightComponent)
	r.Lights = r.Lights[:0] //clear the buffer
	for _, e := range lights {
		light := r.World.GetComponent(e, ywd.LightComponent).(y3d.Light)
		r.AddLight(light)
	}
}

func (r *RenderManager) RenderEntities(cull bool, entities []ywd.EntityId) {
	if r.World == nil {
		return
	}
	vm := r.VertextManager
	planes := r.GetFrustumPlanes()
	mats := make([]y3d.Mat4, 0, 1000)
	rs := make([]PerObjectRenderState, 0, 1000)
	tags := make([]uint32, 0, 1000)
	for _, e := range entities {
		renderable := r.World.GetComponent(e, ywd.RenderableComponent).(Renderable)
		v, err := vm.GetCache(renderable.VertexType, renderable.VertexCacheId)
		if err != nil {
			continue //no cache for this entity
		}
		v.ShadowMap = r.shadowMap //adds the shadow map to cache at binding point 15
		if r.World.HasComponent(e, ywd.InstanceComponent) {
			instances := r.World.GetComponent(e, ywd.InstanceComponent).([]ywd.EntityId)
			for _, ie := range instances {
				//works but I do not like it at all,
				//this is very slow not correct
				if !r.World.IsEntity(ie) {
					//entity has been removed
					continue
				}
				box := r.World.GetComponent(ie, ywd.BoundingBoxComponent).(yphy.Box)
				if cull && !box.IsVisiable(planes) {
					continue
				}
				if r.World.HasComponent(ie, ywd.SkeletonComponent) {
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
					pbrs := r.World.GetComponent(ie, ywd.PbrMaterialComponent).([]PbrMaterial)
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
			r.World.SetComponent(e, ywd.InstanceComponent, instances)
		} else {
			box := r.World.GetComponent(e, ywd.BoundingBoxComponent).(yphy.Box)
			if cull && !box.IsVisiable(planes) {
				continue
			}
			transform := r.World.GetComponent(e, ywd.TransformComponent).(y3d.Transform)
			v.AddInstances(&renderable.DrawCmd)
			v.AddMatrix(int(renderable.DrawCmd.BaseInstance), transform.World) //this needs to be world
			if r.World.HasComponent(e, ywd.SkeletonComponent) {
				s := r.World.GetComponent(e, ywd.SkeletonComponent).(*Skeleton)
				idx, err := v.AddSkeleton(s)
				if err != nil {
					panic(err)
				}
				renderable.RenderParams.BaseJointIdx = uint32(idx)
				renderable.RenderParams.SetFlag(FLAG_ANIMATED)
			}
			if r.World.HasComponent(e, ywd.PbrMaterialComponent) {
				//if we have textures for materials bound to this entity
				//TODO: add a layer of indirection so that the textures can have a single source of truth
				nrs := renderable.RenderParams
				pbrs := r.World.GetComponent(e, ywd.PbrMaterialComponent).([]PbrMaterial)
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
				if r.World.HasComponent(e, ywd.PbrMaterialDataComponent) {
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
