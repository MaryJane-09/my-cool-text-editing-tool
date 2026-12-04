package main

import "fmt"

func AccessingPrize() {
	ClearScreen()
	fmt.Println(Color("GAME COMPLETE", "\033[1;32m"))
	fmt.Println("All prizes are fictional. No payment or personal information is required.")
	fmt.Println(Color("THANK YOU FOR PLAYING", "\033[1;96m"))
}
