package ygame

import (
	"runtime"
	"time"
	"yam/ycore"
	"yam/yphy"

	"github.com/veandco/go-sdl2/sdl"
)

var (
	MS_PER_FRAME = 16 * time.Millisecond
)

func init() {
	runtime.LockOSThread()
}

type Engine struct {
	App           Application
	RenderManager *ycore.RenderManager
	InputManager  *ycore.InputManager
	AudioManager  *ycore.AudioManager
	NetManager    *ycore.NetManager
	ContactQueue  *yphy.ContactQueue
	BVH           *yphy.BVHTreee
	ForceRegistry *yphy.ForceRegistry
	Window        *sdl.Window
	Level         *Level //should this be here
	Editor        *ycore.Editor
}

var gEngine *Engine

func NewEngine(title string, width, height int32) (*Engine, error) {
	if err := sdl.Init(sdl.INIT_EVERYTHING); err != nil {
		return nil, err
	}
	sdl.GLSetAttribute(sdl.GL_MULTISAMPLEBUFFERS, 1) // enable multisampling
	sdl.GLSetAttribute(sdl.GL_MULTISAMPLESAMPLES, 4) // 4x MSAA (2, 4, 8, 16)
	sdl.GLSetAttribute(sdl.GL_CONTEXT_MAJOR_VERSION, 4)
	sdl.GLSetAttribute(sdl.GL_CONTEXT_MINOR_VERSION, 3)
	sdl.GLSetAttribute(sdl.GL_CONTEXT_PROFILE_MASK, sdl.GL_CONTEXT_PROFILE_CORE)
	sdl.GLSetAttribute(sdl.GL_DOUBLEBUFFER, 1)
	sdl.GLSetAttribute(sdl.GL_DEPTH_SIZE, 24)
	sdl.GLSetSwapInterval(1)
	window, err := sdl.CreateWindow(title, sdl.WINDOWPOS_UNDEFINED, sdl.WINDOWPOS_UNDEFINED, width, height,
		sdl.WINDOW_OPENGL|sdl.WINDOW_RESIZABLE|sdl.WINDOW_ALLOW_HIGHDPI|sdl.WINDOW_SHOWN)
	if err != nil {
		return nil, err
	}

	window.SetResizable(true)

	gEngine = &Engine{}
	gEngine.RenderManager = ycore.NewRenderManager(window, int(width), int(height))
	gEngine.InputManager = ycore.NewInputManager(window, int(width), int(height))
	gEngine.AudioManager = ycore.NewAudioManager()
	gEngine.Level = NewLevel()
	gEngine.RenderManager.World = gEngine.Level.World // this might be an issue
	gEngine.RenderManager.BoundingTree = yphy.NewOctree(gEngine.Level.World)
	gEngine.ContactQueue = yphy.NewContactQueue(gEngine.RenderManager.World)
	gEngine.ForceRegistry = yphy.NewForceRegistry()
	gEngine.Editor = ycore.NewEditor(window)
	gEngine.InputManager.Editor = gEngine.Editor
	bt := make(yphy.BVHTreee, 0, 1000)
	gEngine.RenderManager.BvhTree = &bt
	gEngine.RenderManager.Window = window
	return gEngine, nil
}

func GetEngine() *Engine {
	return gEngine
}

func (g *Engine) SetApplication(app Application) {
	g.App = app
	g.App.Startup(g)
}

func (g *Engine) Update(dt float64) {
	if g.InputManager.IsResized {
		g.RenderManager.Resize()
		g.InputManager.IsResized = false
	}
	if g.App != nil {
		g.App.Update(dt)
	}
	g.ForceRegistry.Update(g.RenderManager.World, float32(dt))
	yphy.IntegrateParticles(g.RenderManager.World, float32(dt))
	yphy.IntegrateRigidBodies(g.RenderManager.World, float32(dt))
	ycore.UpdateMovement(g.RenderManager.World, float32(dt))
	//	ycore.UpdateGS(g.RenderManager.World) //this should replace UpdateTransform
	ycore.UpdateTranform(g.RenderManager.World)
	ycore.UpdateColliders(g.RenderManager.World)
	ycore.UpdateAnimation(g.RenderManager.World, float32(dt))

	//remove the bounding tree from renderer
	//g.RenderManager.BoundingTree.BuildTree()
	//g.RenderManager.BoundingTree.GenerateContacts(g.ContactQueue)
	ycore.GetContacts(g.ContactQueue, g.RenderManager.BvhTree, g.RenderManager.World)
	ycore.UpdateBVH(g.RenderManager.World, g.RenderManager.BvhTree)
	ycore.RemoveFromWorld(g.RenderManager.World)
	g.ContactQueue.ResolveContacts(float32(dt))
	//*g.RenderManager.BvhTree = (*g.RenderManager.BvhTree)[:0] //is this sensible ?
}

func (g *Engine) Draw() {
	g.RenderManager.Draw()
	g.Editor.Render()
	g.RenderManager.Window.GLSwap()
}

func (g *Engine) Run() {
	defer g.Quit()
	last := time.Now()
	for g.InputManager.ProcessInput() {

		now := time.Now()
		dt := float32(now.Sub(last).Seconds())
		if dt <= 0 {
			dt = 1.0 / 60.0
		}
		last = now
		g.Update(float64(dt))
		g.Draw()
	}
}

func (g *Engine) Quit() {
	if g.App != nil {
		g.App.Shutdown()
	}
	g.RenderManager.Destroy()
	g.Editor.Destroy()
	sdl.Quit()
}
