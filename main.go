package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.SetFlags(log.LstdFlags)

	addr := flag.String("addr", "127.0.0.1:9090", "local HTTP address")
	openOnStart := flag.Bool("open", true, "open the window on start")
	useTray := flag.Bool("tray", true, "show the system tray icon")
	flag.Parse()

	store, err := OpenStore()
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer store.Close()

	url := "http://" + *addr
	opener := newWindowOpener(url)

	var (
		srv      *runningServer
		trayIcon *tray
		once     = make(chan struct{}, 1)
	)

	shutdown := func() {
		select {
		case once <- struct{}{}:
		default:
			return
		}
		if trayIcon != nil {
			trayIcon.Close()
		}
		opener.Close()
		if srv != nil {
			srv.Shutdown()
		}
		store.Close()
		os.Exit(0)
	}

	serverObj := &Server{store: store, onQuit: shutdown}
	srv, err = startServer(*addr, serverObj.Handler())
	if err != nil {
		var opErr *net.OpError
		if errors.As(err, &opErr) && errors.Is(opErr.Err, syscall.EADDRINUSE) {
			// Ya hay una instancia corriendo: solo abre la ventana.
			log.Printf("gtasks is already running at %s", url)
			if *openOnStart {
				opener.Open()
			}
			return
		}
		log.Fatalf("could not start HTTP server: %v", err)
	}
	url = srv.URL()
	opener.url = url

	if *useTray {
		trayIcon, err = startTray(opener.Open, shutdown)
		if err != nil {
			log.Printf("warning: system tray unavailable: %v", err)
		}
	}

	if *openOnStart {
		opener.Open()
	}

	fmt.Printf("gtasks listening on %s (Ctrl+C to quit)\n", url)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	shutdown()
}
