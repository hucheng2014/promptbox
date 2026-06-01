package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Prompt struct {
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Store struct {
	Path    string
	Prompts map[string]*Prompt
}

func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".promptbox", "prompts.json")
}

func New(path string) (*Store, error) {
	s := &Store{
		Path:    path,
		Prompts: make(map[string]*Prompt),
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &s.Prompts)
}

func (s *Store) save() error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.Prompts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0644)
}

func (s *Store) Add(name, content string, tags []string) error {
	if _, exists := s.Prompts[name]; exists {
		return fmt.Errorf("prompt %q already exists (use edit to update)", name)
	}
	now := time.Now()
	s.Prompts[name] = &Prompt{
		Name:      name,
		Content:   content,
		Tags:      tags,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return s.save()
}

func (s *Store) Update(name, content string, tags []string) error {
	p, exists := s.Prompts[name]
	if !exists {
		return fmt.Errorf("prompt %q not found", name)
	}
	if content != "" {
		p.Content = content
	}
	if tags != nil {
		p.Tags = tags
	}
	p.UpdatedAt = time.Now()
	return s.save()
}

func (s *Store) Get(name string) (*Prompt, error) {
	p, exists := s.Prompts[name]
	if !exists {
		return nil, fmt.Errorf("prompt %q not found", name)
	}
	return p, nil
}

func (s *Store) Delete(name string) error {
	if _, exists := s.Prompts[name]; !exists {
		return fmt.Errorf("prompt %q not found", name)
	}
	delete(s.Prompts, name)
	return s.save()
}

func (s *Store) List(tag string) []*Prompt {
	var result []*Prompt
	for _, p := range s.Prompts {
		if tag == "" || hasTag(p.Tags, tag) {
			result = append(result, p)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

func (s *Store) AllTags() []string {
	tagSet := make(map[string]bool)
	for _, p := range s.Prompts {
		for _, t := range p.Tags {
			tagSet[t] = true
		}
	}
	var tags []string
	for t := range tagSet {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	return tags
}

func hasTag(tags []string, target string) bool {
	for _, t := range tags {
		if t == target {
			return true
		}
	}
	return false
}
