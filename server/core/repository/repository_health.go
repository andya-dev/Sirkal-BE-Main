package repository

func (s *Repository) Health() string {
	s.db.Begin()
	return "user service ok"
}
