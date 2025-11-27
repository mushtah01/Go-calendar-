package storage

import "os"

type JsonStorage struct {
	Storage
}

func NewJsonStorage(filename string) *JsonStorage {
	return &JsonStorage{
		Storage: Storage{filename: filename},
	}
}

func (s *JsonStorage) Save(data []byte) error {
	return os.WriteFile(s.GetFilename(), data, 0644)
}

func (s *JsonStorage) Load() ([]byte, error) {
	return os.ReadFile(s.GetFilename())
}




