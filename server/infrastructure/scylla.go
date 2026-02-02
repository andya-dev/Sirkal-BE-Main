package infrastructure

import (
	"errors"
	"log"
	"time"

	"github.com/gocql/gocql"
)

type Scylla struct {
	Session *gocql.Session
}

func NewScylla(hosts []string, username, password, keyspace string) (*Scylla, error) {
	cluster := gocql.NewCluster(hosts...)
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum
	cluster.ProtoVersion = 4
	cluster.Timeout = 10 * time.Second
	cluster.Authenticator = gocql.PasswordAuthenticator{
		Username: username,
		Password: password,
	}

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, err
	}

	log.Println("✅ Connected to ScyllaDB")
	return &Scylla{
		Session: session,
	}, nil
}

// Ping executes a simple query to verify connectivity
func (s *Scylla) Ping() error {
	if s.Session == nil {
		return errors.New("session is nil")
	}

	var now string
	if err := s.Session.Query("SELECT now() FROM system.local").Scan(&now); err != nil {
		return err
	}

	log.Println("✅ ScyllaDB ping successful")
	return nil
}

// Close connection
func (s *Scylla) Close() {
	if s.Session != nil {
		s.Session.Close()
		log.Println("ScyllaDB session closed")
	}
}
