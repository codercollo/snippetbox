package models

import (
	"testing"

	"github.com/codercollo/snippetbox/internal/assert"
)

func TestUserModelExists(t *testing.T) {
	//Skip the test if the "-short" flag is provided when running the test
	if testing.Short() {
		t.Skip("models: skipping integration test")
	}

	//set up a suite of table-driven tests and expected results
	test := []struct {
		name   string
		userID int
		want   bool
	}{
		{
			name:   "Valid ID",
			userID: 1,
			want:   true,
		},
		{
			name:   "Zero ID",
			userID: 0,
			want:   false,
		},
		{
			name:   "NOn-existent ID",
			userID: 2,
			want:   false,
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			//call the newTestDB() helper function to get a connection pool to
			//our test database.Calling this here -- inside t.Run() -- means
			//that fresh database tables and data will be set and torn down
			//for each sub-test
			db := newTestDB(t)

			//create a new instance of the UserModel
			m := UserModel{db}

			//call the UserModel.Exists() method and check that the return
			//value and error match the expected values for the sub-test
			exists, err := m.Exists(tt.userID)

			assert.Equal(t, exists, tt.want)
			assert.NilError(t, err)
		})
	}

}
