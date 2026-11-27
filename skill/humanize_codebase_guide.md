# 🧠 Skill & Standard Guide: Humanizing Code for Maintainers
> **Tujuan**: Menjadikan *codebase* (Vue.js, TypeScript, Bootstrap, Golang) dapat dibaca seperti bahasa manusia, sehingga developer baru atau "pewaris kode" dapat memahami alur bisnis dan maksud teknis tanpa perlu menebak-nebak.

---

## 📐 1. Prinsip Utama "Humanize Code"

1. **Self-Documenting Code over Heavy Comments**: Nama variabel dan fungsi harus menceritakan *apa* yang terjadi.
2. **Explain "Why", Not "What"**: Komentar hanya ditulis untuk menjelaskan *alasan* keputusan bisnis/teknis, bukan mengulang sintaks.
3. **Domain-Driven Naming**: Gunakan istilah bisnis asli, bukan singkatan teknis yang samar.
4. **Context Injection**: Tambahkan konteks eksplisit pada penanganan error dan manipulasi state.

---

## 🟢 2. Vue.js (Composition API & Template)

### Problem
Sering kali *template* Vue dipenuhi ekspresi logika yang panjang dan nama variabel abstrak (`v-if="x && y.length > 0"`).

### Standard & Humanization Rules
* **Pindahkan Logika Template ke Computed**: Template HTML hanya boleh berisi variabel boolean deskriptif.
* **Gunakan Explicit Event Handler**: Hindari inline statement kompleks di `@click`.

### 💡 Contoh Transformasi

#### ❌ Sebelum (Robotic / Ambigu)
```vue
<template>
  <div v-if="u && u.st === 1 && items.length > 0">
    <button @click="st = 2; send()">Proc</button>
  </div>
</template>

<script setup>
import { ref } from 'vue'
const u = ref(null)
const items = ref([])
const st = ref(0)
function send() { /* ... */ }
</script>
```

#### ✅ Sesudah (Humanized)
```vue
<template>
  <!-- Menampilkan area checkout hanya jika pembeli aktif dan keranjang tidak kosong -->
  <div v-if="isCheckoutReady">
    <button @click="handleProcessCheckout">
      Proses Pembayaran
    </button>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const currentUser = ref(null)
const cartItems = ref([])
const checkoutStatus = ref('IDLE') // 'IDLE' | 'PROCESSING' | 'COMPLETED'

// Humanized Computed: Membaca kondisi bisnis dengan jelas
const isUserActive = computed(() => currentUser.value?.status === 'ACTIVE')
const isCartNotEmpty = computed(() => cartItems.value.length > 0)
const isCheckoutReady = computed(() => isUserActive.value && isCartNotEmpty.value)

// Explicit Action Handler
async function handleProcessCheckout() {
  checkoutStatus.value = 'PROCESSING'
  await sendCheckoutPayload()
}
</script>
```

---

## 🔷 3. TypeScript (Types & Interfaces)

### Problem
Tipe data yang menggunakan `any`, tipe generik yang ambigu (`T`, `U`), atau nama interface bertumpuk tanpa konteks domain bisnis.

### Standard & Humanization Rules
* **Domain-Specific Type Aliases**: Berikan nama yang bermakna pada tipe bawaan (misal `type OrderId = string`).
* **Self-Explanatory Interfaces**: Tambahkan komentar JSDoc ringkas untuk field yang berpotensi ambigu.
* **Avoid Implicit `any`**: Jangan biarkan *maintainer* menebak bentuk objek.

### 💡 Contoh Transformasi

#### ❌ Sebelum (Robotic / Ambigu)
```typescript
type Data = {
  id: string
  st: number
  meta: any
}

function proc(d: Data): boolean {
  return d.st === 2
}
```

#### ✅ Sesudah (Humanized)
```typescript
/** Identitas unik transaksi dari payment gateway */
type TransactionId = string

/** Status siklus hidup transaksi pembayaran */
type PaymentStatus = 'PENDING' | 'PAID' | 'REFUNDED' | 'FAILED'

interface PaymentTransaction {
  id: TransactionId
  status: PaymentStatus
  /** Metadata tambahan dari vendor (Stripe/Midtrans) */
  gatewayPayload: Record<string, unknown>
}

/**
 * Memeriksa apakah transaksi sudah menyelesaikan pembayaran.
 */
function isPaymentCompleted(transaction: PaymentTransaction): boolean {
  return transaction.status === 'PAID'
}
```

---

## 💜 4. Bootstrap (HTML & CSS Layouts)

### Problem
Penumpukan *utility classes* (*class soup*) yang membuat struktur komponen HTML sulit dibaca (`class="d-flex align-items-center p-3 mb-2 bg-light text-dark rounded shadow-sm"`).

### Standard & Humanization Rules
* **Group Utility Classes**: Kelompokkan kelas berdasarkan perannya (Layout $\rightarrow$ Spacing $\rightarrow$ Visual).
* **Structural Comments**: Beri tanda pada blok HTML utama menggunakan komentar layout.

### 💡 Contoh Transformasi

#### ❌ Sebelum (Class Soup)
```html
<div class="d-flex justify-content-between align-items-center p-3 bg-white rounded shadow-sm border-start border-4 border-primary mt-3">
  <span class="fw-bold text-dark">Total</span>
  <span class="fs-4 text-primary font-monospace">Rp 150.000</span>
</div>
```

#### ✅ Sesudah (Humanized & Organized)
```html
<!-- Component Card: Summary Total Harga -->
<div 
  class="
    /* Layout & Alignment */
    d-flex justify-content-between align-items-center 
    /* Spacing & Sizing */
    p-3 mt-3 
    /* Visual & Theme */
    bg-white rounded shadow-sm border-start border-4 border-primary
  "
>
  <!-- Label Utama -->
  <span class="fw-bold text-dark">Total Pembayaran</span>
  
  <!-- Value Output -->
  <span class="fs-4 text-primary font-monospace">Rp 150.000</span>
</div>
```

---

## 🔵 5. Golang (Backend & Concurrency)

### Problem
Error handling standar Golang (`if err != nil`) sering kali ditulis tanpa pesan konteks, dan penggunaan *goroutines* / *struct* yang tidak terdokumentasi dengan baik.

### Standard & Humanization Rules
* **Enrich Error Context**: Jangan hanya `return err`. Bungkus error dengan `fmt.Errorf("konteks alur: %w", err)`.
* **Explicit Struct Field Tagging**: Dokumentasikan field yang relevan untuk JSON/Database.
* **Goroutine/Channel Documentation**: Jelaskan mengapa concurrency dibutuhkan pada fungsi tersebut.

### 💡 Contoh Transformasi

#### ❌ Sebelum (Robotic)
```go
func (s *Service) Save(u *User) error {
    err := s.db.Create(u).Error
    if err != nil {
        return err
    }
    go s.sendMail(u.Email)
    return nil
}
```

#### ✅ Sesudah (Humanized)
```go
// Save User mendaftarkan pengguna baru ke database dan memicu email verifikasi.
func (s *UserService) SaveUser(user *UserProfile) error {
    // 1. Simpan data user ke database utama
    err := s.repository.CreateUser(user)
    if err != nil {
        // Humanizing Error: Pewaris kode tahu persis titik kegagalannya
        return fmt.Errorf("gagal menyimpan data user (%s) ke database: %w", user.ID, err)
    }

    // 2. Kirim email verifikasi secara asynchronous agar tidak mengendalikan response time API
    go func(email string) {
        if err := s.mailer.SendWelcomeEmail(email); err != nil {
            // Log error tanpa menghentikan flow utama
            log.Printf("[BACKGROUND_JOB] Gagal mengirim email verifikasi ke %s: %v", email, err)
        }
    }(user.Email)

    return nil
}
```

---

## 📋 6. Checklist Ringkas untuk Developer/Reviewer

Saat menulis atau me-review kode, tanyakan 4 hal ini pada diri sendiri:

- [ ] **Nama Variable/Fungsi**: Bisakah developer magang memahami variabel ini tanpa perlu inspect isinya?
- [ ] **Error Context (Golang)**: Apakah pesan error menceritakan *siapa* dan *apa* yang gagal?
- [ ] **Computed/Logic (Vue)**: Apakah ada ekspresi `&&` atau `||` bertumpuk di dalam tag HTML? (Jika ada, ubah ke computed).
- [ ] **Type Explicit (TypeScript)**: Apakah ada penggunaan `any` yang tersembunyi?

---
*Dokumen ini dibuat untuk menjadi standar penulisan kode tim internal agar keberlanjutan proyek (maintenance) tetap berjalan mulus.*