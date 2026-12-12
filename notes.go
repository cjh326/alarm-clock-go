package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Note 备忘录条目（标题不单独存，取内容首行，跟常见备忘录应用一致）
type Note struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"` // 2006-01-02 15:04:05
	UpdatedAt string `json:"updatedAt"`
}

func (s *Store) notesFile() string { return filepath.Join(s.dir, "notes.json") }

func (s *Store) loadNotes() {
	b, err := os.ReadFile(s.notesFile())
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, &s.notes)
}

func (s *Store) saveNotesLocked() {
	b, _ := json.MarshalIndent(s.notes, "", "  ")
	tmp := s.notesFile() + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err == nil {
		_ = os.Rename(tmp, s.notesFile())
	}
}

// GetNotes 全部备忘（按最后编辑时间倒序）
func (a *App) GetNotes() []Note {
	a.store.mu.Lock()
	defer a.store.mu.Unlock()
	out := make([]Note, len(a.store.notes))
	copy(out, a.store.notes)
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt > out[j].UpdatedAt
	})
	return out
}

// SaveNote 新建或更新备忘（id 为空=新建；时间戳由后端统一生成）
func (a *App) SaveNote(n Note) Note {
	now := time.Now().Format("2006-01-02 15:04:05")
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	if n.ID == "" {
		n.ID = newID()
		n.CreatedAt = now
		n.UpdatedAt = now
		s.notes = append(s.notes, n)
		s.saveNotesLocked()
		return n
	}
	for i := range s.notes {
		if s.notes[i].ID == n.ID {
			n.CreatedAt = s.notes[i].CreatedAt
			n.UpdatedAt = now
			s.notes[i] = n
			s.saveNotesLocked()
			return n
		}
	}
	// id 不在列表里（理论上不发生）：按新建处理
	n.CreatedAt = now
	n.UpdatedAt = now
	s.notes = append(s.notes, n)
	s.saveNotesLocked()
	return n
}

// DeleteNote 删除备忘
func (a *App) DeleteNote(id string) bool {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.notes {
		if s.notes[i].ID == id {
			s.notes = append(s.notes[:i], s.notes[i+1:]...)
			s.saveNotesLocked()
			return true
		}
	}
	return false
}
