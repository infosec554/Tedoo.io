#!/bin/bash

# ==========================================
# GITHUB SECRETS SETUP SCRIPT
# ==========================================

echo "🚀 GitHub Secrets-ni sozlashni boshlaymiz..."

# GitHub CLI login holatini tekshirish
if ! gh auth status >/dev/null 2>&1; then
    echo "❌ Xato: Avval 'gh auth login' buyrug'ini ishga tushirib, GitHub-ga kiring."
    exit 1
fi

read -p "🔹 Docker Hub Username: " D_USER
read -sp "🔹 Docker Hub Access Token (yoki Password): " D_TOKEN
echo ""

# 1. Docker Username qo'shish
echo "⏳ DOCKERHUB_USERNAME sozlanmoqda..."
echo "$D_USER" | gh secret set DOCKERHUB_USERNAME

# 2. Docker Token qo'shish
echo "⏳ DOCKERHUB_TOKEN sozlanmoqda..."
echo "$D_TOKEN" | gh secret set DOCKERHUB_TOKEN

# 3. Kubeconfig qo'shish
if [ -f "$HOME/.kube/config" ]; then
    echo "⏳ KUBE_CONFIG (~/.kube/config dan) sozlanmoqda..."
    gh secret set KUBE_CONFIG < "$HOME/.kube/config"
else
    echo "⚠️ Ogohlantirish: ~/.kube/config topilmadi. K8s deployment ishlamasligi mumkin."
fi

echo -e "\n✅ Barcha Secret-lar muvaffaqiyatli qo'shildi!"
echo "🔄 Endi GitHub-da xato bergan 'Action'ga kirib 'Re-run all jobs' tugmasini bosing."
