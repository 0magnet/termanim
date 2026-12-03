//go:build js && wasm

// Command term is the termanim page: a shell in the browser that opens into
// the animation picker.
package main

import (
	"syscall/js"

	"github.com/0magnet/afero"

	"github.com/0magnet/websh/shell"
	"github.com/0magnet/websh/shell/browser"
	"github.com/0magnet/websh/web"

	"github.com/0magnet/termanim/web/app"
)

func main() {
	container := js.Global().Get("document").Call("getElementById", "terminal")

	vfs := afero.NewMemMapFs()
	if err := shell.Seed(vfs); err != nil {
		js.Global().Get("console").Call("error", "seed filesystem: "+err.Error())
	}
	browser.Register()
	app.Register()

	sess, err := web.NewSession(container, web.Options{
		FS:       vfs,
		Host:     "you@termanim",
		Greeting: "termanim: type termanim for the picker, or termanim fire, termanim matrix, termanim rain ...\r\n",
	})
	if err != nil {
		js.Global().Get("console").Call("error", "termanim term: "+err.Error())
		return
	}
	// The page opens straight into the picker.
	sess.Submit("termanim")
	select {}
}
