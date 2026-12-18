package main

func main() {
	if err := ReadRecipe("prueba.ychr"); err != nil {
		panic(err)
	}
}
