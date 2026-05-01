package main

import (
	"fmt"
	"math/rand"
)

func genRandomNumber() int {
	min := 0
	max := 10
	r := rand.Intn(max-min+1) + min
	return r
}

func main() {

	var userNumber int

	magicNumber := genRandomNumber()

	for {
		fmt.Println("Choisi un nombre entre 0 et 10 : ")
		_, err := fmt.Scan(&userNumber)
		if err != nil {
			fmt.Println("Erreur lors de la saisie.")
			continue
		}
		if userNumber == magicNumber {
			fmt.Println("Bravo, tu as trouvé le nombre magique : ", magicNumber)
			break
		} else {
			fmt.Println("Ce n'est pas le bon !")
			if userNumber < magicNumber {
				fmt.Println("Trop petit.")
			} else {
				fmt.Println("Trop grand.")
			}
			continue
		}

	}
}
