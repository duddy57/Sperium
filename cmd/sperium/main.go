package sperium

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
		if err := godotenv.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate: ", err)
		os.Exit(1)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() error {
 return nil
}
