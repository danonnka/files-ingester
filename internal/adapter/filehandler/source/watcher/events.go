package watcher

func (a *Adapter) Events() <-chan string {
	return a.chPathes
}
