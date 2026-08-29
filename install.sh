#!/usr/bin/env bash
set -e
# set -e: skriptdagi istalgan buyruq xato bersa, darhol to'xtaydi
# (yarim o'rnatilgan holatda qolib ketmaslik uchun)

REPO="otabek2006-rasuljonov/novda"
INSTALL_DIR="/usr/local/bin"

# --- 1-qadam: operatsion tizimni aniqlash ---
# "uname -s" tizim nomini qaytaradi: Linux, Darwin (macOS), yoki boshqa
OS_RAW="$(uname -s)"
case "$OS_RAW" in
  Linux)  OS="linux" ;;
  Darwin) OS="darwin" ;;
  *)
    echo "Kechirasiz, '$OS_RAW' hozircha qo'llab-quvvatlanmaydi (faqat Linux va macOS)."
    exit 1
    ;;
esac

# --- 2-qadam: protsessor arxitekturasini aniqlash ---
# "uname -m" arxitektura nomini qaytaradi: x86_64, aarch64, arm64 va h.k.
ARCH_RAW="$(uname -m)"
case "$ARCH_RAW" in
  x86_64|amd64)   ARCH="amd64" ;;
  arm64|aarch64)  ARCH="arm64" ;;
  *)
    echo "Kechirasiz, '$ARCH_RAW' arxitekturasi qo'llab-quvvatlanmaydi."
    exit 1
    ;;
esac

BINARY_NAME="novda-${OS}-${ARCH}"
DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${BINARY_NAME}"

echo "Aniqlandi: ${OS}/${ARCH}"
echo "Yuklab olinmoqda: ${DOWNLOAD_URL}"

# --- 3-qadam: faylni yuklab olish ---
# -f  : server xato qaytarsa (masalan 404), jimgina to'xtaydi (chalkash HTML chiqarmaydi)
# -sS : -s jim rejim (progress bar yo'q), -S esa xato bo'lsa xabarni ko'rsatadi
# -L  : agar URL boshqa manzilga yo'naltirilsa (redirect), uni kuzatib boradi
# -o  : natijani shu faylga saqlaydi
TMP_FILE="$(mktemp)"
curl -fsSL -o "$TMP_FILE" "$DOWNLOAD_URL"

# --- 4-qadam: bajariladigan qilib belgilash va joylashtirish ---
chmod +x "$TMP_FILE"

# /usr/local/bin odatda root huquqisiz yozib bo'lmaydi,
# shuning uchun kerak bo'lsa sudo ishlatamiz
if [ -w "$INSTALL_DIR" ]; then
  mv "$TMP_FILE" "${INSTALL_DIR}/novda"
else
  echo "Root huquqi kerak (${INSTALL_DIR} ga yozish uchun) — sudo so'raladi:"
  sudo mv "$TMP_FILE" "${INSTALL_DIR}/novda"
fi

echo ""
echo "NOVDA muvaffaqiyatli o'rnatildi!"
echo "Sinab ko'ring: novda --help"
