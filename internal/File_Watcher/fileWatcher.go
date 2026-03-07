package File_Watcher

import (
	"hot-reload-engine/internal/CLI_Parser"
	"log"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

func Watch(cf *CLI_Parser.CmdFlags) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}

	defer watcher.Close()

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				log.Printf("DEBUG: Received event: %s (%s)", event.Name, event.Op)
				log.Printf("EVENT: %s | OP: %s", event.Name, event.Op)

				mask := fsnotify.Write | fsnotify.Create | fsnotify.Rename

				if event.Op&mask != 0 {
					ext := filepath.Ext(event.Name)
					if ext == ".go" || ext == ".json" {
						log.Printf("File modified: %s. Reloading...", event.Name)
						cf.Kill()
						cf.RunBuild()
						cf.RunExec()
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
			if name == ".git" || name == ".gitignore" {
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
