<script setup lang="ts">
import { ref, computed, onMounted, inject } from 'vue';
import { authService, pengantinService, transaksiService, Pengantin, User } from '../../services/api';

const refreshWeddingData = inject<() => Promise<void>>('refreshWeddingData', () => Promise.resolve());
const user: User = authService.getUser() || { name: 'Pengantin', username: 'admin', id_user: '' };

const isLoading = ref(true);
const isSubmitting = ref(false);
const successMessage = ref('');
const errorMessage = ref('');
const targetTabunganInput = ref<number | string>('');
const targetLoadError = ref('');

const formatRupiah = (value: number | string) => {
  const n = Number(value);
  if (!Number.isFinite(n)) return '-';
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0
  }).format(n);
};

const targetPreview = computed(() => {
  if (targetTabunganInput.value === '' || targetTabunganInput.value === null) return '';
  const n = Number(targetTabunganInput.value);
  if (!Number.isFinite(n) || n <= 0) return '';
  return formatRupiah(n);
});

const profil = ref<Pengantin>({
  id: '',
  id_user: user?.id_user ? String(user.id_user) : '',
  calon_pengantin_pria: '',
  calon_pengantin_wanita: '',
  tanggal_pernikahan: '',
  Lokasi: ''
});

const loadProfil = async () => {
  isLoading.value = true;
  errorMessage.value = '';
  targetLoadError.value = '';
  try {
    const currentIdUser = user?.id_user;
    const [data, goalRes] = await Promise.all([
      pengantinService.getPengantin(currentIdUser),
      transaksiService.getTargetTabungan(currentIdUser).catch((err: any) => {
        console.warn('Gagal memuat target tabungan di akun-index:', err);
        targetLoadError.value = err?.message || 'Target tabungan belum dapat dimuat dari server.';
        return null;
      })
    ]);
    if (data) {
      profil.value = {
        id: data.id ? String(data.id) : '',
        id_user: data.id_user ? String(data.id_user) : (currentIdUser ? String(currentIdUser) : ''),
        calon_pengantin_pria: data.calon_pengantin_pria || '',
        calon_pengantin_wanita: data.calon_pengantin_wanita || '',
        tanggal_pernikahan: data.tanggal_pernikahan || '',
        Lokasi: data.Lokasi || (data as any).lokasi || ''
      };
    } else {
      profil.value = {
        id: '',
        id_user: currentIdUser ? String(currentIdUser) : '',
        calon_pengantin_pria: '',
        calon_pengantin_wanita: '',
        tanggal_pernikahan: '',
        Lokasi: ''
      };
    }
    targetTabunganInput.value = goalRes !== null && goalRes > 0 ? goalRes : '';
  } catch (err: any) {
    console.error('Gagal mengambil data pernikahan:', err);
    errorMessage.value = 'Gagal memuat data dari server. Silakan coba lagi.';
  } finally {
    isLoading.value = false;
  }
};

const handleSimpan = async () => {
  errorMessage.value = '';
  successMessage.value = '';

  if (!profil.value.calon_pengantin_pria && !profil.value.calon_pengantin_wanita) {
    errorMessage.value = 'Mohon isi setidaknya salah satu nama calon pengantin!';
    return;
  }

  const rawTarget = targetTabunganInput.value;
  const parsedTarget = rawTarget === '' || rawTarget === null ? 0 : Number(rawTarget);
  if (!Number.isFinite(parsedTarget) || parsedTarget < 0) {
    errorMessage.value = 'Target tabungan harus berupa angka nol atau lebih besar.';
    return;
  }

  isSubmitting.value = true;
  try {
    if (user?.id_user) {
      profil.value.id_user = String(user.id_user);
    }
    const res = await pengantinService.savePengantin(profil.value);
    if (res && res.status === 'success') {
      if (res.data?.id) {
        profil.value.id = String(res.data.id);
      }

      let goalSaveErr = '';
      try {
        const goalRes = await transaksiService.saveTargetTabungan(parsedTarget, profil.value.id_user);
        if (goalRes && goalRes.status === 'error') {
          goalSaveErr = goalRes.message || 'Gagal menyimpan target tabungan.';
        } else {
          targetLoadError.value = '';
        }
      } catch (goalErr: any) {
        goalSaveErr = goalErr?.message || 'Gagal menyimpan target tabungan ke server.';
      }

      await refreshWeddingData();

      if (goalSaveErr) {
        errorMessage.value = `Data pernikahan tersimpan, tetapi target tabungan gagal disimpan: ${goalSaveErr}`;
      } else {
        successMessage.value = 'Data pernikahan dan target tabungan berhasil disimpan!';
        setTimeout(() => {
          successMessage.value = '';
        }, 4000);
      }
    } else {
      errorMessage.value = res?.message || 'Gagal menyimpan data pernikahan.';
    }
  } catch (err: any) {
    console.error('Error saat menyimpan data:', err);
    errorMessage.value = err?.message || 'Terjadi kesalahan saat menyimpan data.';
  } finally {
    isSubmitting.value = false;
  }
};

onMounted(() => {
  loadProfil();
});
</script>

<template>
  <div class="shadcn-card p-3 p-sm-4 account-card">
    <div class="mb-4 pb-3 border-bottom">
      <h2 class="h4 fw-bold mb-1 text-dark">
        <i class="bi bi-hearts text-primary me-2" aria-hidden="true"></i>Data Pernikahan
      </h2>
      <p class="text-secondary small mb-0">Isi informasi calon pengantin, tanggal, dan lokasi acara pernikahan</p>
    </div>

    <div v-if="successMessage" class="alert alert-success alert-dismissible fade show d-flex align-items-center mb-4" role="alert">
      <i class="bi bi-check-circle-fill me-2 fs-5" aria-hidden="true"></i>
      <div>{{ successMessage }}</div>
      <button type="button" class="btn-close" @click="successMessage = ''" aria-label="Tutup notifikasi"></button>
    </div>

    <div v-if="errorMessage" class="alert alert-danger alert-dismissible fade show d-flex justify-content-between align-items-center gap-2 mb-4" role="alert">
      <div class="d-flex align-items-center">
        <i class="bi bi-exclamation-triangle-fill me-2 fs-5" aria-hidden="true"></i>
        <span>{{ errorMessage }}</span>
      </div>
      <div class="d-flex align-items-center gap-2">
        <button type="button" class="btn btn-sm btn-shadcn-outline" @click="loadProfil">Muat Ulang</button>
        <button type="button" class="btn-close position-static" @click="errorMessage = ''" aria-label="Tutup pesan error"></button>
      </div>
    </div>

    <div v-if="isLoading" class="text-center py-5">
      <div class="spinner-border text-primary" role="status">
        <span class="visually-hidden">Memuat data...</span>
      </div>
      <p class="text-secondary small mt-2 mb-0">Memuat data pernikahan...</p>
    </div>

    <form v-else @submit.prevent="handleSimpan" class="row g-3">
      <div class="col-12 col-md-6">
        <label for="akun-pria" class="form-label small fw-semibold">
          <i class="bi bi-person-fill text-primary me-1" aria-hidden="true"></i>Nama Calon Pengantin Pria
          <span class="text-danger">*</span>
        </label>
        <input
          id="akun-pria"
          type="text"
          class="form-control"
          placeholder="Contoh: Fuad"
          v-model="profil.calon_pengantin_pria"
        />
      </div>
      <div class="col-12 col-md-6">
        <label for="akun-wanita" class="form-label small fw-semibold">
          <i class="bi bi-person-fill text-primary me-1" aria-hidden="true"></i>Nama Calon Pengantin Wanita
          <span class="text-danger">*</span>
        </label>
        <input
          id="akun-wanita"
          type="text"
          class="form-control"
          placeholder="Contoh: Yuli"
          v-model="profil.calon_pengantin_wanita"
        />
      </div>
      <div class="col-12 col-md-6">
        <label for="akun-tanggal" class="form-label small fw-semibold">
          <i class="bi bi-calendar-heart me-1 text-primary" aria-hidden="true"></i>Tanggal Pernikahan
        </label>
        <input id="akun-tanggal" type="date" class="form-control" v-model="profil.tanggal_pernikahan" />
      </div>
      <div class="col-12 col-md-6">
        <label for="akun-lokasi" class="form-label small fw-semibold">
          <i class="bi bi-geo-alt-fill me-1 text-primary" aria-hidden="true"></i>Lokasi / Kota Acara
        </label>
        <input
          id="akun-lokasi"
          type="text"
          class="form-control"
          placeholder="Contoh: Jakarta"
          v-model="profil.Lokasi"
        />
      </div>
      <div class="col-12">
        <label for="akun-target-tabungan" class="form-label small fw-semibold">
          <i class="bi bi-bullseye me-1 text-primary" aria-hidden="true"></i>Target Tabungan Pernikahan (Rp)
        </label>
        <div class="input-group">
          <span class="input-group-text fw-semibold text-secondary bg-light">Rp</span>
          <input
            id="akun-target-tabungan"
            type="number"
            class="form-control"
            placeholder="Contoh: 50000000"
            min="0"
            step="any"
            v-model="targetTabunganInput"
          />
        </div>
        <div v-if="targetLoadError" class="form-text text-danger mt-1">
          <i class="bi bi-exclamation-triangle-fill me-1" aria-hidden="true"></i>{{ targetLoadError }}
        </div>
        <div v-else-if="targetPreview" class="form-text text-secondary mt-1">
          Target tersimpan: <strong class="text-dark">{{ targetPreview }}</strong>. Progresnya dapat dipantau di menu Tabungan dan Dashboard. Kosongkan atau isi 0 untuk menonaktifkan target.
        </div>
        <div v-else class="form-text text-secondary mt-1">
          Opsional. Isi nominal target untuk memantau persentase tabungan di menu Tabungan dan Dashboard.
        </div>
      </div>
      <div class="col-12 d-flex flex-column flex-sm-row justify-content-between align-items-stretch align-items-sm-center gap-2 mt-3 pt-3 border-top account-footer">
        <small class="text-secondary text-center text-sm-start">
          <i class="bi bi-shield-lock me-1" aria-hidden="true"></i>Data disimpan untuk akun: <strong>{{ user.name || user.username }}</strong>
        </small>
        <button
          type="submit"
          class="btn btn-primary px-4 account-submit"
          :disabled="isSubmitting"
        >
          <span v-if="isSubmitting" class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>
          <i v-else class="bi bi-save me-1" aria-hidden="true"></i>
          {{ isSubmitting ? 'Menyimpan...' : 'Simpan Data' }}
        </button>
      </div>
    </form>
  </div>
</template>

<style scoped>
.account-card .form-control {
  min-height: 44px;
  font-size: 16px;
}

.account-submit {
  min-height: 44px;
}

@media (max-width: 575.98px) {
  .account-footer {
    position: sticky;
    bottom: 0;
    background: #ffffff;
    padding-bottom: 0.25rem;
  }

  .account-submit {
    width: 100%;
  }
}
</style>
