package handlers

import (
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestHeroCatalogue(t *testing.T) {
	for _, role := range models.Classes {
		for _, race := range models.Races {
			variants := race.SubraceKeys()
			if len(variants) == 0 {
				variants = []string{""}
			}
			for _, variant := range variants {
				x := heroChoice{"Aruna", string(race), variant, "Folk Hero", string(role)}
				ch, err := x.build("test")
				if err != nil {
					t.Fatalf("%+v %v", x, err)
				}
				if ch.Name != "Aruna" || ch.BasicInfo.Classes[0].Level != 3 {
					t.Fatal(ch)
				}
			}
		}
	}
}
