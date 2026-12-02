<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { authService, rencanaService, RencanaItem, User } from '../../services/api';
import { useDialogA11y } from '../../composables/useDialogA11y';

const user = ref<User | null>(authService.getUser());
const checklist = ref<RencanaItem[]>([]);
const isLoading = ref(true);
const fetchError = ref('');

const showModal = ref(false);
const modalRef = ref<HTMLElement | null>(null);
const isSubmitting = ref(false);
const errorMessage = ref('');
const form = ref({
  TugasRencana: '',
  tgl_deadline: ''
});

const deletingId = ref<string | number | null>(null);
const confirmTarget = ref<RencanaItem | null>(null);
const confirmDialogRef = ref<HTMLElement | null>(null);
const isConfirmOpen = ref(false);
const actionError = ref('');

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

const fetchRencana = async () => {
  isLoading.value = true;
  fetchError.value = '';
  user.value = authService.getUser();
  try {
    const data = await rencanaService.getRencana(user.value?.id_user);
    checklist.value = data;
  } catch (error) {
    console.error('Gagal memuat data rencana:', error);
    fetchError.value = 'Gagal memuat data rencana. Periksa koneksi lalu coba lagi.';
  } finally {
    isLoading.value = false;
  }
};

const openModal = () => {
  form.value = {
    TugasRencana: '',
    tgl_deadline: ''
  };
  errorMessage.value = '';
  showModal.value = true;
};

const handleSubmit = async () => {
  if (!form.value.TugasRencana.trim()) {
    errorMessage.value = 'Tugas/Rencana tidak boleh kosong!';
    return;
  }

  isSubmitting.value = true;
  errorMessage.value = '';

  try {
    const currentUser = authService.getUser();
    const res = await rencanaService.addRencana({
      TugasRencana: form.value.TugasRencana.trim(),
      tgl_deadline: form.value.tgl_deadline,
      id_user: currentUser?.id_user
    });

    if (res && res.status === 'error') {
      errorMessage.value = res.message || 'Gagal menambahkan tugas rencana';
      return;
    }

    await fetchRencana();
    isSubmitting.value = false;
    closeModal();
  } catch (error: any) {
    console.error('Error saat menambah rencana:', error);
    errorMessage.value = error?.message || 'Terjadi kesalahan pada server saat menambahkan data.';
  } finally {
    isSubmitting.value = false;
  }
};

const toggle = async (item: RencanaItem) => {
  const previousStatus = item.status;
  const newStatus = item.status === 'selesai' ? 'pending' : 'selesai';
  item.status = newStatus;
  actionError.value = '';

  try {
    if (item.id) {
      await rencanaService.updateStatusRencana(item.id, newStatus);
    }
  } catch (error) {
    console.error('Gagal update status rencana:', error);
    item.status = previousStatus;
    actionError.value = 'Gagal memperbarui status tugas. Perubahan dibatalkan.';
  }
};

const askDelete = (item: RencanaItem) => {
  actionError.value = '';
  confirmTarget.value = item;
  isConfirmOpen.value = true;
};

const confirmDelete = async () => {
  const item = confirmTarget.value;
  if (!item) return;

  deletingId.value = item.id;
  actionError.value = '';
  try {
    const res = await rencanaService.deleteRencana(item.id);
    if (res && res.status === 'error') {
      actionError.value = res.message || 'Gagal menghapus tugas rencana.';
      return;
    }
    checklist.value = checklist.value.filter((c) => c.id !== item.id);
    deletingId.value = null;
    closeConfirm();
  } catch (error) {
    console.error('Gagal menghapus rencana:', error);
    actionError.value = 'Terjadi kesalahan saat menghapus rencana.';
  } finally {
    deletingId.value = null;
  }
};

onMounted(() => {
  fetchRencana();
});
</script>

<template>
  <div class="shadcn-card p-3 p-sm-4">
    <div class="d-flex flex-column flex-sm-row justify-content-between align-items-sm-center gap-2 mb-4 pb-3 border-bottom">
      <div>
        <h2 class="h4 fw-bold mb-1 text-dark">
          <i class="bi bi-calendar2-check-fill text-primary me-2" aria-hidden="true"></i>Rencana &amp; Checklist Persiapan
        </h2>
        <p class="text-secondary small mb-0">
          Timeline dan daftar tugas khusus akun <strong class="text-primary text-break">{{ user?.name || user?.username || 'Pengantin' }}</strong>
          <span v-if="user?.id_user" class="shadcn-badge shadcn-badge-neutral ms-1 d-none d-md-inline-flex">ID: {{ user.id_user }}</span>
        </p>
      </div>
      <div class="d-flex align-items-stretch align-items-sm-center gap-2 rencana-actions">
        <button
          type="button"
          class="btn btn-sm btn-shadcn-outline px-3"
          title="Muat Ulang Data"
          :disabled="isLoading"
          @click="fetchRencana"
        >
          <i class="bi bi-arrow-clockwise me-1" :class="{ 'spin-anim': isLoading }" aria-hidden="true"></i> Segarkan
        </button>
        <button
          type="button"
          class="btn btn-sm btn-primary px-3"
          @click="openModal"
        >
          <i class="bi bi-plus-lg me-1" aria-hidden="true"></i> Tambah Tugas
        </button>
      </div>
    </div>

    <div v-if="actionError" class="alert alert-danger py-2 px-3 small d-flex justify-content-between align-items-center gap-2 mb-3" role="alert">
      <span>{{ actionError }}</span>
      <button type="button" class="btn-close" aria-label="Tutup pesan error" @click="actionError = ''"></button>
    </div>

    <div v-if="isLoading" class="text-center py-5 text-secondary">
      <div class="spinner-border spinner-border-sm text-primary mb-2" role="status"></div>
      <p class="small mb-0">Memuat data rencana...</p>
    </div>

    <div v-else-if="fetchError" class="alert alert-danger py-3 px-3 small d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2" role="alert">
      <span><i class="bi bi-exclamation-triangle-fill me-2" aria-hidden="true"></i>{{ fetchError }}</span>
      <button type="button" class="btn btn-sm btn-shadcn-outline" @click="fetchRencana">Coba Lagi</button>
    </div>

    <div v-else-if="checklist.length === 0" class="text-center py-5 text-secondary">
      <i class="bi bi-clipboard-x fs-1 d-block mb-2 text-secondary" aria-hidden="true"></i>
      <p class="mb-3 fw-medium">Belum ada rencana yang tersimpan.</p>
      <button type="button" class="btn btn-primary px-4 py-2" @click="openModal">
        <i class="bi bi-plus-lg me-1" aria-hidden="true"></i> Tambah Tugas Sekarang
      </button>
    </div>

    <div v-else>
      <div class="d-md-none d-flex flex-column gap-2">
        <div
          v-for="item in checklist"
          :key="item.id"
          class="shadcn-card p-3"
        >
          <div class="form-check d-flex align-items-start gap-2 mb-2">
            <input
              type="checkbox"
              class="form-check-input mt-1 fs-5 flex-shrink-0"
              :id="'chk-mob-' + item.id"
              :checked="item.status === 'selesai'"
              @change="toggle(item)"
            />
            <label
              :for="'chk-mob-' + item.id"
              class="form-check-label cursor-pointer mb-0 fw-medium text-break"
              :class="{ 'text-decoration-line-through text-secondary': item.status === 'selesai', 'text-dark': item.status !== 'selesai' }"
            >
              {{ item.TugasRencana || '(Tugas Tanpa Judul)' }}
            </label>
          </div>

          <div class="small text-secondary mb-2 ps-1">
            <i class="bi bi-calendar-event me-1" aria-hidden="true"></i>Target: {{ item.tgl_deadline || '-' }}
          </div>

          <div class="d-flex align-items-center justify-content-between pt-2 border-top gap-2">
            <span
              class="shadcn-badge text-capitalize"
              :class="item.status === 'selesai' ? 'shadcn-badge-success' : 'shadcn-badge-warning'"
            >
              {{ item.status }}
            </span>
            <button
              type="button"
              class="btn btn-outline-danger btn-sm d-inline-flex align-items-center gap-1 py-2 px-3"
              style="min-height: 44px;"
              title="Hapus Tugas"
              :disabled="deletingId === item.id"
              @click="askDelete(item)"
            >
              <span v-if="deletingId === item.id" class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span>
              <i v-else class="bi bi-trash3" aria-hidden="true"></i>
              <span>Hapus</span>
            </button>
          </div>
        </div>
      </div>

      <div class="list-group list-group-flush d-none d-md-block">
        <div
          v-for="item in checklist"
          :key="item.id"
          class="list-group-item d-flex justify-content-between align-items-center py-2 px-0 gap-3"
        >
          <div class="form-check d-flex align-items-center gap-2 flex-grow-1">
            <input
              type="checkbox"
              class="form-check-input mt-0 fs-5"
              :id="'chk-' + item.id"
              :checked="item.status === 'selesai'"
              @change="toggle(item)"
            />
            <div>
              <label
                :for="'chk-' + item.id"
                class="form-check-label cursor-pointer mb-0"
                :class="{ 'text-decoration-line-through text-secondary': item.status === 'selesai', 'fw-medium text-dark': item.status !== 'selesai' }"
              >
                {{ item.TugasRencana || '(Tugas Tanpa Judul)' }}
              </label>
              <div class="d-flex align-items-center gap-2 mt-1">
                <small class="text-secondary" style="font-size: 0.75rem;">
                  <i class="bi bi-calendar-event me-1" aria-hidden="true"></i>Target: {{ item.tgl_deadline || '-' }}
                </small>
                <span v-if="item.id_user" class="shadcn-badge shadcn-badge-neutral" style="font-size: 0.65rem;">
                  ID: {{ item.id_user }}
                </span>
              </div>
            </div>
          </div>
          <div class="d-flex align-items-center gap-2 flex-shrink-0">
            <span
              class="shadcn-badge text-capitalize"
              :class="item.status === 'selesai' ? 'shadcn-badge-success' : 'shadcn-badge-warning'"
            >
              {{ item.status }}
            </span>
            <button
              type="button"
              class="btn btn-outline-danger btn-icon-touch"
              aria-label="Hapus Tugas"
              title="Hapus Tugas"
              :disabled="deletingId === item.id"
              @click="askDelete(item)"
            >
              <span v-if="deletingId === item.id" class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span>
              <i v-else class="bi bi-trash3" aria-hidden="true"></i>
            </button>
          </div>
        </div>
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
        aria-labelledby="rencana-modal-title"
      >
        <div class="d-flex justify-content-between align-items-center mb-3 pb-2 border-bottom">
          <div class="d-flex align-items-center gap-2">
            <div class="shadcn-badge shadcn-badge-primary justify-content-center flex-shrink-0" style="width: 36px; height: 36px; padding: 0;">
              <i class="bi bi-card-checklist fs-5" aria-hidden="true"></i>
            </div>
            <div>
              <h3 id="rencana-modal-title" class="h5 fw-bold mb-0 text-dark">Tambah Tugas Baru</h3>
              <small class="text-secondary">Buat checklist rencana pernikahan Anda</small>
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
            <label for="rencana-tugas-input" class="form-label fw-semibold small text-dark mb-1">
              Tugas / Rencana <span class="text-danger">*</span>
            </label>
            <input
              id="rencana-tugas-input"
              v-model="form.TugasRencana"
              type="text"
              class="form-control w-100"
              placeholder="Contoh: Booking Gedung & Catering"
              required
            />
          </div>

          <div class="mb-4">
            <label for="rencana-deadline-input" class="form-label fw-semibold small text-dark mb-1">
              Tanggal Deadline
            </label>
            <input
              id="rencana-deadline-input"
              v-model="form.tgl_deadline"
              type="date"
              class="form-control w-100"
            />
          </div>

          <div class="d-flex flex-column-reverse flex-sm-row justify-content-end gap-2 pt-3 border-top">
            <button
              type="button"
              class="btn btn-shadcn-outline px-4 w-100 w-sm-auto py-2"
              :disabled="isSubmitting"
              @click="closeModal"
            >
              Batal
            </button>
            <button
              type="submit"
              class="btn btn-primary px-4 w-100 w-sm-auto py-2"
              :disabled="isSubmitting"
            >
              <span v-if="isSubmitting" class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>
              <span v-else><i class="bi bi-save me-1" aria-hidden="true"></i> Simpan Tugas</span>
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
        aria-labelledby="rencana-confirm-title"
      >
        <h3 id="rencana-confirm-title" class="h5 fw-bold text-dark mb-2">Hapus Tugas?</h3>
        <p class="small text-secondary mb-4">
          Tugas <strong>"{{ confirmTarget.TugasRencana }}"</strong> akan dihapus permanen dari daftar rencana Anda.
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
            Hapus Tugas
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.form-control {
  min-height: 44px;
  font-size: 16px;
}

.d-md-none .form-check-input {
  width: 24px;
  height: 24px;
}

@media (max-width: 575.98px) {
  .rencana-actions {
    width: 100%;
  }

  .rencana-actions .btn {
    flex: 1;
    min-height: 44px;
    font-size: 0.85rem;
  }
}
</style>
