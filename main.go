package main

import (
	"fmt"
	"os"
)

// version — keyingi bosqichlarda `novda --version` uchun kerak bo'ladi
const version = "0.1.0"

func main() {
	// os.Args[0] — dasturning o'zi (masalan "./novda")
	// os.Args[1:] — foydalanuvchi kiritgan argumentlar
	// Agar hech narsa kiritilmasa, yordam matnini ko'rsatamiz va chiqamiz
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	// Birinchi argument — asosiy buyruq (masalan "rules", "help")
	command := os.Args[1]

	switch command {
	case "help", "--help", "-h":
		printHelp()

	case "--version", "-v":
		fmt.Println("novda version", version)

	case "rules":
		// "rules" dan keyingi qolgan argumentlarni (masalan "view", "add")
		// alohida funksiyaga uzatamiz
		handleRulesCommand(os.Args[2:])

	default:
		fmt.Printf("noma'lum buyruq: %q\n\n", command)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	printBanner()
	fmt.Print(`FOYDALANISH:
  novda <buyruq> [subbuyruq] [flag'lar]

BUYRUQLAR:
  rules view          hozirgi iptables qoidalarini tushunarli formatda ko'rsatadi
  rules add           yangi IP uchun qoida yaratishga yordam beradi (interaktiv)
  help                shu yordam matnini chiqaradi
  --version            dastur versiyasini ko'rsatadi

MISOLLAR:
  novda rules view
  novda rules add

Batafsil: har bir buyruq o'zining --help flagiga ega, masalan:
  novda rules add --help
`)
}
