<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { authService, TamuServices, Tamu, User } from '../../services/api';
import { useDialogA11y } from '../../composables/useDialogA11y';

const user = ref<User | null>(authService.getUser());
const isLoading = ref(true);
const fetchError = ref('');
const actionError = ref('');

const daftarTamu = ref<Tamu[]>([]);
const showModal = ref(false);
const modalRef = ref<HTMLElement | null>(null);
const isSubmitting = ref(false);
const errorMessage = ref('');
const editingId = ref<string | null>(null);

const deletingId = ref<string | null>(null);
const confirmTarget = ref<Tamu | null>(null);
const confirmDialogRef = ref<HTMLElement | null>(null);
const isConfirmOpen = ref(false);

const emptyForm = () => ({
  nama_tamu: '',
  kategori: '',
  kontak: '',
  konfirmasi: 'Pending' as 'Hadir' | 'Tidak Hadir' | 'Pending'
});

const form = ref(emptyForm());

const closeModal = () => {
  if (isSubmitting.value) return;
  showModal.value = false;
};

const closeConfirm = () => {
  if (deletingId.value !== null) return;
  isConfirmOpen.value = false;
  confirmTarget.value = null;
};

useDialogA11y(showModal, closeModal, modalRef);
useDialogA11y(isConfirmOpen, closeConfirm, confirmDialogRef);

const fetchtamu = async (showLoading = true) => {
  if (showLoading) isLoading.value = true;
  fetchError.value = '';
  user.value = authService.getUser();
  try {
    const data = await TamuServices.getTamu(user.value?.id_user);
    const uid = String(user.value?.id_user || '').trim().toLowerCase();
    // Enforce account isolation on client in case legacy backend returns un-scoped rows.
    daftarTamu.value = uid
      ? data.filter((item) => String(item.id_user || '').trim().toLowerCase() === uid)
      : data;
  } catch (error) {
    console.error('Gagal memuat data tamu:', error);
    fetchError.value = 'Gagal memuat data tamu. Periksa koneksi lalu coba lagi.';
  } finally {
    if (showLoading) isLoading.value = false;
  }
};

const openCreateModal = () => {
  editingId.value = null;
  form.value = emptyForm();
  errorMessage.value = '';
  showModal.value = true;
};

const openEditModal = (tamu: Tamu) => {
  if (tamu.id === undefined || tamu.id === null) return;
  editingId.value = String(tamu.id);
  form.value = {
    nama_tamu: String(tamu.nama_tamu || ''),
    kategori: String(tamu.kategori || ''),
    kontak: String(tamu.kontak ?? ''),
    konfirmasi: tamu.konfirmasi || 'Pending'
  };
  errorMessage.value = '';
  showModal.value = true;
};

const handleSubmit = async () => {
  errorMessage.value = '';

  const nama = String(form.value.nama_tamu || '').trim();
  if (!nama) {
    errorMessage.value = 'Nama tamu tidak boleh kosong!';
    return;
  }

  isSubmitting.value = true;

  try {
    const currentUser = authService.getUser();
    const payload = {
      nama_tamu: nama,
      kategori: String(form.value.kategori || '').trim(),
      kontak: String(form.value.kontak ?? '').trim(),
      konfirmasi: form.value.konfirmasi,
      id_user: currentUser?.id_user
    };

    if (editingId.value) {
      const res = await TamuServices.updateTamu({
        id: editingId.value,
        ...payload
      });

      if (res && res.status === 'error') {
        errorMessage.value = res.message || 'Gagal menyimpan data tamu';
        return;
      }

      const index = daftarTamu.value.findIndex(t => String(t.id) === String(editingId.value));
      if (index !== -1) {
        daftarTamu.value[index] = {
          ...daftarTamu.value[index],
          ...payload
        };
      }
    } else {
      const res = await TamuServices.addTamu(payload);

      if (res && res.status === 'error') {
        errorMessage.value = res.message || 'Gagal menyimpan data tamu';
        return;
      }

      if (res && res.data) {
        daftarTamu.value.push({ ...res.data, id_user: res.data.id_user ?? payload.id_user });
      }
    }

    isSubmitting.value = false;
    closeModal();
    fetchtamu(false);
  } catch (error: any) {
    console.error('Error saat menyimpan data tamu:', error);
    errorMessage.value = error?.message || 'Terjadi kesalahan pada server saat menyimpan data.';
  } finally {
    isSubmitting.value = false;
  }
};

const askDelete = (tamu: Tamu) => {
  if (tamu.id === undefined || tamu.id === null) return;
  actionError.value = '';
  confirmTarget.value = tamu;
  isConfirmOpen.value = true;
};

const confirmDelete = async () => {
  const tamu = confirmTarget.value;
  if (!tamu || tamu.id === undefined || tamu.id === null) return;

  deletingId.value = String(tamu.id);
  actionError.value = '';
  try {
    const res = await TamuServices.deleteTamu(String(tamu.id));
    if (res && res.status === 'error') {
      actionError.value = res.message || 'Gagal menghapus tamu.';
      return;
    }
    daftarTamu.value = daftarTamu.value.filter((item) => String(item.id) !== String(tamu.id));
    deletingId.value = null;
    closeConfirm();
  } catch (error) {
    console.error('Gagal menghapus tamu:', error);
    actionError.value = 'Terjadi kesalahan saat menghapus tamu.';
  } finally {
    deletingId.value = null;
  }
};

onMounted(() => {
  fetchtamu();
});
</script>

<template>
  <div class="shadcn-card p-3 p-sm-4">
    <div class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-3 mb-4 pb-3 border-bottom">
      <div>
        <h2 class="h4 fw-bold mb-1 text-dark">
          <i class="bi bi-people-fill text-primary me-2" aria-hidden="true"></i>Daftar Tamu Undangan
        </h2>
        <p class="text-secondary small mb-0">
          Kelola daftar tamu keluarga, sahabat, dan status kehadiran khusus akun
          <strong class="text-primary">{{ user?.name || user?.username || 'Pengantin' }}</strong>
          <span v-if="user?.id_user" class="shadcn-badge shadcn-badge-neutral ms-1">ID: {{ user.id_user }}</span>
        </p>
      </div>
      <button type="button" class="btn btn-sm btn-primary px-3 tamu-add-btn" @click="openCreateModal">
        <i class="bi bi-person-plus me-1" aria-hidden="true"></i> Tambah Tamu
      </button>
    </div>

    <div v-if="actionError" class="alert alert-danger py-2 px-3 small d-flex justify-content-between align-items-center gap-2 mb-3" role="alert">
      <span>{{ actionError }}</span>
      <button type="button" class="btn-close" aria-label="Tutup pesan error" @click="actionError = ''"></button>
    </div>

    <div v-if="isLoading" class="text-center py-5 text-secondary">
      <div class="spinner-border spinner-border-sm text-primary mb-2" role="status"></div>
      <p class="small mb-0">Memuat data tamu...</p>
    </div>

    <div v-else-if="fetchError" class="alert alert-danger py-3 px-3 small d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2" role="alert">
      <span><i class="bi bi-exclamation-triangle-fill me-2" aria-hidden="true"></i>{{ fetchError }}</span>
      <button type="button" class="btn btn-sm btn-shadcn-outline" @click="fetchtamu(true)">Coba Lagi</button>
    </div>

    <div v-else-if="daftarTamu.length === 0" class="text-center py-5 text-secondary">
      <i class="bi bi-people fs-1 d-block mb-2 text-secondary" aria-hidden="true"></i>
      <p class="mb-0 fw-medium">Belum ada data tamu undangan.</p>
    </div>

    <div v-else>
      <div class="d-md-none d-flex flex-column gap-2">
        <div
          v-for="tamu in daftarTamu"
          :key="tamu.id || tamu.nama_tamu"
          class="shadcn-card p-3 d-flex flex-column gap-2"
        >
          <div class="d-flex justify-content-between align-items-start gap-2">
            <div class="flex-grow-1 overflow-hidden">
              <h3 class="h6 fw-bold text-dark mb-1 text-break">{{ tamu.nama_tamu }}</h3>
              <div class="d-flex flex-wrap align-items-center gap-2 small">
                <span class="shadcn-badge shadcn-badge-neutral">{{ tamu.kategori || '-' }}</span>
                <span
                  class="shadcn-badge"
                  :class="{
                    'shadcn-badge-success': tamu.konfirmasi === 'Hadir',
                    'shadcn-badge-danger': tamu.konfirmasi === 'Tidak Hadir',
                    'shadcn-badge-warning': tamu.konfirmasi === 'Pending'
                  }"
                >
                  {{ tamu.konfirmasi }}
                </span>
                <span v-if="tamu.id_user" class="shadcn-badge shadcn-badge-neutral" style="font-size: 0.68rem;">
                  ID: {{ tamu.id_user }}
                </span>
              </div>
            </div>
            <div v-if="tamu.kontak" class="flex-shrink-0">
              <a
                :href="'https://wa.me/' + tamu.kontak"
                target="_blank"
                rel="noopener noreferrer"
                class="btn btn-sm btn-outline-success d-inline-flex align-items-center gap-1"
                style="min-height: 44px; padding: 0 0.75rem;"
                title="Hubungi WhatsApp"
              >
                <i class="bi bi-whatsapp" aria-hidden="true"></i>
                <span>WA</span>
              </a>
            </div>
          </div>

          <div class="d-flex justify-content-end gap-2 pt-2 border-top">
            <button
              type="button"
              class="btn btn-outline-primary btn-sm px-3 d-inline-flex align-items-center gap-1"
              style="min-height: 44px;"
              @click="openEditModal(tamu)"
            >
              <i class="bi bi-pencil" aria-hidden="true"></i>
              <span>Ubah</span>
            </button>
            <button
              type="button"
              class="btn btn-outline-danger btn-sm px-3 d-inline-flex align-items-center gap-1"
              style="min-height: 44px;"
              @click="askDelete(tamu)"
            >
              <i class="bi bi-trash3" aria-hidden="true"></i>
              <span>Hapus</span>
            </button>
          </div>
        </div>
      </div>

      <div class="table-responsive d-none d-md-block border rounded-2">
        <table class="table table-shadcn table-hover align-middle mb-0">
          <thead>
            <tr>
              <th>ID User</th>
              <th>Nama Tamu</th>
              <th>Kategori</th>
              <th>Kontak (WA)</th>
              <th>Konfirmasi</th>
              <th class="text-end">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="tamu in daftarTamu" :key="tamu.id || tamu.nama_tamu">
              <td class="text-secondary small">{{ tamu.id_user || '-' }}</td>
              <td class="fw-semibold text-dark">{{ tamu.nama_tamu }}</td>
              <td><span class="shadcn-badge shadcn-badge-neutral">{{ tamu.kategori || '-' }}</span></td>
              <td>
                <a v-if="tamu.kontak" :href="'https://wa.me/' + tamu.kontak" target="_blank" rel="noopener noreferrer" class="text-decoration-none small text-success fw-medium">
                  <i class="bi bi-whatsapp me-1" aria-hidden="true"></i>{{ tamu.kontak }}
                </a>
                <span v-else class="text-secondary small">-</span>
              </td>
              <td>
                <span
                  class="shadcn-badge"
                  :class="{
                    'shadcn-badge-success': tamu.konfirmasi === 'Hadir',
                    'shadcn-badge-danger': tamu.konfirmasi === 'Tidak Hadir',
                    'shadcn-badge-warning': tamu.konfirmasi === 'Pending'
                  }"
                >
                  {{ tamu.konfirmasi }}
                </span>
              </td>
              <td class="text-end">
                <div class="d-inline-flex gap-1">
                  <button
                    type="button"
                    class="btn btn-outline-primary btn-icon-touch"
                    aria-label="Ubah tamu"
                    title="Ubah"
                    @click="openEditModal(tamu)"
                  >
                    <i class="bi bi-pencil" aria-hidden="true"></i>
                  </button>
                  <button
                    type="button"
                    class="btn btn-outline-danger btn-icon-touch"
                    aria-label="Hapus tamu"
                    title="Hapus"
                    @click="askDelete(tamu)"
                  >
                    <i class="bi bi-trash3" aria-hidden="true"></i>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div
      v-if="showModal"
      class="shadcn-modal-backdrop"
      @click.self="closeModal"
    >
      <div
        ref="modalRef"
        class="shadcn-modal-dialog p-3 p-sm-4"
        role="dialog"
        aria-modal="true"
        aria-labelledby="tamu-modal-title"
      >
        <div class="d-flex justify-content-between align-items-center mb-3 pb-2 border-bottom">
          <div class="d-flex align-items-center gap-2">
            <div class="shadcn-badge shadcn-badge-primary justify-content-center flex-shrink-0" style="width: 36px; height: 36px; padding: 0;">
              <i class="bi bi-people-fill fs-5" aria-hidden="true"></i>
            </div>
            <div>
              <h3 id="tamu-modal-title" class="h5 fw-bold mb-0 text-dark">
                {{ editingId ? 'Ubah Tamu Undangan' : 'Tambah Tamu Undangan' }}
              </h3>
              <small class="text-secondary">Kelola data tamu undangan pernikahan</small>
            </div>
          </div>
          <button
            type="button"
            class="btn-close"
            aria-label="Tutup dialog"
            :disabled="isSubmitting"
            @click="closeModal"
          ></button>
        </div>

        <div v-if="errorMessage" class="alert alert-danger py-2 small d-flex align-items-center gap-2 mb-3" role="alert">
          <i class="bi bi-exclamation-triangle-fill flex-shrink-0" aria-hidden="true"></i>
          <span>{{ errorMessage }}</span>
        </div>

        <form @submit.prevent="handleSubmit">
          <div class="mb-3">
            <label for="tamu-nama" class="form-label fw-semibold small text-dark mb-1">
              Nama Tamu <span class="text-danger">*</span>
            </label>
            <input
              id="tamu-nama"
              v-model="form.nama_tamu"
              type="text"
              class="form-control"
              placeholder="Contoh: Bpk. Hendra & Keluarga"
              required
            />
          </div>

          <div class="mb-3">
            <label for="tamu-kategori" class="form-label fw-semibold small text-dark mb-1">Kategori / Kelompok</label>
            <input
              id="tamu-kategori"
              v-model="form.kategori"
              type="text"
              class="form-control"
              placeholder="Contoh: Keluarga / Sahabat / Rekan Kerja"
            />
          </div>

          <div class="mb-3">
            <label for="tamu-kontak" class="form-label fw-semibold small text-dark mb-1">Kontak (WhatsApp)</label>
            <input
              id="tamu-kontak"
              v-model="form.kontak"
              type="text"
              class="form-control"
              placeholder="Contoh: 08123456789"
            />
          </div>

          <div class="mb-4">
            <label for="tamu-konfirmasi" class="form-label fw-semibold small text-dark mb-1">Status Konfirmasi</label>
            <select id="tamu-konfirmasi" v-model="form.konfirmasi" class="form-select">
              <option value="Pending">Pending</option>
              <option value="Hadir">Hadir</option>
              <option value="Tidak Hadir">Tidak Hadir</option>
            </select>
          </div>

          <div class="d-flex flex-column-reverse flex-sm-row justify-content-end gap-2 pt-3 border-top">
            <button
              type="button"
              class="btn btn-shadcn-outline px-4 py-2"
              :disabled="isSubmitting"
              @click="closeModal"
            >
              Batal
            </button>
            <button
              type="submit"
              class="btn btn-primary px-4 py-2"
              :disabled="isSubmitting"
            >
              <span v-if="isSubmitting" class="spinner-border spinner-border-sm me-1" role="status"></span>
              <span v-else><i class="bi bi-save me-1" aria-hidden="true"></i> Simpan</span>
            </button>
          </div>
        </form>
      </div>
    </div>

    <div
      v-if="isConfirmOpen && confirmTarget"
      class="shadcn-modal-backdrop"
      @click.self="closeConfirm"
    >
      <div
        ref="confirmDialogRef"
        class="shadcn-modal-dialog p-3 p-sm-4"
        style="max-width: 420px;"
        role="dialog"
        aria-modal="true"
        aria-labelledby="tamu-confirm-title"
      >
        <h3 id="tamu-confirm-title" class="h5 fw-bold text-dark mb-2">Hapus Tamu?</h3>
        <p class="small text-secondary mb-4">
          Data tamu <strong>"{{ confirmTarget.nama_tamu }}"</strong> akan dihapus permanen dari daftar undangan Anda.
        </p>
        <div class="d-flex flex-column-reverse flex-sm-row justify-content-end gap-2">
          <button
            type="button"
            class="btn btn-shadcn-outline px-3 py-2"
            :disabled="deletingId !== null"
            @click="closeConfirm"
          >
            Batal
          </button>
          <button
            type="button"
            class="btn btn-danger px-3 py-2"
            :disabled="deletingId !== null"
            @click="confirmDelete"
          >
            <span v-if="deletingId !== null" class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>
            Hapus Tamu
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.form-control,
.form-select {
  min-height: 44px;
  font-size: 16px;
}

@media (max-width: 575.98px) {
  .tamu-add-btn {
    width: 100%;
    min-height: 44px;
    font-size: 0.9rem;
  }
}
</style>
