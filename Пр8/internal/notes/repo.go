package notes

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"example.com/pz8-mongo/internal/db"
)

var ErrNotFound = errors.New("note not found")

type Repo struct {
	store  *db.MemoryStore[Note]
	nextID atomic.Int64
}

func NewRepo(store *db.MemoryStore[Note]) *Repo {
	return &Repo{store: store}
}

func (r *Repo) Create(title, content string) (Note, error) {
	now := time.Now()
	id := strconv.FormatInt(r.nextID.Add(1), 10)
	n := Note{
		ID:        id,
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	r.store.Insert(n.ID, n)
	return n, nil
}

func (r *Repo) ByID(id string) (Note, error) {
	n, ok := r.store.FindOne(id)
	if !ok {
		return Note{}, ErrNotFound
	}
	return n, nil
}

func (r *Repo) List(q string, limit, skip int64) ([]Note, error) {
	items := r.store.Find()
	q = strings.ToLower(q)

	filtered := make([]Note, 0, len(items))
	for _, n := range items {
		if q == "" || strings.Contains(strings.ToLower(n.Title), q) {
			filtered = append(filtered, n)
		}
	}

	// Сортировка как в MongoDB-версии: сначала более новые заметки.
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	if skip >= int64(len(filtered)) {
		return []Note{}, nil
	}
	if skip > 0 {
		filtered = filtered[skip:]
	}
	if limit > 0 && limit < int64(len(filtered)) {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

func (r *Repo) Update(id string, title, content *string) (Note, error) {
	updated, ok := r.store.Update(id, func(n Note) Note {
		if title != nil {
			n.Title = *title
		}
		if content != nil {
			n.Content = *content
		}
		n.UpdatedAt = time.Now()
		return n
	})
	if !ok {
		return Note{}, ErrNotFound
	}
	return updated, nil
}

func (r *Repo) Delete(id string) error {
	if !r.store.Delete(id) {
		return ErrNotFound
	}
	return nil
}
