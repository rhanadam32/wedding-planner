<script setup lang="ts">
import { computed } from 'vue';
import { authService } from '../../services/api';

const props = defineProps<{
  userName?: string;
  sisaHari?: number | null;
  isSidebarOpen?: boolean;
}>();

const emit = defineEmits(['logout', 'toggleSidebar']);

const user = computed(() => {
  if (props.userName) return { name: props.userName };
  return authService.getUser() || { name: 'Pengantin' };
});
</script>

<template>
  <header class="bg-white border-bottom py-2 px-3 px-md-4 d-flex justify-content-between align-items-center sticky-top" style="z-index: 1020;">
    <div class="d-flex align-items-center gap-2 gap-md-3">
      <button
        type="button"
        @click="emit('toggleSidebar')"
        class="btn btn-shadcn-outline btn-icon-touch d-flex d-lg-none"
        :aria-expanded="Boolean(props.isSidebarOpen)"
        aria-label="Buka Menu Sidebar"
        title="Menu Navigasi"
      >
        <i class="bi bi-list fs-5 text-dark" aria-hidden="true"></i>
      </button>

      <div>
        <h1 class="mb-0 fw-bold text-dark fs-6 lh-sm">Dashboard Pernikahan</h1>
        <small class="text-secondary d-none d-sm-block" style="font-size: 0.8rem;">
          Selamat datang, <strong class="text-primary">{{ user.name }}</strong>
        </small>
      </div>
    </div>

    <div class="d-flex align-items-center gap-2">
      <div class="shadcn-badge shadcn-badge-primary">
        <i class="bi bi-hourglass-split" aria-hidden="true"></i>
        <template v-if="props.sisaHari !== undefined && props.sisaHari !== null">
          <span class="d-none d-sm-inline">
            {{ props.sisaHari > 0 ? `H-${props.sisaHari} Menuju Hari H` : props.sisaHari === 0 ? 'Hari-H Hari Ini' : `Hari-H Selesai (+${Math.abs(props.sisaHari)} hari)` }}
          </span>
          <span class="d-inline d-sm-none">
            {{ props.sisaHari > 0 ? `H-${props.sisaHari}` : props.sisaHari === 0 ? 'Hari H' : `H+${Math.abs(props.sisaHari)}` }}
          </span>
        </template>
        <template v-else>
          <span class="d-none d-sm-inline">Menuju Hari H</span>
          <span class="d-inline d-sm-none">Hari H</span>
        </template>
      </div>

      <button
        type="button"
        @click="emit('logout')"
        class="btn btn-sm btn-outline-danger d-inline-flex align-items-center gap-1 header-logout-btn"
        aria-label="Logout"
        title="Keluar"
      >
        <i class="bi bi-box-arrow-right" aria-hidden="true"></i>
        <span class="d-none d-sm-inline">Logout</span>
      </button>
    </div>
  </header>
</template>

<style scoped>
.header-logout-btn {
  min-height: 44px;
  padding: 0 0.75rem;
}

@media (min-width: 992px) {
  .header-logout-btn {
    min-height: 36px;
  }
}
</style>
