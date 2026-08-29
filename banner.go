package main

import "fmt"

// ANSI rang kodlari — terminalda matnni yashil qilib ko'rsatish uchun.
// "\033[32m" — yashil rangni yoqadi, "\033[0m" — rangni asl holatga qaytaradi.
// Buni har doim juft ishlatish kerak, aks holda terminal rangi "yopishib qoladi".
const (
	green = "\033[32m"
	reset = "\033[0m"
)

// treeArt — rasmdagi "circuit tree" logotipining soddalashtirilgan ASCII varianti.
// Har bir qator alohida string — shunday qilib uni istalgan joyda chop etish oson.
var treeArt = []string{
	`      O`,
	`     /|\`,
	`    / | \`,
	`   o  :  o`,
	`   |  :  |`,
	`    \ : /`,
	`     \:/`,
	`      |`,
	`      |`,
}

// novdaLogo — "NOVDA" so'zining blok harflardan yasalgan ASCII banneri.
// Har bir harf 5 qatordan iborat, qatorlar bir-biriga yonma-yon qo'shiladi.
var novdaLogo = []string{
	` _   _   ___ __     __ ____   _    `,
	`| \ | | / _ \\ \   / /|  _ \ / \   `,
	`|  \| || | | |\ \ / / | | | / _ \  `,
	`| |\  || |_| | \ V /  | |_/ / ___ \ `,
	`|_| \_| \___/   \_/   |____/_/   \_\`,
}

// printBanner logotipni va uning ostidagi qisqa tavsifni terminalga chop etadi.
func printBanner() {
	fmt.Println(green)
	for _, line := range treeArt {
		fmt.Println(line)
	}
	fmt.Println()
	for _, line := range novdaLogo {
		fmt.Println(line)
	}
	fmt.Println(reset)
	fmt.Println("        - Linux Analyzer -")
	fmt.Println()
}
