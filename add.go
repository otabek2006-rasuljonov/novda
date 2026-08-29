package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
)

// addRule foydalanuvchidan oddiy savollar orqali ma'lumot yig'adi,
// so'ng shu ma'lumotdan to'g'ri iptables buyrug'ini avtomatik yasaydi.
func addRule() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("NOVDA — yangi qoida qo'shish")
	fmt.Println("(har bir savolga javob bering, Enter bosing)")
	fmt.Println()

	// 1-savol: qaysi IP manzil uchun qoida qo'yamiz
	ip := askIP(reader)

	// 2-savol: bu IP uchun trafikni ruxsat beramizmi yoki bloklaymizmi
	action := askChoice(reader, "Bu IP uchun nima qilamiz?", []string{"ruxsat berish (allow)", "bloklash (block)"})
	target := "ACCEPT"
	if strings.Contains(action, "block") {
		target = "DROP"
	}

	// 3-savol: yo'nalish — bu IP dan keladigan trafikmi, yoki shu IP ga ketadigan trafikmi
	direction := askChoice(reader, "Yo'nalish qaysi?", []string{"kiruvchi (bu IP dan serverga)", "chiquvchi (serverdan bu IP ga)"})
	chain := "INPUT"
	flag := "-s" // source — kiruvchi trafik uchun manba IP tekshiriladi
	if strings.HasPrefix(direction, "chiquvchi") {
		chain = "OUTPUT"
		flag = "-d" // destination — chiquvchi trafik uchun manzil IP tekshiriladi
	}

	// 4-savol (ixtiyoriy): port ko'rsatilsinmi
	port := askOptionalPort(reader)

	// Yig'ilgan javoblardan iptables buyrug'ini quramiz
	args := []string{"-A", chain, flag, ip}
	if port != "" {
		args = append(args, "-p", "tcp", "--dport", port)
	}
	args = append(args, "-j", target)

	command := "iptables " + strings.Join(args, " ")

	fmt.Println()
	fmt.Println("Tayyor bo'ldi. Quyidagi buyruq ishlatiladi:")
	fmt.Println()
	fmt.Println(" ", command)
	fmt.Println()
	explainCommand(chain, flag, ip, port, target)

	confirm := askChoice(reader, "Shu qoidani hoziroq qo'llash kerakmi?", []string{"ha, qo'lla", "yo'q, faqat ko'rsatib qo'y"})
	if strings.HasPrefix(confirm, "yo'q") {
		fmt.Println("Hech narsa o'zgartirilmadi. Buyruqni o'zingiz qo'lda ishlatishingiz mumkin.")
		return
	}

	cmd := exec.Command("iptables", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("xato: qoidani qo'llab bo'lmadi.")
		fmt.Println("sabab:", err)
		if len(out) > 0 {
			fmt.Println("iptables javobi:", string(out))
		}
		fmt.Println("eslatma: bu amal root huquqi talab qiladi — 'sudo novda rules add' deb urinib ko'ring")
		os.Exit(1)
	}
	fmt.Println("Qoida muvaffaqiyatli qo'llandi.")
}

// askIP foydalanuvchidan IP manzil so'raydi va uni tekshiradi.
// Noto'g'ri format kiritilsa, qayta so'raydi.
func askIP(reader *bufio.Reader) string {
	for {
		fmt.Print("Qaysi IP manzil uchun qoida qo'yamiz? (masalan 203.0.113.5): ")
		line, err := reader.ReadString('\n')
		ip := strings.TrimSpace(line)

		if net.ParseIP(ip) != nil {
			return ip
		}
		if err == io.EOF {
			fmt.Println("\nkirish tugadi, dastur to'xtatildi.")
			os.Exit(1)
		}
		fmt.Println("  bu to'g'ri IP manzil emas, qaytadan kiriting")
	}
}

// askOptionalPort ixtiyoriy port so'raydi — bo'sh qoldirsa, cheklov qo'yilmaydi
func askOptionalPort(reader *bufio.Reader) string {
	fmt.Print("Faqat ma'lum port uchunmi? (masalan 22, yoki bo'sh qoldiring = barcha portlar): ")
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

// askChoice raqamlangan variantlarni ko'rsatadi va foydalanuvchi tanlovini qaytaradi
func askChoice(reader *bufio.Reader, question string, options []string) string {
	for {
		fmt.Println(question)
		for i, opt := range options {
			fmt.Printf("  %d) %s\n", i+1, opt)
		}
		fmt.Print("tanlang (raqam): ")
		line, err := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		for i, opt := range options {
			if line == fmt.Sprintf("%d", i+1) {
				return opt
			}
		}
		if err == io.EOF {
			fmt.Println("\nkirish tugadi, dastur to'xtatildi.")
			os.Exit(1)
		}
		fmt.Println("  noto'g'ri tanlov, qaytadan urinib ko'ring")
	}
}

// explainCommand yasalgan buyruqdagi har bir qismni foydalanuvchiga tushuntiradi
func explainCommand(chain, flag, ip, port, target string) {
	fmt.Println("Buyruqning qismlari:")
	fmt.Println("  -A", chain, "   → qoida", chain, "zanjiriga qo'shiladi (mavjudlarni o'chirmaydi)")
	if flag == "-s" {
		fmt.Println("  -s", ip, " → manba (source) shu IP bo'lsa")
	} else {
		fmt.Println("  -d", ip, " → manzil (destination) shu IP bo'lsa")
	}
	if port != "" {
		fmt.Println("  -p tcp        → faqat TCP protokoli uchun")
		fmt.Println("  --dport", port, "  → faqat shu port uchun")
	}
	fmt.Println("  -j", target, "     →", map[string]string{"ACCEPT": "trafikka ruxsat beriladi", "DROP": "trafik bloklanadi"}[target])
	fmt.Println()
}
