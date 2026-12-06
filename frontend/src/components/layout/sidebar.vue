<script setup lang="ts">
import { ref } from 'vue';
import { useRoute } from 'vue-router';

defineProps<{
  isOpen?: boolean;
}>();

const emit = defineEmits(['closeSidebar']);
const route = useRoute();
const closeBtnRef = ref<HTMLButtonElement | null>(null);

defineExpose({ closeBtnRef });

const menus = [
  { key: 'dashboard', name: 'dashboard', label: 'Dashboard', icon: 'bi bi-grid-1x2-fill' },
  { key: 'rencana', name: 'rencana', label: 'Rencana', icon: 'bi bi-calendar2-check-fill' },
  { key: 'transaksi', name: 'transaksi', label: 'Tabungan', icon: 'bi bi-wallet2' },
  { key: 'tamu', name: 'tamu', label: 'Tamu Undangan', icon: 'bi bi-people-fill' },
  { key: 'akun', name: 'akun', label: 'Akun', icon: 'bi bi-person-circle' },
];
</script>

<template>
  <aside
    class="sidebar-container bg-white border-end d-flex flex-column"
    :class="{ 'sidebar-open': isOpen }"
    :role="isOpen ? 'dialog' : undefined"
    :aria-modal="isOpen ? 'true' : undefined"
    aria-label="Navigasi Utama"
  >
    <div class="p-3 border-bottom d-flex align-items-center justify-content-between">
      <div class="d-flex align-items-center gap-2">
        <i class="bi bi-heart-fill text-primary fs-5" aria-hidden="true"></i>
        <span class="fw-bold text-primary fs-6 lh-1">Wedding Planner</span>
      </div>

      <button
        ref="closeBtnRef"
        type="button"
        @click="emit('closeSidebar')"
        class="btn btn-shadcn-outline btn-icon-touch d-flex d-lg-none"
        aria-label="Tutup Menu"
        title="Tutup"
      >
        <i class="bi bi-x-lg text-dark fs-6" aria-hidden="true"></i>
      </button>
    </div>

    <nav class="p-3 flex-grow-1 overflow-y-auto" aria-label="Menu Dashboard">
      <div class="text-uppercase text-secondary fw-semibold mb-2 px-2" style="font-size: 0.7rem; letter-spacing: 0.04em;">
        Menu
      </div>
      <ul class="nav flex-column gap-1">
        <li v-for="item in menus" :key="item.key" class="nav-item">
          <router-link
            :to="{ name: item.name }"
            @click="emit('closeSidebar')"
            class="btn w-100 text-start py-2 px-3 d-flex align-items-center gap-2 text-decoration-none nav-link-item"
            :class="route.name === item.name ? 'btn-primary text-white' : 'btn-shadcn-ghost'"
            :aria-current="route.name === item.name ? 'page' : undefined"
          >
            <i :class="item.icon" class="fs-6" aria-hidden="true"></i>
            <span class="fw-medium">{{ item.label }}</span>
          </router-link>
        </li>
      </ul>
    </nav>
  </aside>
</template>

<style scoped>
.sidebar-container {
  width: 250px;
  min-width: 250px;
  min-height: 100vh;
  transition: transform 0.25s ease-in-out;
}

.nav-link-item {
  min-height: 44px;
}

@media (max-width: 991.98px) {
  .sidebar-container {
    position: fixed;
    top: 0;
    left: 0;
    height: 100vh;
    z-index: 1050;
    box-shadow: 0 10px 30px rgba(24, 24, 27, 0.16);
    transform: translateX(-100%);
  }

  .sidebar-container.sidebar-open {
    transform: translateX(0) !important;
  }
}
</style>
