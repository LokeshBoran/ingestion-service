package storage

import (
	"io/ioutil"
	"os"
	"strconv"
	"sync"
)

type Checkpointer interface {
	SaveCheckpoint(ts int64) error
	LoadCheckpoint() (int64, error)
}

type FileCheckpointer struct {
	path string
	mu   sync.Mutex
}

func NewFileCheckpointer(path string) *FileCheckpointer {
	return &FileCheckpointer{path: path}
}

func (c *FileCheckpointer) SaveCheckpoint(ts int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return ioutil.WriteFile(c.path, []byte(strconv.FormatInt(ts, 10)), 0644)
}

func (c *FileCheckpointer) LoadCheckpoint() (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := ioutil.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil // No checkpoint yet
		}
		return 0, err
	}
	ts, err := strconv.ParseInt(string(data), 10, 64)
	if err != nil {
		return 0, err
	}
	return ts, nil
}
