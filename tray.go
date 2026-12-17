package main

import (
	"fmt"
	"log"
	"math"
	"os"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

type iconPixmap struct {
	Width  int32
	Height int32
	Pixels []byte
}

type trayCallbacks struct {
	onOpen func()
	onQuit func()
}

func makeIconPixmap(size int) iconPixmap {
	// ARGB32 en orden de red (A, R, G, B) por píxel.
	pixels := make([]byte, size*size*4)
	set := func(x, y int, a, r, g, b byte) {
		if x < 0 || y < 0 || x >= size || y >= size {
			return
		}
		i := (y*size + x) * 4
		pixels[i] = a
		pixels[i+1] = r
		pixels[i+2] = g
		pixels[i+3] = b
	}
	radius := float64(size) * 0.22
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := 0.0
			if float64(x) < radius {
				dx = radius - float64(x)
			} else if float64(x) > float64(size-1)-radius {
				dx = float64(x) - (float64(size-1) - radius)
			}
			dy := 0.0
			if float64(y) < radius {
				dy = radius - float64(y)
			} else if float64(y) > float64(size-1)-radius {
				dy = float64(y) - (float64(size-1) - radius)
			}
			if dx*dx+dy*dy > radius*radius {
				continue
			}
			set(x, y, 0xff, 0x00, 0x71, 0xe3)
		}
	}
	thick := float64(size) * 0.09
	if thick < 1.5 {
		thick = 1.5
	}
	p1 := [2]float64{float64(size) * 0.27, float64(size) * 0.53}
	p2 := [2]float64{float64(size) * 0.44, float64(size) * 0.70}
	p3 := [2]float64{float64(size) * 0.75, float64(size) * 0.33}
	drawSegment := func(a, b [2]float64) {
		minX := int(math.Min(a[0], b[0]) - thick - 1)
		maxX := int(math.Max(a[0], b[0]) + thick + 1)
		minY := int(math.Min(a[1], b[1]) - thick - 1)
		maxY := int(math.Max(a[1], b[1]) + thick + 1)
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				if distToSegment(float64(x), float64(y), a, b) <= thick {
					set(x, y, 0xff, 0xff, 0xff, 0xff)
				}
			}
		}
	}
	drawSegment(p1, p2)
	drawSegment(p2, p3)
	return iconPixmap{Width: int32(size), Height: int32(size), Pixels: pixels}
}

func distToSegment(px, py float64, a, b [2]float64) float64 {
	vx, vy := b[0]-a[0], b[1]-a[1]
	wx, wy := px-a[0], py-a[1]
	l2 := vx*vx + vy*vy
	if l2 == 0 {
		return math.Hypot(wx, wy)
	}
	t := (wx*vx + wy*vy) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	cx, cy := a[0]+t*vx, a[1]+t*vy
	return math.Hypot(px-cx, py-cy)
}

type tray struct {
	conn *dbus.Conn
	cb   *trayCallbacks
}

func propEntry(value any) *prop.Prop {
	return &prop.Prop{Value: value, Writable: false, Emit: prop.EmitConst}
}

func startTray(onOpen, onQuit func()) (*tray, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("could not connect to session bus: %w", err)
	}

	t := &tray{conn: conn, cb: &trayCallbacks{onOpen: onOpen, onQuit: onQuit}}

	serviceName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	if _, err := conn.RequestName(serviceName, dbus.NameFlagDoNotQueue); err != nil {
		serviceName = ""
		if names := conn.Names(); len(names) > 0 {
			serviceName = names[0]
		}
	}

	sniPath := dbus.ObjectPath("/StatusNotifierItem")
	if err := conn.Export(&sniItem{t: t}, sniPath, "org.kde.StatusNotifierItem"); err != nil {
		conn.Close()
		return nil, err
	}

	props := prop.Map{
		"org.kde.StatusNotifierItem": {
			"Category":          propEntry("ApplicationStatus"),
			"Id":                propEntry("gtasks"),
			"Title":             propEntry("Tasks"),
			"Status":            propEntry("Active"),
			"IconName":          propEntry(""),
			"IconPixmap":        propEntry([]iconPixmap{makeIconPixmap(64), makeIconPixmap(32)}),
			"OverlayIconName":   propEntry(""),
			"AttentionIconName": propEntry(""),
			"ItemIsMenu":        propEntry(true),
			"Menu":              propEntry(dbus.ObjectPath("/MenuBar")),
		},
	}
	if _, err := prop.Export(conn, sniPath, props); err != nil {
		conn.Close()
		return nil, fmt.Errorf("could not export SNI properties: %w", err)
	}

	menuPath := dbus.ObjectPath("/MenuBar")
	if err := conn.Export(&dbusMenu{t: t}, menuPath, "com.canonical.dbusmenu"); err != nil {
		conn.Close()
		return nil, err
	}
	menuProps := prop.Map{
		"com.canonical.dbusmenu": {
			"Version":       propEntry(uint32(3)),
			"TextDirection": propEntry("ltr"),
			"Status":        propEntry("normal"),
			"IconThemePath": propEntry([]string{}),
		},
	}
	if _, err := prop.Export(conn, menuPath, menuProps); err != nil {
		conn.Close()
		return nil, fmt.Errorf("could not export menu properties: %w", err)
	}

	watcher := conn.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	if err := watcher.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, serviceName).Err; err != nil {
		log.Printf("warning: no StatusNotifierWatcher (GNOME requires the AppIndicator extension): %v", err)
	}

	return t, nil
}

func (t *tray) Close() {
	if t != nil && t.conn != nil {
		t.conn.Close()
	}
}

type sniItem struct {
	t *tray
}

func (s *sniItem) ContextMenu(x, y int32) *dbus.Error { return nil }
func (s *sniItem) Activate(x, y int32) *dbus.Error {
	go s.t.cb.onOpen()
	return nil
}
func (s *sniItem) SecondaryActivate(x, y int32) *dbus.Error {
	go s.t.cb.onOpen()
	return nil
}
func (s *sniItem) Scroll(delta int32, orientation string) *dbus.Error { return nil }

type menuLayout struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

type groupProperty struct {
	ID         int32
	Properties map[string]dbus.Variant
}

type menuEvent struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}

type dbusMenu struct {
	t *tray
}

func menuItem(id int32, label string) menuLayout {
	return menuLayout{
		ID: id,
		Properties: map[string]dbus.Variant{
			"label":   dbus.MakeVariant(label),
			"enabled": dbus.MakeVariant(true),
			"visible": dbus.MakeVariant(true),
		},
		Children: []dbus.Variant{},
	}
}

func (d *dbusMenu) buildLayout() menuLayout {
	return menuLayout{
		ID: 0,
		Properties: map[string]dbus.Variant{
			"children-display": dbus.MakeVariant("submenu"),
		},
		Children: []dbus.Variant{
			dbus.MakeVariant(menuItem(1, "Open tasks")),
			dbus.MakeVariant(menuItem(2, "Quit")),
		},
	}
}

func (d *dbusMenu) GetLayout(parentID int32, recursionDepth int32, propertyNames []string) (uint32, menuLayout, *dbus.Error) {
	return 1, d.buildLayout(), nil
}

func (d *dbusMenu) GetGroupProperties(ids []int32, propertyNames []string) ([]groupProperty, *dbus.Error) {
	items := []menuLayout{d.buildLayout(), menuItem(1, "Open tasks"), menuItem(2, "Quit")}
	result := make([]groupProperty, 0, len(items))
	for _, it := range items {
		result = append(result, groupProperty{ID: it.ID, Properties: it.Properties})
	}
	return result, nil
}

func (d *dbusMenu) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	for _, it := range []menuLayout{d.buildLayout(), menuItem(1, "Open tasks"), menuItem(2, "Quit")} {
		if it.ID == id {
			if v, ok := it.Properties[name]; ok {
				return v, nil
			}
		}
	}
	return dbus.MakeVariant(""), dbus.NewError("com.canonical.dbusmenu.Error", []any{"property not found"})
}

func (d *dbusMenu) Event(id int32, eventID string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventID != "clicked" {
		return nil
	}
	switch id {
	case 1:
		go d.t.cb.onOpen()
	case 2:
		go d.t.cb.onQuit()
	}
	return nil
}

func (d *dbusMenu) EventGroup(events []menuEvent) ([]int32, *dbus.Error) {
	return nil, nil
}

func (d *dbusMenu) AboutToShow(id int32) (bool, *dbus.Error) {
	return false, nil
}

func (d *dbusMenu) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return nil, nil, nil
}
