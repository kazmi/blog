package dbconfig

import (
	"cmp"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

func DSN() (string, error) {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn, nil
	}

	var missing []string
	require := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}

	host := require("DB_HOST")
	user := require("DB_USER")
	password := require("DB_PASSWORD")
	name := require("DB_NAME")
	if len(missing) > 0 {
		return "", fmt.Errorf("DATABASE_URL, or %s, is required", strings.Join(missing, ", "))
	}

	port := cmp.Or(os.Getenv("DB_PORT"), "5432")
	sslmode := cmp.Or(os.Getenv("DB_SSLMODE"), "require")

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + name,
		RawQuery: "sslmode=" + url.QueryEscape(sslmode),
	}
	return u.String(), nil
}
