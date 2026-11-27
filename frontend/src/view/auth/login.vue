<script setup lang='ts'>
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { authService } from '../../services/api';
import { hashMD5 } from '../../utils/md5';

const router = useRouter();

// State form login
const username = ref('');
const password = ref('');
const loading = ref(false);
const errorMessage = ref('');

// Computed helper untuk validasi form sebelum dikirim
const isFormIncomplete = computed(() => !username.value.trim() || !password.value.trim());

/**
 * Menangani pengiriman form login dengan password yang di-hash MD5.
 */
const handleLogin = async () => {
    if (isFormIncomplete.value) {
        errorMessage.value = 'Username dan Password wajib diisi!';
        return;
    }

    loading.value = true;
    errorMessage.value = '';

    try {
        // Hash password menggunakan algoritma MD5 sebelum transmisi jaringan
        const hashedPassword = hashMD5(password.value.trim());

        const result = await authService.login({
            username: username.value.trim(),
            password: hashedPassword,
        });

        if (result.status === 'success') {
            router.push('/dashboard');
        } else {
            errorMessage.value = result.message || 'Login gagal, periksa kembali username dan password Anda.';
        }
    } catch (error) {
        errorMessage.value = 'Terjadi kesalahan pada server atau koneksi jaringan.';
        console.error('[AUTH_LOGIN_ERROR] Gagal melakukan autentikasi:', error);
    } finally {
        loading.value = false;
    }
};
</script>

<template>
  <div class="min-vh-100 w-100 d-flex align-items-center justify-content-center p-3 p-sm-4 login-wrapper">
    <div class="card border-0 rounded-4 shadow-sm login-card" style="width: 100%; max-width: 420px; overflow: hidden;">
      <!-- Header Logo (1 Warna Violet Monokromatik) -->
      <div class="card-header bg-white border-bottom py-3 px-4">
        <h5 class="fw-bold text-primary mb-0 d-flex align-items-center gap-2">
          <i class="bi bi-heart-fill text-primary fs-5"></i>
          <span>Wedding Planner</span>
        </h5>
      </div>
      <div class="card-body p-3 p-sm-4">
        <h4 class="card-title fw-bold mb-3 text-dark">Login</h4>
        <div v-if="errorMessage" class="alert alert-danger py-2 small" role="alert">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleLogin">
          <div class="form-floating mb-3">
            <input 
              type="text" 
              v-model="username" 
              class="form-control" 
              id="floatingInput" 
              placeholder="username" 
              autocomplete="username"
              required
            >
            <label for="floatingInput">Username</label>
          </div>
          <div class="form-floating mb-3">
            <input 
              type="password" 
              v-model="password" 
              class="form-control" 
              id="floatingPassword" 
              placeholder="password" 
              autocomplete="current-password"
              required
            >
            <label for="floatingPassword">Password</label>
          </div>
          <button type="submit" class="btn btn-primary rounded-4 w-100 py-2 fw-semibold shadow-sm" :disabled="loading">
            <span v-if="loading" class="spinner-border spinner-border-sm me-2"></span>
            {{ loading ? 'Memproses...' : 'Login' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-wrapper {
  background: linear-gradient(135deg, #fbf9ff 0%, #ede5fd 50%, #f3effe 100%);
}

.login-card {
  box-shadow: 0 10px 30px rgba(124, 58, 237, 0.08) !important;
  border: 1px solid #ede5fd !important;
}
</style>