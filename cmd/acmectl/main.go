package main

import (
	"fmt"
	"os"

	"github.com/bodpad/acme-cli/internal/client"
)

var version = "0.4.1"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version", "--version", "-v":
		fmt.Println("acmectl " + version)
	case "orders":
		if err := ordersCmd(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: acmectl <version|orders list --date YYYY-MM-DD>")
}

func ordersCmd(args []string) error {
	if len(args) < 3 || args[0] != "list" || args[1] != "--date" {
		return fmt.Errorf("usage: acmectl orders list --date YYYY-MM-DD")
	}
	c := client.New(os.Getenv("ACME_API"), os.Getenv("ACME_TOKEN"))
	orders, err := c.Orders(args[2])
	if err != nil {
		return err
	}
	for _, o := range orders {
		fmt.Printf("%s\t%s\t%d\n", o.ID, o.Country, o.TotalCents)
	}
	return nil
}
