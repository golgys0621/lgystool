package db

import (
	"net/url"
	"testing"
)

func TestBuildURLDSNKeepsSpecialCharactersInPassword(t *testing.T) {
	tests := []struct {
		name     string
		dsn      string
		user     string
		password string
		host     string
		database string
	}{
		{
			name: "mssql",
			dsn: buildURLDSN("sqlserver", "lcwz", "lcwz@#$LCWZ", "202.110.241.166:1203", "",
				url.Values{
					"database":               {"MLYPD6215_LCWZ"},
					"encrypt":                {"disable"},
					"trustservercertificate": {"true"},
				}),
			user:     "lcwz",
			password: "lcwz@#$LCWZ",
			host:     "202.110.241.166:1203",
			database: "MLYPD6215_LCWZ",
		},
		{
			name:     "oracle",
			dsn:      buildURLDSN("oracle", "system", "oracle@#123", "localhost:1521", "/ORCLPDB1", nil),
			user:     "system",
			password: "oracle@#123",
			host:     "localhost:1521",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := url.Parse(tt.dsn)
			if err != nil {
				t.Fatalf("parse DSN: %v", err)
			}
			if got := u.User.Username(); got != tt.user {
				t.Errorf("user = %q, want %q", got, tt.user)
			}
			gotPassword, ok := u.User.Password()
			if !ok || gotPassword != tt.password {
				t.Errorf("password = %q (present=%v), want %q", gotPassword, ok, tt.password)
			}
			if u.Host != tt.host {
				t.Errorf("host = %q, want %q", u.Host, tt.host)
			}
			if tt.database != "" && u.Query().Get("database") != tt.database {
				t.Errorf("database = %q, want %q", u.Query().Get("database"), tt.database)
			}
		})
	}
}
