package main

import (
	"context"
	"log"
	"os"

	cli "github.com/urfave/cli/v3"
	"github.com/vidc101/psdn5/redovalnica"
)

func main() {
	cmd := &cli.Command{
		Name:  "redovalnica",
		Usage: "upravljanje z ocenami študentov",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "stOcen",
				Usage: "najmanjše število ocen potrebnih za pozitivno oceno",
				Value: 6,
			},
			&cli.IntFlag{
				Name:  "minOcena",
				Usage: "najmanjša možna ocena",
				Value: 1,
			},
			&cli.IntFlag{
				Name:  "maxOcena",
				Usage: "največja možna ocena",
				Value: 10,
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			//shranimo vrednosti
			stOcen := int(c.Int("stOcen"))
			minOcena := int(c.Int("minOcena"))
			maxOcena := int(c.Int("maxOcena"))

			studentMap := make(map[string]redovalnica.Student)
			studentMap["63220891"] = redovalnica.Student{"Janez", "Novak", []int{6, 9, 5, 8, 8}}
			studentMap["63221901"] = redovalnica.Student{"Neža", "Hleb", []int{5, 5, 6, 5, 6}}
			studentMap["63220782"] = redovalnica.Student{"Miha", "Bavarič", []int{10, 9, 9, 8, 10}}

			redovalnica.IzpisVsehOcen(studentMap)

			redovalnica.DodajOceno(studentMap, "63220891", 6, minOcena, maxOcena)
			redovalnica.DodajOceno(studentMap, "63221901", 9, minOcena, maxOcena)

			redovalnica.IzpisVsehOcen(studentMap)

			redovalnica.IzpisiKoncniUspeh(studentMap, stOcen)

			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
