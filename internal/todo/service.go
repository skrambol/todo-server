package todo

import "errors"

type Service struct {
    repo *Repository
}

func NewService(repo *Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) GetTodos() ([]Todo, error) {
    return s.repo.LoadTodos()
}

func (s *Service) PutTodos(newTodos []Todo) error {
    for i, t := range newTodos {
        if t.ID == "" || t.Title == "" {
            return errors.New("missing required field: title")
        }
    }
    return s.repo.SaveTodos(newTodos)
}
