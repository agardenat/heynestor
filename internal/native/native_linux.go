package native

import (
	"errors"
	"fmt"
	"strings"

	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	Supported = true

	saveEvery    = 2000
	accelerated  = 1
	leftButton   = 1
	fullScreen   = 1 << 4
	maximized    = 1 << 2
	tiled        = 1 << 8
	iconified    = 1 << 1
	placedStates = fullScreen | maximized | tiled | iconified
)

var edges = map[string]int32{"nw": 0, "n": 1, "ne": 2, "w": 3, "e": 4, "sw": 5, "s": 6, "se": 7}

type rgba struct{ r, g, b, a float64 }

type rect struct{ x, y, w, h int32 }

type gtk struct {
	setProgname   func(string)
	setClass      func(string)
	initCheck     func(uintptr, uintptr) int32
	main          func()
	quit          func()
	timeout       func(uint32, uintptr, uintptr) uint32
	connect       func(uintptr, string, uintptr, uintptr, uintptr, uint32) uint64
	free          func(uintptr)
	windowNew     func(int32) uintptr
	windowTitle   func(uintptr, string)
	windowIcon    func(uintptr, string)
	windowSize    func(uintptr, int32, int32)
	windowMin     func(uintptr, int32, int32)
	windowMove    func(uintptr, int32, int32)
	windowDecor   func(uintptr, int32)
	windowGetPos  func(uintptr, *int32, *int32)
	windowGetSize func(uintptr, *int32, *int32)
	windowMini    func(uintptr)
	windowClose   func(uintptr)
	dragMove      func(uintptr, int32, int32, int32, uint32)
	dragSize      func(uintptr, int32, int32, int32, int32, uint32)
	paintable     func(uintptr, int32)
	getScreen     func(uintptr) uintptr
	setVisual     func(uintptr, uintptr)
	getWindow     func(uintptr) uintptr
	add           func(uintptr, uintptr)
	showAll       func(uintptr)
	focus         func(uintptr)
	rgbaVisual    func(uintptr) uintptr
	composited    func(uintptr) int32
	state         func(uintptr) int32
	display       func() uintptr
	seat          func(uintptr) uintptr
	pointer       func(uintptr) uintptr
	position      func(uintptr, uintptr, *int32, *int32)
	monitors      func(uintptr) int32
	monitor       func(uintptr, int32) uintptr
	workarea      func(uintptr, *rect)

	contextNew  func() uintptr
	webNew      func(uintptr) uintptr
	webLoad     func(uintptr, string)
	webColor    func(uintptr, *rgba)
	webSettings func(uintptr) uintptr
	webContent  func(uintptr) uintptr
	webTitle    func(uintptr) string
	hardware    func(uintptr, int32)
	webgl       func(uintptr, int32)
	register    func(uintptr, string) int32
	result      func(uintptr) uintptr
	text        func(uintptr) uintptr
}

func open(names ...string) (uintptr, error) {
	var errs []error
	for _, n := range names {
		h, err := purego.Dlopen(n, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		errs = append(errs, err)
	}
	return 0, errors.Join(errs...)
}

func bind() (g *gtk, err error) {
	defer func() {
		if r := recover(); r != nil {
			g, err = nil, fmt.Errorf("%v", r)
		}
	}()
	kit, err := open("libwebkit2gtk-4.1.so.0")
	if err != nil {
		return nil, err
	}
	g = &gtk{}
	for name, f := range map[string]any{
		"g_set_prgname":                                    &g.setProgname,
		"gdk_set_program_class":                            &g.setClass,
		"gtk_init_check":                                   &g.initCheck,
		"gtk_main":                                         &g.main,
		"gtk_main_quit":                                    &g.quit,
		"g_timeout_add":                                    &g.timeout,
		"g_signal_connect_data":                            &g.connect,
		"g_free":                                           &g.free,
		"gtk_window_new":                                   &g.windowNew,
		"gtk_window_set_title":                             &g.windowTitle,
		"gtk_window_set_icon_name":                         &g.windowIcon,
		"gtk_window_set_default_size":                      &g.windowSize,
		"gtk_widget_set_size_request":                      &g.windowMin,
		"gtk_window_move":                                  &g.windowMove,
		"gtk_window_set_decorated":                         &g.windowDecor,
		"gtk_window_get_position":                          &g.windowGetPos,
		"gtk_window_get_size":                              &g.windowGetSize,
		"gtk_window_iconify":                               &g.windowMini,
		"gtk_window_close":                                 &g.windowClose,
		"gtk_window_begin_move_drag":                       &g.dragMove,
		"gtk_window_begin_resize_drag":                     &g.dragSize,
		"gtk_widget_set_app_paintable":                     &g.paintable,
		"gtk_widget_get_screen":                            &g.getScreen,
		"gtk_widget_set_visual":                            &g.setVisual,
		"gtk_widget_get_window":                            &g.getWindow,
		"gtk_container_add":                                &g.add,
		"gtk_widget_show_all":                              &g.showAll,
		"gtk_widget_grab_focus":                            &g.focus,
		"gdk_screen_get_rgba_visual":                       &g.rgbaVisual,
		"gdk_screen_is_composited":                         &g.composited,
		"gdk_window_get_state":                             &g.state,
		"gdk_display_get_default":                          &g.display,
		"gdk_display_get_default_seat":                     &g.seat,
		"gdk_seat_get_pointer":                             &g.pointer,
		"gdk_device_get_position":                          &g.position,
		"gdk_display_get_n_monitors":                       &g.monitors,
		"gdk_display_get_monitor":                          &g.monitor,
		"gdk_monitor_get_workarea":                         &g.workarea,
		"webkit_web_context_new_ephemeral":                 &g.contextNew,
		"webkit_web_view_new_with_context":                 &g.webNew,
		"webkit_web_view_load_uri":                         &g.webLoad,
		"webkit_web_view_set_background_color":             &g.webColor,
		"webkit_web_view_get_settings":                     &g.webSettings,
		"webkit_web_view_get_user_content_manager":         &g.webContent,
		"webkit_web_view_get_title":                        &g.webTitle,
		"webkit_settings_set_hardware_acceleration_policy": &g.hardware,
		"webkit_settings_set_enable_webgl":                 &g.webgl,
		"webkit_user_content_manager_register_script_message_handler": &g.register,
		"webkit_javascript_result_get_js_value":                       &g.result,
		"jsc_value_to_string":                                         &g.text,
	} {
		purego.RegisterLibFunc(f, kit, name)
	}
	return g, nil
}

func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	base := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	n := 0
	for n < 64 && *(*byte)(unsafe.Add(base, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(base), n))
}

func (g *gtk) on(object uintptr, signal string, f any) {
	g.connect(object, signal, purego.NewCallback(f), 0, 0, 0)
}

func (g *gtk) visible(p place) bool {
	d := g.display()
	for i := range g.monitors(d) {
		var a rect
		g.workarea(g.monitor(d, i), &a)
		if p.X+p.W-80 > a.x && p.X+80 < a.x+a.w && p.Y >= a.y-8 && p.Y+80 < a.y+a.h {
			return true
		}
	}
	return false
}

func (g *gtk) where(win uintptr) (place, bool) {
	w := g.getWindow(win)
	if w == 0 || g.state(w)&placedStates != 0 {
		return place{}, false
	}
	var p place
	g.windowGetPos(win, &p.X, &p.Y)
	g.windowGetSize(win, &p.W, &p.H)
	return p, true
}

func (g *gtk) order(win uintptr, message string) {
	var x, y int32
	g.position(g.pointer(g.seat(g.display())), 0, &x, &y)
	verb, edge, _ := strings.Cut(message, ":")
	switch verb {
	case "move":
		g.dragMove(win, leftButton, x, y, 0)
	case "size":
		if e, ok := edges[edge]; ok {
			g.dragSize(win, e, leftButton, x, y, 0)
		}
	case "minimize":
		g.windowMini(win)
	case "close":
		g.windowClose(win)
	}
}

func run(o Options, ready func() error) error {
	g, err := bind()
	if err != nil {
		return err
	}
	g.setProgname(o.Class)
	if g.initCheck(0, 0) == 0 {
		return errors.New("aucun affichage")
	}
	g.setClass(o.Class)
	win := g.windowNew(0)
	screen := g.getScreen(win)
	visual := g.rgbaVisual(screen)
	if visual == 0 || g.composited(screen) == 0 {
		return errors.New("bureau sans transparence")
	}
	g.setVisual(win, visual)
	g.paintable(win, 1)
	g.windowDecor(win, 0)
	g.windowTitle(win, o.Class)
	g.windowIcon(win, o.Class)
	g.windowMin(win, 320, 420)
	last, known := load(o.Place)
	if known && g.visible(last) {
		g.windowSize(win, last.W, last.H)
		g.windowMove(win, last.X, last.Y)
	} else {
		g.windowSize(win, width, height)
	}

	web := g.webNew(g.contextNew())
	g.webColor(web, &rgba{})
	settings := g.webSettings(web)
	g.webgl(settings, 1)
	g.hardware(settings, accelerated)
	content := g.webContent(web)
	g.on(content, "script-message-received::"+bridge, func(_, result, _ uintptr) uintptr {
		text := g.text(g.result(result))
		g.order(win, goString(text))
		g.free(text)
		return 0
	})
	if g.register(content, bridge) == 0 {
		return errors.New("liaison avec la page refusée")
	}
	g.on(web, "notify::title", func(_, _, _ uintptr) uintptr {
		if t := g.webTitle(web); t != "" {
			g.windowTitle(win, t)
		}
		return 0
	})
	g.on(web, "close", func(_, _ uintptr) uintptr {
		g.windowClose(win)
		return 0
	})
	code := 0
	g.on(web, "web-process-terminated", func(_, _, _ uintptr) uintptr {
		code = 1
		g.quit()
		return 0
	})
	g.on(win, "destroy", func(_, _ uintptr) uintptr {
		g.quit()
		return 0
	})
	remember := func() {
		if p, ok := g.where(win); ok && p != last {
			last = p
			save(o.Place, p)
		}
	}
	g.on(win, "delete-event", func(_, _, _ uintptr) uintptr {
		remember()
		return 0
	})
	g.timeout(saveEvery, purego.NewCallback(func(uintptr) uintptr {
		remember()
		return 1
	}), 0)
	g.add(win, web)
	if err := ready(); err != nil {
		return err
	}
	g.webLoad(web, o.URL)
	g.showAll(win)
	g.focus(web)
	g.main()
	if code != 0 {
		return errors.New("moteur web arrêté")
	}

	return nil
}
