package ywd

import (
	"encoding/gob"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"sync"
	"yam/y3d"
)

const (
	NullEntity EntityId = 0
)

const (
	MAX_ENTITES    = 100000
	MAX_COMPONENTS = 1000
)

var (
	ErrorNoComponentInArchType = errors.New("no component in archtype")
)

type RootTag byte

var (
	RootValue RootTag = 0x44
)

const (
	TransformComponent ComponentId = iota
	BoundingVolumeComponent
	RenderableComponent
	SkeletonComponent
	HierarchyComponent
	FlagComponent
	AnimationComponent
	InstanceComponent
	ScaleComponent
	PbrMaterialComponent
	PbrMaterialDataComponent
	PipelineComponent
	AnodeComponent
	LightComponent
	TriggerComponent
	PositionComponent
	OrientationComponent
	VelocityComponent
	AngularVelocityComponent
	AccelerationComponent
	AngularAccelerationComponent
	InverseMassComponent
	ForceComponent
	MoveComponent
	ColliderComponent
	InstanceOfComponent
	InertiaTensorComponent
	TorqueComponent
	RootComponent
	SleepStateComponent
	LastFrameAccelerationComponent
)

func GenerateRandomId() int {
	return rand.Intn(math.MaxInt-1) + 1 //never generates 0
}

type ArchetypeId uint64
type ComponentId uint64
type EntityId uint32
type Component any

// might replace with an actual B-tree so that data can be streamed in and out of a file
// implement a journal system that save data that is written
// one queue writes and reads
type Storage[T any] struct {
	Store []T
}

type archetypeKey []ComponentId

func newArchetypeKey(ids []ComponentId) archetypeKey {
	key := make(archetypeKey, len(ids))
	copy(key, ids)
	slices.Sort(key)
	return key
}

func (k archetypeKey) String() string {
	return fmt.Sprintf("%v", []ComponentId(k))
}

func (k archetypeKey) contains(id ComponentId) bool {
	return slices.Contains(k, id)
}

func (k archetypeKey) containsAll(ids []ComponentId) bool {
	for _, id := range ids {
		if !k.contains(id) {
			return false
		}
	}
	return true
}

type Archetype struct {
	id            ArchetypeId
	key           archetypeKey
	entities      []EntityId
	storageBuffer map[ComponentId]any //contain all the storage
}

func newArchetype(id ArchetypeId, key archetypeKey) *Archetype {
	return &Archetype{
		id:            id,
		key:           key,
		entities:      make([]EntityId, 0, MAX_ENTITES),
		storageBuffer: make(map[ComponentId]any),
	}

}

// storage methods
func appendToStorage[T any](data T, comp ComponentId, a *Archetype) {
	str, ok := a.storageBuffer[comp]
	if !ok {
		a.storageBuffer[comp] = &Storage[T]{
			Store: make([]T, 0, MAX_COMPONENTS),
		}
		str = a.storageBuffer[comp]
	}
	store := reflect.ValueOf(str).Elem()
	slc := store.Field(0)
	slc.Set(reflect.Append(slc, reflect.ValueOf(data)))
}

func DumpStorage(a *Archetype) {
	for _, s := range a.storageBuffer {
		fmt.Println(s)
	}
}

func getStorageLen(comp ComponentId, a *Archetype) int {
	store := reflect.ValueOf(a.storageBuffer[comp]).Elem()
	slc := store.Field(0)
	return slc.Len()
}

func gatherComponentsFromStorage(a *Archetype, row int) map[ComponentId]Component {
	comps := make(map[ComponentId]Component)
	for cid := range a.storageBuffer {
		store := reflect.ValueOf(a.storageBuffer[cid]).Elem()
		slc := store.Field(0)
		comps[cid] = slc.Index(row).Interface()
	}
	return comps
}

func (a *Archetype) addEntity(entity EntityId, comps map[ComponentId]Component) int {
	row := len(a.entities)
	a.entities = append(a.entities, entity)
	for cid, comp := range comps {
		appendToStorage(comp, cid, a)
	}
	return row
}

func (a *Archetype) removeEntity(row int) (swappedEntity EntityId, wasSwapped bool) {
	last := len(a.entities) - 1
	if row != last {
		a.entities[row] = a.entities[last]
		for _, cid := range a.key {
			str, ok := a.storageBuffer[cid]
			if !ok {
				return
			}
			store := reflect.ValueOf(str).Elem()
			slc := store.Field(0)
			slc.Index(row).Set(slc.Index(last))
		}
		swappedEntity = a.entities[row]
		wasSwapped = true
	}
	a.entities = a.entities[:last]
	for _, cid := range a.key {
		str, ok := a.storageBuffer[cid]
		if !ok {
			return
		}
		store := reflect.ValueOf(str).Elem()
		slc := store.Field(0)
		slc.Set(slc.Slice(0, last))
	}
	return
}

func (a *Archetype) getComponent(row int, cid ComponentId) Component {
	store := reflect.ValueOf(a.storageBuffer[cid]).Elem()
	slc := store.Field(0)
	if row >= slc.Len() {
		panic("trying to access beyond index for storage")
	}
	return slc.Index(row).Interface()
}

func (a *Archetype) setComponent(row int, cid ComponentId, comp Component) {
	str, ok := a.storageBuffer[cid]
	if !ok {
		log.Panicf("no component: %d", cid)
	}
	store := reflect.ValueOf(str).Elem()
	slc := store.Field(0)
	slc.Index(row).Set(reflect.ValueOf(comp))
}

type entityRecord struct {
	archetype *Archetype
	row       int
}
type Hierarchy struct {
	Children []EntityId
	Parent   EntityId
}
type World struct {
	mu                 sync.RWMutex
	entities           map[EntityId]*entityRecord
	archetypes         map[string]*Archetype
	SceneRootHierarchy Hierarchy
	SceneRoot          EntityId
	Gravity            y3d.Vec3
}

func NewWorld() *World {
	w := &World{
		entities:   make(map[EntityId]*entityRecord),
		archetypes: make(map[string]*Archetype),
		Gravity: y3d.Vec3{
			X: 0.0,
			Y: -1.0,
			Z: 0.0,
		},
	}
	return w
}

func (w *World) NewEntity() EntityId {
	w.mu.Lock()
	defer w.mu.Unlock()

	id := EntityId(GenerateRandomId())
	w.entities[id] = nil
	return id
}
func (w *World) IsEntity(e EntityId) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if e == NullEntity {
		return false
	}
	_, s := w.entities[e]
	return s
}
func (w *World) DestroyEntity(entity EntityId) {
	w.mu.Lock()
	defer w.mu.Unlock()

	record, ok := w.entities[entity]
	if !ok || record == nil {
		return
	}

	swapped, wasSwapped := record.archetype.removeEntity(record.row)
	if wasSwapped {
		w.entities[swapped].row = record.row
	}
	delete(w.entities, entity)
}

func (w *World) gatherComponents(record *entityRecord) map[ComponentId]Component {
	return gatherComponentsFromStorage(record.archetype, record.row)
}

func (w *World) getOrCreateArchetype(key archetypeKey) *Archetype {
	k := key.String()
	if arch, ok := w.archetypes[k]; ok {
		return arch
	}
	arch := newArchetype(ArchetypeId(GenerateRandomId()), key)
	w.archetypes[k] = arch
	return arch
}

func (w *World) AddComponent(entity EntityId, cid ComponentId, comp Component) {
	w.mu.Lock()
	defer w.mu.Unlock()

	record, ok := w.entities[entity]
	if !ok {
		return //no entity
	}
	var currentComps map[ComponentId]Component
	var newKey archetypeKey

	if record == nil {
		currentComps = map[ComponentId]Component{cid: comp}
		newKey = newArchetypeKey([]ComponentId{cid})
	} else {
		currentComps = w.gatherComponents(record)
		currentComps[cid] = comp

		ids := make([]ComponentId, 0, len(currentComps))
		for id := range currentComps {
			ids = append(ids, id)
		}
		newKey = newArchetypeKey(ids)
		swapped, wasSwapped := record.archetype.removeEntity(record.row)
		if wasSwapped {
			w.entities[swapped].row = record.row
		}
	}
	arch := w.getOrCreateArchetype(newKey)
	row := arch.addEntity(entity, currentComps)
	w.entities[entity] = &entityRecord{archetype: arch, row: row}
}

func (w *World) HasComponent(entity EntityId, cid ...ComponentId) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	record, ok := w.entities[entity]
	if !ok || record == nil || record.archetype == nil {
		return false
	}

	return record.archetype.key.containsAll(cid)
}

func (w *World) Gather(entity EntityId, cids ...ComponentId) map[ComponentId]Component {
	w.mu.Lock()
	defer w.mu.Unlock()

	record := w.entities[entity]
	if record == nil {
		return nil
	}
	a := record.archetype
	row := record.row
	comps := make(map[ComponentId]Component)
	for _, cid := range cids {
		store := reflect.ValueOf(a.storageBuffer[cid]).Elem()
		slc := store.Field(0)
		comps[cid] = slc.Index(row).Interface()
	}
	return comps
}

func (w *World) MakeCopy(entity EntityId) EntityId {
	w.mu.Lock()
	defer w.mu.Unlock()

	record := w.entities[entity]
	if record == nil {
		return NullEntity
	}
	i := EntityId(GenerateRandomId())
	currentComps := w.gatherComponents(record)
	ids := make([]ComponentId, 0, len(currentComps))
	for id, c := range currentComps {
		currentComps[id] = DeepCopy(c)
		ids = append(ids, id)
		if id == InstanceOfComponent {
			//this is an instance of an object
			ie := c.(EntityId)
			r := w.entities[ie]
			if r != nil {
				store := reflect.ValueOf(r.archetype.storageBuffer[InstanceComponent]).Elem()
				slc := store.Field(0)
				s := slc.Index(r.row).Interface().([]EntityId)
				s = append(s, i)
				slc.Index(r.row).Set(reflect.ValueOf(s))
			}
		}
	}

	arch := w.getOrCreateArchetype(newArchetypeKey(ids))
	row := arch.addEntity(i, currentComps)
	w.entities[i] = &entityRecord{archetype: arch, row: row}
	return i
}

func (w *World) RemoveComponent(entity EntityId, cid ComponentId) {
	w.mu.Lock()
	defer w.mu.Unlock()

	record := w.entities[entity]
	if record == nil {
		return
	}

	currentComps := w.gatherComponents(record)
	delete(currentComps, cid)

	// Remove from old archetype
	swapped, wasSwapped := record.archetype.removeEntity(record.row)
	if wasSwapped {
		w.entities[swapped].row = record.row
	}

	if len(currentComps) == 0 {
		w.entities[entity] = nil
		return
	}

	ids := make([]ComponentId, 0, len(currentComps))
	for id := range currentComps {
		ids = append(ids, id)
	}

	arch := w.getOrCreateArchetype(newArchetypeKey(ids))
	row := arch.addEntity(entity, currentComps)
	w.entities[entity] = &entityRecord{archetype: arch, row: row}
}

func (w *World) GetComponent(entity EntityId, cid ComponentId) Component {
	w.mu.RLock()
	defer w.mu.RUnlock()

	record := w.entities[entity]
	if record == nil {
		return nil
	}
	return record.archetype.getComponent(record.row, cid)
}

func (w *World) SetComponent(entity EntityId, cid ComponentId, comp Component) {
	w.mu.Lock()
	defer w.mu.Unlock()

	record := w.entities[entity]
	if record == nil {
		return
	}
	//assuming the the component we want to set is in this archetype
	//possible bug here, if it does not have to component, it would create one
	record.archetype.setComponent(record.row, cid, comp)
}

// returns all entities that has at least the given component ids
func (w *World) Query(cids ...ComponentId) []EntityId {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var result []EntityId
	for _, arch := range w.archetypes {
		if arch.key.containsAll(cids) {
			result = append(result, arch.entities...)
		}
	}
	return result
}

// would not save the component registery because the main
func (w *World) Save(e *gob.Encoder) {
	w.mu.Lock()
	defer w.mu.Unlock()
	e.Encode(uint32(len(w.entities)))
	for ent, record := range w.entities {
		if record != nil {
			e.Encode(ent)
			e.Encode(record)
		}
	}
	e.Encode(uint32(len(w.archetypes)))
	for archkey, arch := range w.archetypes {
		if arch != nil {
			e.Encode(archkey)
			e.Encode(arch)
		}
	}
}

func (w *World) Load(d *gob.Decoder) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.entities = make(map[EntityId]*entityRecord)
	var i uint32
	d.Decode(&i)
	for range i {
		var ent EntityId
		var entite *entityRecord
		d.Decode(&ent)
		d.Decode(&entite)
		w.entities[ent] = entite
	}
	w.archetypes = make(map[string]*Archetype)
	d.Decode(&i)
	for range i {
		var key string
		var arch *Archetype
		d.Decode(&key)
		d.Decode(&arch)
		w.archetypes[key] = arch
	}
}
