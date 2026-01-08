package tutorial_golang_database_mysql

import (
	"database/sql"
	"testing"
)

func TestEmpty(t *testing.T) {

}

func TestOpenConnection(t *testing.T) {
	db, err := sql.Open("mysql", "root:@tcp(localhost:3306)/tutorial_golang_database_mysql")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// gunakan DB
}
