package repository_test

import (
	"os"
	"testing"

	"github.com/igolaizola/goilerplate/internal/testpostgres"
)

func TestMain(m *testing.M) {
	os.Exit(testpostgres.Run(m))
}
