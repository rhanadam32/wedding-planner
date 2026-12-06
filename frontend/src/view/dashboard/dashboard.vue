<script setup lang="ts">
import { ref, onMounted, provide, watch, nextTick, onBeforeUnmount } from 'vue';
import { useRouter } from 'vue-router';
import { authService, pengantinService, Pengantin, User } from '../../services/api';

import Sidebar from '../../components/layout/sidebar.vue';
import Header from '../../components/layout/header.vue';
import Footer from '../../components/layout/footer.vue';

const router = useRouter();
const user: User = authService.getUser() || { name: 'Pengantin', username: 'user', id_user: '' };

const isSidebarOpen = ref(false);
const sidebarRef = ref<InstanceType<typeof Sidebar> | null>(null);
const weddingProfile = ref<Pengantin | null>(null);
const sisaHari = ref<number | null>(null);
let lastFocusedEl: HTMLElement | null = null;

const calculateSisaHari = (tglStr?: string): number | null => {
  if (!tglStr) return null;
  const target = new Date(tglStr);
  if (isNaN(target.getTime())) return null;
  const now = new Date();
  const targetMidnight = new Date(target.getFullYear(), target.getMonth(), target.getDate());
  const nowMidnight = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const diffTime = targetMidnight.getTime() - nowMidnight.getTime();
  return Math.ceil(diffTime / (1000 * 60 * 60 * 24));
};

const fetchWeddingData = async () => {
  try {
    const data = await pengantinService.getPengantin(user?.id_user);
    if (data) {
      weddingProfile.value = data;
      sisaHari.value = calculateSisaHari(data.tanggal_pernikahan);
    } else {
      weddingProfile.value = null;
      sisaHari.value = null;
    }
  } catch (err) {
    console.error('Gagal mengambil data profil pernikahan di layout:', err);
  }
};

provide('weddingProfile', weddingProfile);
provide('sisaHari', sisaHari);
provide('refreshWeddingData', fetchWeddingData);

onMounted(() => {
  fetchWeddingData();
});

const toggleSidebar = () => {
  isSidebarOpen.value = !isSidebarOpen.value;
};

const closeSidebar = () => {
  isSidebarOpen.value = false;
};

const handleDrawerKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && isSidebarOpen.value) {
    event.preventDefault();
    closeSidebar();
  }
};

watch(isSidebarOpen, async (open) => {
  if (open) {
    lastFocusedEl = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    window.addEventListener('keydown', handleDrawerKeydown);
    await nextTick();
    sidebarRef.value?.closeBtnRef?.focus();
  } else {
    window.removeEventListener('keydown', handleDrawerKeydown);
    if (lastFocusedEl && document.contains(lastFocusedEl)) {
      lastFocusedEl.focus();
    }
    lastFocusedEl = null;
  }
});

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleDrawerKeydown);
});

const handleLogout = () => {
  authService.logout();
  router.push('/');
};
</script>

<template>
  <div class="d-flex min-vh-100 position-relative" style="background-color: var(--bs-body-bg);">
    <transition name="backdrop-fade">
      <div
        v-if="isSidebarOpen"
        class="sidebar-backdrop d-lg-none"
        aria-hidden="true"
        @click="closeSidebar"
      ></div>
    </transition>

    <Sidebar
      ref="sidebarRef"
      :is-open="isSidebarOpen"
      @close-sidebar="closeSidebar"
    />

    <div class="d-flex flex-column flex-grow-1 main-wrapper" style="min-width: 0;">
      <Header
        :user-name="user?.name"
        :sisa-hari="sisaHari"
        :is-sidebar-open="isSidebarOpen"
        @logout="handleLogout"
        @toggle-sidebar="toggleSidebar"
      />

      <main class="p-2 p-sm-3 p-md-4 flex-grow-1 main-content d-flex flex-column">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" class="flex-grow-1 d-flex flex-column" />
          </transition>
        </router-view>
      </main>

      <Footer />
    </div>
  </div>
</template>

<style scoped>
.sidebar-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(24, 24, 27, 0.5);
  z-index: 1040;
}

.backdrop-fade-enter-active,
.backdrop-fade-leave-active {
  transition: opacity 0.2s ease;
}

.backdrop-fade-enter-from,
.backdrop-fade-leave-to {
  opacity: 0;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.main-content {
  min-width: 0;
  overflow-x: hidden;
}

@media (max-width: 575.98px) {
  .main-content {
    padding: 0 !important;
    display: flex;
    flex-direction: column;
    flex-grow: 1;
  }

  .main-content > * {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  .main-content :deep(.shadcn-card) {
    border-radius: 0 !important;
    border-left: none !important;
    border-right: none !important;
    border-top: none !important;
  }

  .main-content :deep(.shadcn-card:only-child),
  .main-content :deep(.account-card) {
    min-height: 100%;
    flex-grow: 1;
  }

  .main-content :deep(.shadcn-card) {
    padding: 1rem 0.85rem !important;
  }

  .main-content :deep(.dash-content) {
    padding: 0.75rem 0.65rem 1rem 0.65rem !important;
    flex-grow: 1;
  }

  .main-content :deep(.dash-content .shadcn-card) {
    border-radius: 0.5rem !important;
    border: 1px solid var(--shadcn-border) !important;
    padding: 1rem !important;
  }

  .main-content :deep(.dash-content .stat-card) {
    padding: 0.75rem !important;
  }

  .main-content h2 {
    font-size: 1.15rem;
  }
}
</style>
