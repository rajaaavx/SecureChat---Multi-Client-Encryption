package auth

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"golang.org/x/crypto/bcrypt"
)
 
type Store struct {
	path string
	mu   sync.Mutex
	users map[string]string
}

func NewStore(path string)(*Store, error){
	s := &Store{path: path, users: make(map[string]string)}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, &s.users)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Check(name string, password string) bool{
	s.mu.Lock()
	hash, ada := s.users[name]
	s.mu.Unlock()

	if !ada {
		return false
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (s *Store) Register(name string, password string) error{
	if len(password) < 8 {
		return errors.New("password minimal 8 karakter")
	}
	if len(password) > 72 {
		return errors.New("password maksimal 72 karakter")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ada := s.users[name]; ada {
		return errors.New("username sudah terdaftar")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	s.users[name] = string(hash)
	return s.save()
}

func (s *Store) save() error{
	data, err := json.MarshalIndent(s.users, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0600)
}