package main

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"rec/robot"
	"rec/utils"

	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/mattn/go-mjpeg"
)

func redirectDefaultScreen(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/watch/0", http.StatusTemporaryRedirect)
}

//go:embed src/index.html
var indexFile []byte

//go:embed src/script.js
var jsFile []byte

func main() {
	utils.RefleshDisplays()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	http.HandleFunc("GET /script.js", func(w http.ResponseWriter, r *http.Request) {
		//http.ServeFile(w, r, "src/script.js")
		w.Write(jsFile)
	})
	http.HandleFunc("GET /watch", redirectDefaultScreen)
	http.HandleFunc("GET /watch/{screen}", func(w http.ResponseWriter, r *http.Request) {

		screenNumber, err := strconv.Atoi(r.PathValue("screen"))
		if err != nil || screenNumber < 0 || screenNumber >= utils.GetDisplayAmount() {
			redirectDefaultScreen(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		w.Write(bytes.Replace(indexFile, []byte("{screenNumber}"), []byte(strconv.Itoa(screenNumber)), -1))
	})

	// TODO Switch to a web socket
	http.HandleFunc("POST /mouse/{screen}", robot.HandleMousePos)
	http.HandleFunc("POST /action/{screen}", robot.HandleAction)

	framerate := 60
	for i := 0; i < utils.GetDisplayAmount(); i++ {
		fmt.Fprintf(os.Stderr, "Registering stream %d\n", i)
		stream := mjpeg.NewStream()
		defer stream.Close()
		go streamDisplayDXGI(ctx, i, framerate, stream)
		http.HandleFunc(fmt.Sprintf("/mjpeg/%d", i), stream.ServeHTTP)
	}

	http.ListenAndServe("0.0.0.0:8023", nil)

	<-ctx.Done()
	<-time.After(time.Second)
}
