package character

import (
	"fmt"
	"math"
	"strings"
	"time"
)
// Struct du personnage
type Character struct {
	Name          string
	Class         string
	Level         int
	MaxHealth     int
	CurrentHealth int
	Inventory     []string

}

// Struct du monstre
type Monster struct {
	Name      string
	Level     int
	MaxHP     int
	CurrentHP int
	Attack    int
	Loot      []string
}

// Fonction pour lancer l'initiative (1 à 20)
func RollInitiative() int {
	return rand.Intn(20) + 1
}

// Détermine qui commence : true si le joueur commence
func DetermineFirstPlayer(player *Character, monster *Monster) bool {
	player.Initiative = RollInitiative()
	monster.Initiative = RollInitiative()

	fmt.Printf("%s lance l'initiative: %d\n", player.Name, player.Initiative)
	fmt.Printf("%s lance l'initiative: %d\n", monster.Name, monster.Initiative)

	return player.Initiative >= monster.Initiative

}

func main() {
	// Initialisation du random
	rand.Seed(time.Now().UnixNano())

	// Création du joueur et du monstre
	player := Character{
		Name: "...",
		Level: 1,
		Health: 100,
		Defense: 10,
	}
	
	goblin := Monster{
		Name: "Gobelin",
		Level: 1,
		Health: 100,
		Attack: 15,
		Defense: 10,
	}
	
	// Détermination du premier joueur
	if DetermineFirstPlayer(&player, &goblin) {
		fmt.Println("🎮 Le joueur commence le combat !")
	} else {
		fmt.Println("👹 Le gobelin attaque en premier !")
	}
}