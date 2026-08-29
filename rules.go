package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// handleRulesCommand "novda rules ..." dan keyingi qismni boshqaradi.
// args — masalan ["view"] yoki ["add"]
func handleRulesCommand(args []string) {
	if len(args) == 0 {
		fmt.Println("xato: subbuyruq kerak (view yoki add)")
		fmt.Println("misol: novda rules view")
		os.Exit(1)
	}

	switch args[0] {
	case "view":
		viewRules()
	case "add":
		// add.go faylida joylashgan
		addRule()
	case "--help", "-h":
		fmt.Print(`novda rules — iptables qoidalari bilan ishlash

SUBBUYRUQLAR:
  view    hozirgi qoidalarni ko'rsatadi
  add     yangi qoida qo'shishga yordam beradi
`)
	default:
		fmt.Printf("noma'lum subbuyruq: %q\n", args[0])
		os.Exit(1)
	}
}

// viewRules tizimdagi "iptables" buyrug'ini chaqirib, natijani o'qish
// oson bo'lgan jadval ko'rinishida qayta chiqaradi.
func viewRules() {
	// "-L"  : barcha chain'lardagi (INPUT/OUTPUT/FORWARD) qoidalarni ro'yxatlash
	// "-n"  : IP/portlarni nomga aylantirmasdan raqam holida ko'rsatish (tezroq, aniqroq)
	// "-v"  : batafsil rejim — paket/bayt hisoblagichlari, interfeys nomi
	// "--line-numbers" : har bir qoida oldiga tartib raqamini qo'shadi
	//                    (bu raqam keyinchalik qoidani o'chirishda kerak bo'ladi)
	cmd := exec.Command("iptables", "-L", "-n", "-v", "--line-numbers")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("xato: iptables ma'lumotini olib bo'lmadi.")
		fmt.Println("sabab:", err)
		fmt.Println("eslatma: bu buyruq odatda root huquqi talab qiladi — 'sudo novda rules view' deb urinib ko'ring")
		os.Exit(1)
	}

	printFormattedRules(string(output))
}

// printFormattedRules xom iptables chiqishini chain'larga ajratib,
// har birini sarlavha bilan chiroyli chiqaradi.
func printFormattedRules(raw string) {
	scanner := bufio.NewScanner(strings.NewReader(raw))
	currentChain := ""

	for scanner.Scan() {
		line := scanner.Text()

		// "Chain INPUT (policy ACCEPT ...)" kabi qatorlarni aniqlaymiz
		if strings.HasPrefix(line, "Chain ") {
			currentChain = line
			fmt.Println()
			fmt.Println("===", currentChain, "===")
			continue
		}

		// Ustun sarlavhasi qatorini ("num pkts bytes target ...") o'tkazib yuboramiz,
		// chunki uni o'zimiz chiroyliroq ko'rinishda qayta yasaymiz
		if strings.HasPrefix(strings.TrimSpace(line), "num") {
			continue
		}

		// Bo'sh qatorlarni tashlab ketamiz
		if strings.TrimSpace(line) == "" {
			continue
		}

		fmt.Println(" ", line)
	}

	if currentChain == "" {
		fmt.Println("hech qanday qoida topilmadi (yoki iptables bo'sh).")
	}
}
