package repository

import "database/sql"

func (r *Repository) GetUser(tx *sql.Tx, id int) error {
	_, err := tx.Exec("SELECT * FROM users WHERE id=$1", id)
	return err
}

func (r *Repository) UpdateUser(tx *sql.Tx, id int) error {
	_, err := tx.Exec("UPDATE users SET name='x' WHERE id=$1", id)
	return err
}

func (r *Repository) InsertLog(tx *sql.Tx) error {
	_, err := tx.Exec("INSERT INTO logs(msg) VALUES('done')")
	return err
}
