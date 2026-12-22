package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"besocrates-api/internal/model"
)

type FileRepository struct {
	mu   sync.RWMutex
	path string
	data file
}

var _ QuoteRepository = (*FileRepository)(nil)

// формат файла
type file struct {
	NextID model.ID `json:"next_id"`
	Quotes []record `json:"quotes"`
}

type record struct {
	ID      model.ID `json:"id"`
	Text    string   `json:"text"`
	Author  string   `json:"author"`
	Blurred bool     `json:"blurred,omitempty"` // в старых записях поля нет — это обычная цитата
}

// OpenFile читает файл
func OpenFile(path string, seed []byte) (*FileRepository, error) {
	s := &FileRepository{path: path}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &s.data); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	case errors.Is(err, os.ErrNotExist):
		if seed != nil {
			if err := json.Unmarshal(seed, &s.data.Quotes); err != nil {
				return nil, fmt.Errorf("стартовые цитаты: %w", err)
			}
		}
	default:
		return nil, err
	}
	for _, r := range s.data.Quotes {
		s.data.NextID = max(s.data.NextID, r.ID+1)
	}
	s.data.NextID = max(s.data.NextID, 1)
	if errors.Is(err, os.ErrNotExist) {
		if err := s.save(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *FileRepository) List(context.Context) ([]model.Quote, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Quote, len(s.data.Quotes))
	for i, r := range s.data.Quotes {
		out[i] = r.toDomain()
	}
	return out, nil
}

func (s *FileRepository) Create(_ context.Context, c model.Content) (model.Quote, error) {
	var q model.Quote
	err := s.mutate(func(d *file) error {
		r := record{ID: d.NextID, Text: c.Text, Author: c.Author, Blurred: c.Blurred}
		d.Quotes = append(d.Quotes, r)
		d.NextID++
		q = r.toDomain()
		return nil
	})
	return q, err
}

func (s *FileRepository) Update(_ context.Context, id model.ID, c model.Content) (model.Quote, error) {
	var q model.Quote
	err := s.mutate(func(d *file) error {
		i := index(d.Quotes, id)
		if i < 0 {
			return model.ErrNotFound
		}
		d.Quotes[i].Text, d.Quotes[i].Author, d.Quotes[i].Blurred = c.Text, c.Author, c.Blurred
		q = d.Quotes[i].toDomain()
		return nil
	})
	return q, err
}

func (s *FileRepository) Delete(_ context.Context, id model.ID) error {
	return s.mutate(func(d *file) error {
		i := index(d.Quotes, id)
		if i < 0 {
			return model.ErrNotFound
		}
		d.Quotes = slices.Delete(d.Quotes, i, i+1)
		return nil
	})
}

// mutate правит копию и подменяет данные, только если файл записался
func (s *FileRepository) mutate(fn func(*file) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.data
	s.data.Quotes = slices.Clone(prev.Quotes)
	if err := fn(&s.data); err != nil {
		s.data = prev
		return err
	}
	if err := s.save(); err != nil {
		s.data = prev
		return err
	}
	return nil
}

func (s *FileRepository) save() error {
	if s.data.Quotes == nil {
		s.data.Quotes = []record{}
	}
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".quotes-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}

func index(rs []record, id model.ID) int {
	return slices.IndexFunc(rs, func(r record) bool { return r.ID == id })
}

func (r record) toDomain() model.Quote {
	return model.Quote{ID: r.ID, Content: model.Content{Text: r.Text, Author: r.Author, Blurred: r.Blurred}}
}
