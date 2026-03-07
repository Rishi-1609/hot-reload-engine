package File_Watcher

import (
	"hot-reload-engine/internal/CLI_Parser"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

func Watch(cf *CLI_Parser.CmdFlags) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}

	defer watcher.Close()

	var (
		mutex    sync.Mutex
		timer    *time.Timer
		interval = 200 * time.Millisecond
	)

	debouncedReload := func(msg string) {
		mutex.Lock()
		defer mutex.Unlock()
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(interval, func() {
			log.Printf("Message: %s. Reloading...", msg)
			err := cf.RunBuild()
			if err != nil {
				log.Printf("Build failed! Waiting for file changes...")
				return
			}
			log.Printf("Build successful. Restarting the server...")
			cf.RunExec()
		})
	}

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				log.Printf("Event: %s | OP: %s", event.Name, event.Op)

				mask := fsnotify.Write | fsnotify.Create | fsnotify.Rename | fsnotify.Remove

				if event.Op&mask != 0 {

					file, err := os.Stat(event.Name)
					if err == nil && file.IsDir() {
						if event.Op&fsnotify.Create == fsnotify.Create {
							log.Printf("New directory: %s. Added to watch list", event.Name)
							hasData := false
							filepath.Walk(event.Name, func(path string, file os.FileInfo, err error) error {
								if err != nil {
									return err
								}

								if file.IsDir() {
									watcher.Add(path)
								} else {
									ext := filepath.Ext(path)
									if ext != ".git" && ext != ".gitignore" {
										hasData = true
									}
								}

								return nil
							})

							if hasData {
								debouncedReload("Found folders with data")
							}
						}
						continue
					}

					ext := filepath.Ext(event.Name)
					isBinary := strings.HasSuffix(event.Name, "app")
					isDeleted := ext == "" && (event.Op&fsnotify.Remove != 0 || event.Op&fsnotify.Rename != 0)
					tracked := (ext == ".go" || ext == ".json" || ext == ".env" || ext == ".txt")
					if (tracked || isDeleted) && !isBinary {
						debouncedReload(event.Name)
					}
				}

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("File Watcher error: ", err)
			}
		}
	}()

	err = filepath.Walk(cf.Root, func(path string, file os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if file.IsDir() {
			name := file.Name()
			if name == ".git" || name == ".gitignore" || name == "bin" {
				return filepath.SkipDir
			}
			log.Printf("Watching: %s", path)
			return watcher.Add(path)
		}
		return nil
	})

	if err != nil {
		log.Fatal("Failed to setup recursive watch:", err)
	}

	select {}

}
