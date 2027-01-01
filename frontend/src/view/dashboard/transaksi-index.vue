<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { transaksiService, Transaksi } from '../../services/api';
import { useDialogA11y } from '../../composables/useDialogA11y';

const list = ref<Transaksi[]>([]);
const isLoading = ref(true);
const fetchError = ref('');
const actionError = ref('');

const showModal = ref(false);
const modalRef = ref<HTMLElement | null>(null);
const isSubmitting = ref(false);
const errorMessage = ref('');
const deletingId = ref<string | null>(null);
const editingId = ref<string | null>(null);

const confirmTarget = ref<Transaksi | null>(null);
const confirmDialogRef = ref<HTMLElement | null>(null);
const isConfirmOpen = ref(false);

const targetTabungan = ref(0);
const isLoadingGoal = ref(true);
const goalError = ref('');

const tipeTransaksi = ref<'debit' | 'kredit'>('debit');
const nominalInput = ref<number | string>('');

const emptyForm = () => ({
  tanggal: '',
  Keterangan: '',
  Kategori: '',
  Kredit_Debit: '' as number | string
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

const formatRupiah = (value: number | string) => {
  const n = Number(value);
  if (Number.isNaN(n)) return String(value || '-');
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0
  }).format(n);
};

const formatPersen = (value: number) => {
  if (!Number.isFinite(value) || value <= 0) return '0%';
  if (value >= 100) return `${Math.round(value)}%`;
  return value < 10 ? `${Number(value.toFixed(1))}%` : `${Math.round(value)}%`;
};

const isKredit = (value: number | string) => Number(value) < 0;

// Sort newest to oldest by tanggal, with empty dates last and id_transaksi as tie-breaker.
const sortedList = computed(() => {
  return [...list.value].sort((a, b) => {
    const tglA = (a.tanggal || '').trim();
    const tglB = (b.tanggal || '').trim();
    if (tglA && !tglB) return -1;
    if (!tglA && tglB) return 1;
    if (tglA !== tglB) return tglB.localeCompare(tglA);
    return Number(b.id_transaksi || 0) - Number(a.id_transaksi || 0);
  });
});

const totalDebit = computed(() =>
  list.value.reduce((sum, item) => {
    const val = Number(item.Kredit_Debit ?? 0);
    return sum + (val > 0 ? val : 0);
  }, 0)
);
const totalKredit = computed(() =>
  list.value.reduce((sum, item) => {
    const val = Number(item.Kredit_Debit ?? 0);
    return sum + (val < 0 ? Math.abs(val) : 0);
  }, 0)
);
const totalKeseluruhan = computed(() => totalDebit.value - totalKredit.value);

const goalPercentRaw = computed(() => {
  if (targetTabungan.value <= 0) return 0;
  return Math.max(0, (totalKeseluruhan.value / targetTabungan.value) * 100);
});

const goalBarWidth = computed(() => `${Math.min(100, goalPercentRaw.value)}%`);
const goalPercentLabel = computed(() => formatPersen(goalPercentRaw.value));
const isGoalReached = computed(() => targetTabungan.value > 0 && totalKeseluruhan.value >= targetTabungan.value);
const goalDifference = computed(() => targetTabungan.value - totalKeseluruhan.value);

const onTipeChange = () => {
  if (nominalInput.value === '' || nominalInput.value === null) return;
  const abs = Math.abs(Number(nominalInput.value));
  form.value.Kredit_Debit = tipeTransaksi.value === 'kredit' ? -abs : abs;
};

const onNominalChange = () => {
  const abs = Math.abs(Number(nominalInput.value));
  form.value.Kredit_Debit = tipeTransaksi.value === 'kredit' ? -abs : abs;
};

const fetchTransaksi = async () => {
  isLoading.value = true;
  fetchError.value = '';
  try {
    list.value = await transaksiService.getTransaksi();
  } catch (error) {
    console.error('Gagal memuat data transaksi:', error);
    fetchError.value = 'Gagal memuat data transaksi. Periksa koneksi lalu coba lagi.';
  } finally {
    isLoading.value = false;
  }
};

const fetchGoal = async () => {
  isLoadingGoal.value = true;
  goalError.value = '';
  try {
    targetTabungan.value = await transaksiService.getTargetTabungan();
  } catch (error: any) {
    console.error('Gagal memuat target tabungan:', error);
    const detail = error?.message ? ` (${error.message})` : '';
    goalError.value = `Gagal memuat target tabungan${detail}.`;
  } finally {
    isLoadingGoal.value = false;
  }
};

const openCreateModal = () => {
  editingId.value = null;
  form.value = emptyForm();
  tipeTransaksi.value = 'debit';
  nominalInput.value = '';
  errorMessage.value = '';
  showModal.value = true;
};

const openEditModal = (item: Transaksi) => {
  if (!item.id_transaksi) return;
  editingId.value = String(item.id_transaksi);
  const val = Number(item.Kredit_Debit ?? 0);
  tipeTransaksi.value = val < 0 ? 'kredit' : 'debit';
  nominalInput.value = Math.abs(val);
  form.value = {
    tanggal: item.tanggal || '',
    Keterangan: item.Keterangan || '',
    Kategori: item.Kategori || '',
    Kredit_Debit: item.Kredit_Debit ?? ''
  };
  errorMessage.value = '';
  showModal.value = true;
};

const handleSubmit = async () => {
  if (!form.value.Keterangan.trim()) {
    errorMessage.value = 'Keterangan tidak boleh kosong!';
    return;
  }
  if (nominalInput.value === '' || nominalInput.value === null) {
    errorMessage.value = 'Nominal Kredit/Debit tidak boleh kosong!';
    return;
  }

  const abs = Math.abs(Number(nominalInput.value));
  form.value.Kredit_Debit = tipeTransaksi.value === 'kredit' ? -abs : abs;

  isSubmitting.value = true;
  errorMessage.value = '';

  const payload = {
    tanggal: form.value.tanggal,
    Keterangan: form.value.Keterangan.trim(),
    Kategori: form.value.Kategori.trim(),
    Kredit_Debit: form.value.Kredit_Debit
  };

  try {
    const res = editingId.value
      ? await transaksiService.updateTransaksi({
          id_transaksi: editingId.value,
          ...payload
        })
      : await transaksiService.addTransaksi(payload);

    if (res && res.status === 'error') {
      errorMessage.value = res.message || 'Gagal menyimpan transaksi';
      return;
    }

    await fetchTransaksi();
    isSubmitting.value = false;
    closeModal();
  } catch (error: any) {
    console.error('Error saat menyimpan transaksi:', error);
    errorMessage.value = error?.message || 'Terjadi kesalahan pada server saat menyimpan data.';
  } finally {
    isSubmitting.value = false;
  }
};

const askDelete = (item: Transaksi) => {
  if (!item.id_transaksi) return;
  actionError.value = '';
  confirmTarget.value = item;
  isConfirmOpen.value = true;
};

const confirmDelete = async () => {
  const item = confirmTarget.value;
  if (!item?.id_transaksi) return;

  deletingId.value = String(item.id_transaksi);
  actionError.value = '';
  try {
    const res = await transaksiService.deleteTransaksi(String(item.id_transaksi));
    if (res && res.status === 'error') {
      actionError.value = res.message || 'Gagal menghapus transaksi.';
      return;
    }
    list.value = list.value.filter((row) => row.id_transaksi !== item.id_transaksi);
    deletingId.value = null;
    closeConfirm();
  } catch (error) {
    console.error('Gagal menghapus transaksi:', error);
    actionError.value = 'Terjadi kesalahan saat menghapus transaksi.';
  } finally {
    deletingId.value = null;
  }
};

onMounted(() => {
  fetchTransaksi();
  fetchGoal();
});
</script>

<template>
  <div class="shadcn-card p-3 p-sm-4">
    <div class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-3 mb-4 pb-3 border-bottom">
      <div>
        <h2 class="h4 fw-bold mb-1 text-dark">
          <i class="bi bi-wallet2 text-primary me-2" aria-hidden="true"></i>Tabungan
        </h2>
        <p class="text-secondary small mb-0">Catatan Transaksi Pemasukan dan Pengeluaran</p>
      </div>
      <button
        type="button"
        class="btn btn-sm btn-primary px-3 transaksi-add-btn"
        @click="openCreateModal"
      >
        <i class="bi bi-plus-lg me-1" aria-hidden="true"></i> Catat Transaksi
      </button>
    </div>

    <div v-if="actionError" class="alert alert-danger py-2 px-3 small d-flex justify-content-between align-items-center gap-2 mb-3" role="alert">
      <span>{{ actionError }}</span>
      <button type="button" class="btn-close" aria-label="Tutup pesan error" @click="actionError = ''"></button>
    </div>

    <section class="goal-card p-3 p-sm-4 mb-4" aria-label="Target tabungan">
      <div v-if="isLoadingGoal" class="d-flex align-items-center gap-2 text-secondary small py-1">
        <div class="spinner-border spinner-border-sm text-primary" role="status" aria-hidden="true"></div>
        <span>Memuat target tabungan...</span>
      </div>

      <div v-else-if="goalError" class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-3" role="alert">
        <span class="text-danger small"><i class="bi bi-exclamation-triangle-fill me-2" aria-hidden="true"></i>{{ goalError }}</span>
        <div class="d-flex flex-column flex-sm-row gap-2 w-100 w-sm-auto justify-content-sm-end">
          <button type="button" class="btn btn-sm btn-shadcn-outline goal-action-btn" @click="fetchGoal">Coba Lagi</button>
          <router-link to="/dashboard/akun" class="btn btn-sm btn-outline-primary goal-action-btn d-inline-flex align-items-center justify-content-center">
            <i class="bi bi-gear me-1" aria-hidden="true"></i> Atur di Akun
          </router-link>
        </div>
      </div>

      <div v-else-if="targetTabungan <= 0" class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-3">
        <div>
          <div class="d-flex align-items-center gap-2 mb-1">
            <i class="bi bi-bullseye text-primary" aria-hidden="true"></i>
            <h3 class="h6 fw-bold mb-0 text-dark">Target Tabungan</h3>
          </div>
          <p class="text-secondary small mb-0">
            Saldo saat ini <strong class="text-dark">{{ formatRupiah(totalKeseluruhan) }}</strong>. Atur target tabungan di menu Akun untuk memantau persentase tabungan pernikahan.
          </p>
        </div>
        <router-link
          to="/dashboard/akun"
          class="btn btn-sm btn-outline-primary px-3 goal-action-btn flex-shrink-0 d-inline-flex align-items-center justify-content-center"
        >
          <i class="bi bi-gear me-1" aria-hidden="true"></i> Atur di Akun
        </router-link>
      </div>

      <div v-else>
        <div class="d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2 mb-3">
          <div>
            <div class="d-flex flex-wrap align-items-center gap-2 mb-1">
              <i class="bi bi-bullseye text-primary" aria-hidden="true"></i>
              <h3 class="h6 fw-bold mb-0 text-dark">Target Tabungan</h3>
              <span v-if="isGoalReached" class="shadcn-badge shadcn-badge-success">
                <i class="bi bi-check-circle-fill" aria-hidden="true"></i> Tercapai
              </span>
            </div>
            <p class="text-secondary small mb-0">
              <template v-if="isGoalReached">
                Target terpenuhi dengan selisih lebih <strong class="text-success">{{ formatRupiah(Math.abs(goalDifference)) }}</strong>.
              </template>
              <template v-else>
                Kurang <strong class="text-dark">{{ formatRupiah(goalDifference) }}</strong> lagi menuju target.
              </template>
            </p>
          </div>
          <div class="d-flex align-items-center gap-3 goal-header-right">
            <span
              class="goal-percent fw-bold"
              :class="isGoalReached ? 'text-success' : 'text-primary'"
            >
              {{ goalPercentLabel }}
            </span>
            <router-link
              to="/dashboard/akun"
              class="btn btn-sm btn-shadcn-outline px-3 goal-action-btn d-inline-flex align-items-center justify-content-center"
            >
              <i class="bi bi-pencil me-1" aria-hidden="true"></i> Ubah di Akun
            </router-link>
          </div>
        </div>

        <div class="progress goal-progress mb-3">
          <div
            class="progress-bar"
            :class="isGoalReached ? 'bg-success' : 'bg-primary'"
            role="progressbar"
            :style="{ width: goalBarWidth }"
            :aria-valuenow="Math.round(goalPercentRaw)"
            aria-valuemin="0"
            aria-valuemax="100"
            aria-label="Persentase pencapaian target tabungan"
          ></div>
        </div>

        <div class="row g-2 g-sm-3 goal-metrics">
          <div class="col-12 col-sm-4">
            <div class="goal-metric-label">Saldo Saat Ini</div>
            <div class="goal-metric-value" :class="totalKeseluruhan >= 0 ? 'text-dark' : 'text-danger'">
              {{ formatRupiah(totalKeseluruhan) }}
            </div>
          </div>
          <div class="col-12 col-sm-4">
            <div class="goal-metric-label">Target Tabungan</div>
            <div class="goal-metric-value text-dark">{{ formatRupiah(targetTabungan) }}</div>
          </div>
          <div class="col-12 col-sm-4">
            <div class="goal-metric-label">{{ isGoalReached ? 'Kelebihan Target' : 'Sisa Menuju Target' }}</div>
            <div class="goal-metric-value" :class="isGoalReached ? 'text-success' : 'text-primary'">
              {{ formatRupiah(Math.abs(goalDifference)) }}
            </div>
          </div>
        </div>
      </div>
    </section>

    <div v-if="isLoading" class="text-center py-5 text-secondary">
      <div class="spinner-border spinner-border-sm text-primary mb-2" role="status"></div>
      <p class="small mb-0">Memuat data transaksi...</p>
    </div>

    <div v-else-if="fetchError" class="alert alert-danger py-3 px-3 small d-flex flex-column flex-sm-row justify-content-between align-items-start align-items-sm-center gap-2" role="alert">
      <span><i class="bi bi-exclamation-triangle-fill me-2" aria-hidden="true"></i>{{ fetchError }}</span>
      <button type="button" class="btn btn-sm btn-shadcn-outline" @click="fetchTransaksi">Coba Lagi</button>
    </div>

    <div v-else-if="list.length === 0" class="text-center py-5 text-secondary">
      <i class="bi bi-receipt fs-1 d-block mb-2 text-secondary" aria-hidden="true"></i>
      <p class="mb-0 fw-medium">Belum ada transaksi yang tersimpan.</p>
    </div>

    <div v-else>
      <div class="d-md-none d-flex flex-column gap-2">
        <div class="trx-list">
          <div
            v-for="item in sortedList"
            :key="item.id_transaksi"
            class="trx-row"
          >
            <div
              class="trx-icon flex-shrink-0"
              :class="isKredit(item.Kredit_Debit) ? 'shadcn-badge-danger' : 'shadcn-badge-success'"
            >
              <i
                class="bi"
                :class="isKredit(item.Kredit_Debit) ? 'bi-arrow-up-right' : 'bi-arrow-down-left'"
                aria-hidden="true"
              ></i>
            </div>

            <div class="trx-main">
              <div class="trx-title">{{ item.Keterangan || '-' }}</div>
              <div class="trx-meta">
                <span>{{ item.tanggal || '-' }}</span>
                <span class="trx-dot">•</span>
                <span>{{ item.Kategori || '-' }}</span>
              </div>
            </div>

            <div class="trx-side flex-shrink-0">
              <div
                class="trx-amount"
                :class="isKredit(item.Kredit_Debit) ? 'text-danger' : 'text-success'"
              >{{ (isKredit(item.Kredit_Debit) ? '-' : '+') + formatRupiah(Math.abs(Number(item.Kredit_Debit))) }}</div>
              <div class="trx-actions">
                <button
                  type="button"
                  class="btn btn-outline-primary btn-icon-touch"
                  title="Ubah"
                  aria-label="Ubah transaksi"
                  @click="openEditModal(item)"
                >
                  <i class="bi bi-pencil" aria-hidden="true"></i>
                </button>
                <button
                  type="button"
                  class="btn btn-outline-danger btn-icon-touch"
                  title="Hapus"
                  aria-label="Hapus transaksi"
                  :disabled="deletingId === String(item.id_transaksi)"
                  @click="askDelete(item)"
                >
                  <span v-if="deletingId === String(item.id_transaksi)" class="spinner-border spinner-border-sm" role="status"></span>
                  <i v-else class="bi bi-trash3" aria-hidden="true"></i>
                </button>
              </div>
            </div>
          </div>
        </div>

        <div class="shadcn-card overflow-hidden mt-1">
          <div class="bg-light px-3 py-2 small fw-bold text-secondary text-uppercase border-bottom">Ringkasan</div>
          <div class="p-3 d-flex flex-column gap-2">
            <div class="d-flex justify-content-between align-items-center">
              <span class="small text-secondary">Total Debit</span>
              <span class="fw-bold text-success">{{ formatRupiah(totalDebit) }}</span>
            </div>
            <div class="d-flex justify-content-between align-items-center">
              <span class="small text-secondary">Total Kredit</span>
              <span class="fw-bold text-danger">{{ formatRupiah(totalKredit) }}</span>
            </div>
            <div class="d-flex justify-content-between align-items-center border-top pt-2 mt-1">
              <span class="small fw-semibold text-dark">Keseluruhan (Saldo)</span>
              <span class="fw-bold" :class="totalKeseluruhan >= 0 ? 'text-success' : 'text-danger'">
                {{ formatRupiah(totalKeseluruhan) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div class="table-responsive d-none d-md-block border rounded-2">
        <table class="table table-shadcn table-hover align-middle mb-0">
          <thead>
            <tr>
              <th>Tanggal</th>
              <th>Keterangan</th>
              <th>Kategori</th>
              <th class="text-success">Debit</th>
              <th class="text-danger">Kredit</th>
              <th class="text-end">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in sortedList" :key="item.id_transaksi">
              <td class="text-secondary small">{{ item.tanggal || '-' }}</td>
              <td class="fw-semibold text-dark">{{ item.Keterangan }}</td>
              <td><span class="shadcn-badge shadcn-badge-neutral">{{ item.Kategori || '-' }}</span></td>
              <td class="fw-bold text-success">
                {{ !isKredit(item.Kredit_Debit) ? formatRupiah(item.Kredit_Debit) : '-' }}
              </td>
              <td class="fw-bold text-danger">
                {{ isKredit(item.Kredit_Debit) ? formatRupiah(Math.abs(Number(item.Kredit_Debit))) : '-' }}
              </td>
              <td class="text-end">
                <div class="d-inline-flex gap-1">
                  <button
                    type="button"
                    class="btn btn-outline-primary btn-icon-touch"
                    aria-label="Ubah transaksi"
                    title="Ubah"
                    @click="openEditModal(item)"
                  >
                    <i class="bi bi-pencil" aria-hidden="true"></i>
                  </button>
                  <button
                    type="button"
                    class="btn btn-outline-danger btn-icon-touch"
                    aria-label="Hapus transaksi"
                    title="Hapus"
                    :disabled="deletingId === String(item.id_transaksi)"
                    @click="askDelete(item)"
                  >
                    <span v-if="deletingId === String(item.id_transaksi)" class="spinner-border spinner-border-sm" role="status"></span>
                    <i v-else class="bi bi-trash3" aria-hidden="true"></i>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
          <tfoot class="table-light fw-bold border-top">
            <tr>
              <td colspan="3" class="text-end text-secondary small pe-3">Total</td>
              <td class="text-success">{{ formatRupiah(totalDebit) }}</td>
              <td class="text-danger">{{ formatRupiah(totalKredit) }}</td>
              <td></td>
            </tr>
            <tr class="border-top">
              <td colspan="3" class="text-end text-secondary small pe-3">Keseluruhan (Saldo)</td>
              <td colspan="2" :class="totalKeseluruhan >= 0 ? 'text-success' : 'text-danger'">
                {{ formatRupiah(totalKeseluruhan) }}
              </td>
              <td></td>
            </tr>
          </tfoot>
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
        aria-labelledby="trx-modal-title"
      >
        <div class="d-flex justify-content-between align-items-center mb-3 pb-2 border-bottom">
          <div class="d-flex align-items-center gap-2">
            <div class="shadcn-badge shadcn-badge-primary justify-content-center flex-shrink-0" style="width: 36px; height: 36px; padding: 0;">
              <i class="bi bi-wallet2 fs-5" aria-hidden="true"></i>
            </div>
            <div>
              <h3 id="trx-modal-title" class="h5 fw-bold mb-0 text-dark">{{ editingId ? 'Ubah Transaksi' : 'Catat Transaksi' }}</h3>
              <small class="text-secondary">Simpan ke catatan transaksi</small>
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
            <label for="trx-tanggal" class="form-label fw-semibold small text-dark mb-1">Tanggal</label>
            <input id="trx-tanggal" v-model="form.tanggal" type="date" class="form-control" />
          </div>
          <div class="mb-3">
            <label for="trx-keterangan" class="form-label fw-semibold small text-dark mb-1">
              Keterangan <span class="text-danger">*</span>
            </label>
            <input
              id="trx-keterangan"
              v-model="form.Keterangan"
              type="text"
              class="form-control"
              placeholder="Contoh: DP Lokasi & Gedung"
              required
            />
          </div>
          <div class="mb-3">
            <label for="trx-kategori" class="form-label fw-semibold small text-dark mb-1">Kategori</label>
            <input
              id="trx-kategori"
              v-model="form.Kategori"
              type="text"
              class="form-control"
              placeholder="Contoh: Lokasi, Konsumsi"
            />
          </div>
          <div class="mb-4">
            <span class="form-label d-block fw-semibold small text-dark mb-2">
              Tipe Transaksi <span class="text-danger">*</span>
            </span>
            <div class="d-flex gap-3">
              <div class="form-check">
                <input
                  id="tipe-debit"
                  v-model="tipeTransaksi"
                  class="form-check-input"
                  type="radio"
                  value="debit"
                  @change="onTipeChange"
                />
                <label class="form-check-label text-success fw-semibold cursor-pointer" for="tipe-debit">
                  <i class="bi bi-arrow-up-circle me-1" aria-hidden="true"></i>Debit
                </label>
              </div>
              <div class="form-check">
                <input
                  id="tipe-kredit"
                  v-model="tipeTransaksi"
                  class="form-check-input"
                  type="radio"
                  value="kredit"
                  @change="onTipeChange"
                />
                <label class="form-check-label text-danger fw-semibold cursor-pointer" for="tipe-kredit">
                  <i class="bi bi-arrow-down-circle me-1" aria-hidden="true"></i>Kredit
                </label>
              </div>
            </div>
          </div>
          <div class="mb-4">
            <label for="trx-nominal" class="form-label fw-semibold small text-dark mb-1">
              Nominal <span class="text-danger">*</span>
              <span class="text-secondary fw-normal ms-1 small">
                ({{ tipeTransaksi === 'kredit' ? 'Kredit: disimpan sebagai nilai negatif (-)' : 'Debit: nilai positif' }})
              </span>
            </label>
            <div class="input-group">
              <span
                class="input-group-text fw-bold"
                :class="tipeTransaksi === 'kredit' ? 'text-danger bg-danger-subtle border-danger' : 'text-success bg-success-subtle border-success'"
              >{{ tipeTransaksi === 'kredit' ? '-' : '+' }}</span>
              <input
                id="trx-nominal"
                v-model="nominalInput"
                type="number"
                class="form-control"
                placeholder="15000000"
                min="0"
                required
                @input="onNominalChange"
              />
            </div>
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
        aria-labelledby="trx-confirm-title"
      >
        <h3 id="trx-confirm-title" class="h5 fw-bold text-dark mb-2">Hapus Transaksi?</h3>
        <p class="small text-secondary mb-4">
          Transaksi <strong>"{{ confirmTarget.Keterangan }}"</strong> akan dihapus permanen dari catatan keuangan Anda.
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
            Hapus Transaksi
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

.input-group .form-control {
  min-height: 44px;
}

.trx-list {
  display: flex;
  flex-direction: column;
  background: #ffffff;
  border: 1px solid var(--shadcn-border);
  border-radius: 0.5rem;
  overflow: hidden;
}

.trx-row {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.7rem 0.8rem;
  background: #ffffff;
}

.trx-row + .trx-row {
  border-top: 1px solid #f4f4f5;
}

.trx-icon {
  width: 36px;
  height: 36px;
  padding: 0;
  justify-content: center;
  font-size: 1rem;
}

.trx-main {
  flex: 1 1 auto;
  min-width: 0;
}

.trx-title {
  font-weight: 700;
  color: #18181b;
  font-size: 0.88rem;
  line-height: 1.3;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.trx-meta {
  font-size: 0.74rem;
  color: #52525b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 1px;
}

.trx-dot {
  margin: 0 0.3rem;
}

.trx-side {
  text-align: right;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.35rem;
}

.trx-amount {
  font-weight: 700;
  font-size: 0.85rem;
  white-space: nowrap;
}

.trx-actions {
  display: flex;
  gap: 0.35rem;
}

.form-check-input {
  width: 20px;
  height: 20px;
}

.goal-card {
  background-color: var(--violet-50);
  border: 1px solid var(--shadcn-border-subtle);
  border-radius: 0.5rem;
}

.goal-percent {
  font-size: 1.5rem;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}

.goal-progress {
  height: 10px;
  border-radius: 0.375rem;
  background-color: #ede5fd;
  overflow: hidden;
}

.goal-progress .progress-bar {
  transition: width 0.25s ease;
}

.goal-metric-label {
  font-size: 0.75rem;
  color: #52525b;
  margin-bottom: 0.15rem;
}

.goal-metric-value {
  font-size: 0.95rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  word-break: break-word;
}

.goal-action-btn {
  min-height: 44px;
}

@media (max-width: 575.98px) {
  .transaksi-add-btn,
  .goal-action-btn {
    width: 100%;
    min-height: 44px;
    font-size: 0.9rem;
  }

  .goal-header-right {
    width: 100%;
    justify-content: space-between;
  }

  .goal-header-right .goal-action-btn {
    width: auto;
  }
}
</style>
