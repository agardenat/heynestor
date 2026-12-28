package native

import (
	"errors"
	"fmt"
	"os"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	Supported = true

	styleTitled      = 1 << 0
	styleClosable    = 1 << 1
	styleMiniature   = 1 << 2
	styleResizable   = 1 << 3
	styleFullContent = 1 << 15

	backingBuffered = 2
	titleHidden     = 1
	policyRegular   = 0
	commandKey      = 1 << 20
	shiftKey        = 1 << 17
	hoverEvery      = 0.15
	hoverMisses     = 4
	levelNormal     = 0
	levelFloating   = 3
)

type point struct{ X, Y float64 }

type size struct{ W, H float64 }

type frame struct {
	Origin point
	Size   size
}

func sel(name string) objc.SEL {
	return objc.RegisterName(name)
}

func class(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func str(s string) objc.ID {
	return class("NSString").Send(sel("stringWithUTF8String:"), s)
}

func text(id objc.ID) string {
	if id == 0 {
		return ""
	}
	return objc.Send[string](id, sel("UTF8String"))
}

func menu(app objc.ID, title string) {
	bar := class("NSMenu").Send(sel("new"))
	add := func(items [][3]string) {
		head := class("NSMenuItem").Send(sel("new"))
		sub := class("NSMenu").Send(sel("new"))
		for _, i := range items {
			item := class("NSMenuItem").Send(sel("alloc")).Send(sel("initWithTitle:action:keyEquivalent:"), str(i[0]), sel(i[1]), str(i[2]))
			if i[1] == "redo:" {
				item.Send(sel("setKeyEquivalentModifierMask:"), uint64(commandKey|shiftKey))
			}
			sub.Send(sel("addItem:"), item)
		}
		head.Send(sel("setSubmenu:"), sub)
		bar.Send(sel("addItem:"), head)
	}
	add([][3]string{{title, "terminate:", "q"}})
	add([][3]string{{"Undo", "undo:", "z"}, {"Redo", "redo:", "z"}, {"Cut", "cut:", "x"}, {"Copy", "copy:", "c"}, {"Paste", "paste:", "v"}, {"Select All", "selectAll:", "a"}})
	app.Send(sel("setMainMenu:"), bar)
}

func run(o Options, ready func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	for _, f := range []string{"Cocoa", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+f+".framework/"+f, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return err
		}
	}
	class("NSAutoreleasePool").Send(sel("new"))
	app := class("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), policyRegular)
	menu(app, "Quit")

	var win, web objc.ID
	inside, away := false, 0
	buttons := func(hidden bool) {
		for i := range 3 {
			if b := win.Send(sel("standardWindowButton:"), i); b != 0 {
				b.Send(sel("setHidden:"), hidden)
			}
		}
	}
	pin := func(on bool) {
		level := levelNormal
		if on {
			level = levelFloating
		}
		win.Send(sel("setLevel:"), level)
		web.Send(sel("evaluateJavaScript:completionHandler:"), str(pinned(on)), objc.ID(0))
	}
	delegate, err := objc.RegisterClass("HeynestorDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: func(_ objc.ID, _ objc.SEL, _, message objc.ID) {
			switch verb := text(message.Send(sel("body")).Send(sel("description"))); verb {
			case "move":
				if e := app.Send(sel("currentEvent")); e != 0 {
					win.Send(sel("performWindowDragWithEvent:"), e)
				}
			case "minimize":
				win.Send(sel("miniaturize:"), objc.ID(0))
			case "close":
				win.Send(sel("close"))
			case "ready":
				last, known := load(o.Place)
				pin(known && last.Pin)
			case "pin", "unpin":
				on := verb == "pin"
				pin(on)
				save(o.Place, place{W: width, H: height, Pin: on})
			case "ghost":
				buttons(true)
			case "solid":
				buttons(false)
			}
		}},
		{Cmd: sel("windowWillClose:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			win.Send(sel("saveFrameUsingName:"), str(o.Class))
			os.Exit(0)
		}},
		{Cmd: sel("webViewDidClose:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			win.Send(sel("close"))
		}},
		{Cmd: sel("webViewWebContentProcessDidTerminate:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			fmt.Fprintln(os.Stderr, "moteur web arrêté")
			os.Exit(1)
		}},
		{Cmd: sel("webView:didFinishNavigation:"), Fn: func(_ objc.ID, _ objc.SEL, _, _ objc.ID) {
			inside = false
		}},
		{Cmd: sel("tick:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			if t := web.Send(sel("title")); text(t) != "" && text(t) != text(win.Send(sel("title"))) {
				win.Send(sel("setTitle:"), t)
			}
			at := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
			over := objc.Send[int](class("NSWindow"), sel("windowNumberAtPoint:belowWindowWithWindowNumber:"), at, 0)
			f := objc.Send[frame](win, sel("frame"))
			within := at.X >= f.Origin.X && at.X < f.Origin.X+f.Size.W && at.Y >= f.Origin.Y && at.Y < f.Origin.Y+f.Size.H
			if own := over == objc.Send[int](win, sel("windowNumber")); own {
				away = 0
			} else {
				away++
			}
			now := within && (away == 0 || inside && away < hoverMisses)
			if now != inside {
				inside = now
				web.Send(sel("evaluateJavaScript:completionHandler:"), str(fmt.Sprintf(`dispatchEvent(new CustomEvent("hover",{detail:%t}))`, now)), objc.ID(0))
			}
		}},
	})
	if err != nil {
		return err
	}
	d := objc.ID(delegate).Send(sel("new"))

	conf := class("WKWebViewConfiguration").Send(sel("new"))
	conf.Send(sel("setWebsiteDataStore:"), class("WKWebsiteDataStore").Send(sel("nonPersistentDataStore")))
	conf.Send(sel("userContentController")).Send(sel("addScriptMessageHandler:name:"), d, str(bridge))

	box := frame{Size: size{width, height}}
	win = class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), box,
		uint64(styleTitled|styleClosable|styleMiniature|styleResizable|styleFullContent), uint64(backingBuffered), false)
	if win == 0 {
		return errors.New("fenêtre refusée")
	}
	win.Send(sel("setReleasedWhenClosed:"), false)
	win.Send(sel("setOpaque:"), false)
	win.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
	win.Send(sel("setHasShadow:"), false)
	win.Send(sel("setTitlebarAppearsTransparent:"), true)
	win.Send(sel("setTitleVisibility:"), titleHidden)
	win.Send(sel("setTitle:"), str(o.Class))
	win.Send(sel("setContentMinSize:"), size{320, 420})
	win.Send(sel("center"))
	win.Send(sel("setFrameUsingName:"), str(o.Class))
	win.Send(sel("setFrameAutosaveName:"), str(o.Class))
	win.Send(sel("setDelegate:"), d)

	web = class("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), box, conf)
	if web == 0 {
		return errors.New("moteur web refusé")
	}
	web.Send(sel("setValue:forKey:"), class("NSNumber").Send(sel("numberWithBool:"), false), str("drawsBackground"))
	web.Send(sel("setNavigationDelegate:"), d)
	web.Send(sel("setUIDelegate:"), d)
	win.Send(sel("setContentView:"), web)
	if err := ready(); err != nil {
		return err
	}
	web.Send(sel("loadRequest:"), class("NSURLRequest").Send(sel("requestWithURL:"), class("NSURL").Send(sel("URLWithString:"), str(o.URL))))
	class("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"), float64(hoverEvery), d, sel("tick:"), objc.ID(0), true)
	win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	win.Send(sel("makeFirstResponder:"), web)
	app.Send(sel("activateIgnoringOtherApps:"), true)
	app.Send(sel("run"))
	return nil
}
