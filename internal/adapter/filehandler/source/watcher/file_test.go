package watcher

import (
	"fmt"
	"testing"
	"time"
)

func TestFileAdapter(t *testing.T) {
	adaper, err := NewWatcher("./testdata")
	if err != nil {
		t.Fatal("unable to test adapter:", err)
	}
	defer adaper.watcher.Close()
	for {
		select {
		case path := <-adaper.chPathes:
			fmt.Println(path)
		case <-time.After(time.Second * 10):
			fmt.Println("timeout")

		}
	}
}
