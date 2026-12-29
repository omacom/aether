package githubsource

import (
	"os"
	"testing"

	"aether/internal/testenv"
)

func TestMain(m *testing.M) { os.Exit(testenv.Run(m)) }
