package file

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type FileStore interface {
	Save(ctx context.Context, filename string, reader io.Reader) (string, error)
	Get(ctx context.Context, url string) (io.Reader, error)
}

type LocalFileStore struct {
	root string
}

func GetLocalFileStore(root string) *LocalFileStore {
	return &LocalFileStore{root}
}

func (store *LocalFileStore) Save(ctx context.Context, filename string, reader io.Reader) (string, error) {
	if len(filename) < 2 {
		return "", ErrFileNameTooShort
	}

	root, err := os.OpenRoot(store.root)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()

	prefix := filename[:1]
	err = root.MkdirAll(prefix, os.ModePerm)
	if err != nil {
		return "", err
	}

	prefixedPath := filepath.Join(prefix, filename)
	file, err := root.Create(prefixedPath)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()

	w := bufio.NewWriter(file)
	_, err = w.ReadFrom(reader)
	if !errors.Is(err, io.EOF) && err != nil {
		return "", err
	}

	return prefixedPath, nil
}

func (store *LocalFileStore) Get(ctx context.Context, url string) (io.Reader, error) {
	root, err := os.OpenRoot(store.root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	file, err := root.Open(url)
	if err != nil {
		return nil, err
	}

	_, err = file.Stat()
	if err != nil {
		return nil, err
	}

	return file, nil
}
