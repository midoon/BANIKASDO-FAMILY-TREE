<template>
  <div class="app">
    <!-- Header -->
    <header class="app-header">
      <div class="header-brand">
        <span class="brand-ornament">⬟</span>
        <div class="brand-text">
          <span class="brand-sub">Sistem Silsilah Keluarga</span>
          <h1
            class="brand-title"
            v-if="!editingName"
            @click="editingName = true"
            title="Klik untuk edit nama"
          >
            {{ store.treeConfig.tree_name || "Nama Keluarga" }}
            <span class="edit-hint">✎</span>
          </h1>
          <input
            v-else
            class="brand-input"
            v-model="tempName"
            @blur="saveName"
            @keyup.enter="saveName"
            @keyup.escape="editingName = false"
            autofocus
          />
        </div>
      </div>

      <div class="header-center">
        <!-- Search -->
        <div class="search-bar">
          <span class="search-icon">🔍</span>
          <input
            v-model="searchQ"
            type="text"
            placeholder="Cari nama atau ID..."
            @input="handleSearch"
            @keyup.escape="clearSearch"
          />
          <button v-if="searchQ" class="search-clear" @click="clearSearch">
            ✕
          </button>
        </div>
      </div>

      <div class="header-actions">
        <!-- View toggle -->
        <div class="view-toggle">
          <button
            class="toggle-view-btn"
            :class="{ active: currentView === 'tree' }"
            @click="currentView = 'tree'"
            title="Tampilan Pohon"
          >
            🌳 Pohon
          </button>
          <button
            class="toggle-view-btn"
            :class="{ active: currentView === 'table' }"
            @click="currentView = 'table'"
            title="Tampilan Tabel"
          >
            📋 Tabel
          </button>
        </div>

        <button class="btn btn-primary" @click="openAddRoot">
          ＋ Tambah Anggota
        </button>
      </div>
    </header>

    <!-- Search results banner -->
    <div v-if="store.searchResults" class="search-banner">
      <span class="search-result-count">
        Hasil pencarian "<strong>{{ store.searchQuery }}</strong
        >": {{ store.searchResults.length }} ditemukan
      </span>
      <button class="btn btn-secondary btn-sm" @click="clearSearch">
        Hapus Pencarian
      </button>
    </div>

    <!-- Stats bar -->
    <div class="stats-bar">
      <div class="stat-item" v-for="g in maxGenPlusOne" :key="g">
        <span class="stat-num">{{ genCount(g === 0 ? 0 : g) }}</span>
        <span class="stat-label">{{ g === 0 ? "Root" : `Gen ${g}` }}</span>
      </div>
      <div class="stat-divider"></div>
      <div class="stat-item total">
        <span class="stat-num">{{ store.memberList.length }}</span>
        <span class="stat-label">Total</span>
      </div>
    </div>

    <!-- Main content -->
    <div class="app-body">
      <!-- Tree / Table View -->
      <div class="main-content" :class="{ 'with-detail': !!selectedPerson }">
        <div class="scroll-area">
          <TreeView
            v-if="currentView === 'tree'"
            :highlightIds="highlightIds"
            @select="selectPerson"
            @edit="openEdit"
            @add-child="openAddChild"
            @delete="confirmDelete"
          />
          <TableView
            v-else
            :members="displayMembers"
            :highlightIds="highlightIds"
            @select="selectPerson"
            @edit="openEdit"
            @add-child="openAddChild"
            @delete="confirmDelete"
          />
        </div>
      </div>

      <!-- Detail panel -->
      <MemberDetail
        :person="selectedPerson"
        @close="selectedPerson = null"
        @select="selectPerson"
        @edit="openEdit"
        @add-child="openAddChild"
        @delete="confirmDelete"
      />
    </div>

    <!-- Loading overlay -->
    <div v-if="store.loading" class="loading-overlay">
      <div class="loading-spinner">🌳</div>
      <p>Memuat data...</p>
    </div>

    <!-- MODALS -->
    <MemberForm
      v-if="showForm"
      :mode="formMode"
      :person="editTarget"
      :parentPerson="addParent"
      @close="showForm = false"
      @saved="onSaved"
    />

    <ConfirmDialog
      v-if="showConfirm"
      :person="deleteTarget"
      @confirm="executeDelete"
      @cancel="showConfirm = false"
    />

    <!-- Toast -->
    <div class="toast-container">
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="toast"
        :class="`toast-${toast.type}`"
      >
        {{ toast.message }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { useFamilyStore } from "./stores/family.js";
import TreeView from "./components/TreeVue.vue";
import TableView from "./components/TableView.vue";
import MemberDetail from "./components/MemberDetail.vue";
import MemberForm from "./components/MemberForm.vue";
import ConfirmDialog from "./components/ConfirmDialog.vue";

const store = useFamilyStore();

// State
const currentView = ref("tree");
const selectedPerson = ref(null);
const showForm = ref(false);
const formMode = ref("add");
const editTarget = ref(null);
const addParent = ref(null);
const showConfirm = ref(false);
const deleteTarget = ref(null);
const editingName = ref(false);
const tempName = ref("");
const searchQ = ref("");
const toasts = ref([]);

// Computed
const maxGenPlusOne = computed(() => {
  const max = store.maxGeneration;
  return Array.from({ length: max + 1 }, (_, i) => i);
});

function genCount(gen) {
  return (store.byGeneration[gen] || []).length;
}

const highlightIds = computed(() => {
  if (!store.searchResults) return new Set();
  return new Set(store.searchResults.map((p) => p.id));
});

const displayMembers = computed(() => {
  if (store.searchResults) return store.searchResults;
  return store.memberList.sort((a, b) => a.id.localeCompare(b.id));
});

// Lifecycle
onMounted(async () => {
  await store.fetchTree();
  tempName.value = store.treeConfig.tree_name;
});

watch(
  () => store.treeConfig.tree_name,
  (v) => {
    tempName.value = v;
  },
);

// Methods
function selectPerson(person) {
  selectedPerson.value = person;
}

function openAddRoot() {
  if (!store.rootMember) return;
  addParent.value = store.rootMember;
  formMode.value = "add";
  editTarget.value = null;
  showForm.value = true;
}

function openAddChild(person) {
  addParent.value = person;
  formMode.value = "add";
  editTarget.value = null;
  showForm.value = true;
}

function openEdit(person) {
  editTarget.value = person;
  formMode.value = "edit";
  showForm.value = true;
}

function confirmDelete(person) {
  deleteTarget.value = person;
  showConfirm.value = true;
}

async function executeDelete() {
  if (!deleteTarget.value) return;
  try {
    await store.deleteMember(deleteTarget.value.id);
    if (selectedPerson.value?.id === deleteTarget.value.id) {
      selectedPerson.value = null;
    }
    showConfirm.value = false;
    showToast(`${deleteTarget.value.name} berhasil dihapus`, "success");
    deleteTarget.value = null;
  } catch (e) {
    showToast("Gagal menghapus anggota", "error");
  }
}

function onSaved() {
  showToast("Berhasil disimpan", "success");
}

async function saveName() {
  if (tempName.value) {
    await store.updateTreeName(tempName.value);
  }
  editingName.value = false;
}

async function handleSearch() {
  if (searchQ.value.trim().length < 2) {
    store.clearSearch();
    return;
  }
  await store.search(searchQ.value.trim());
}

function clearSearch() {
  searchQ.value = "";
  store.clearSearch();
}

function showToast(message, type = "success") {
  const id = Date.now();
  toasts.value.push({ id, message, type });
  setTimeout(() => {
    toasts.value = toasts.value.filter((t) => t.id !== id);
  }, 3000);
}
</script>

<style>
/* Global reset already in main.css */
</style>

<style scoped>
.app {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
}

/* ===== HEADER ===== */
.app-header {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 12px 24px;
  background: var(--ink);
  border-bottom: 3px solid var(--gold);
  flex-shrink: 0;
}

.header-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.brand-ornament {
  font-size: 28px;
  color: var(--gold);
}

.brand-sub {
  display: block;
  font-size: 10px;
  color: var(--ink-faint);
  text-transform: uppercase;
  letter-spacing: 1.5px;
}

.brand-title {
  font-family: "Cinzel", serif;
  font-size: 18px;
  color: var(--gold);
  font-weight: 700;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
}

.edit-hint {
  font-size: 12px;
  opacity: 0;
  transition: opacity 0.2s;
}
.brand-title:hover .edit-hint {
  opacity: 0.6;
}

.brand-input {
  background: transparent;
  border: 1px solid var(--gold);
  color: var(--gold);
  font-family: "Cinzel", serif;
  font-size: 18px;
  padding: 2px 8px;
  border-radius: 4px;
  width: 200px;
}

.header-center {
  flex: 1;
  display: flex;
  justify-content: center;
}

/* Search */
.search-bar {
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(201, 151, 58, 0.4);
  border-radius: 20px;
  padding: 6px 14px;
  gap: 8px;
  width: 320px;
  transition: all 0.2s;
}
.search-bar:focus-within {
  border-color: var(--gold);
  background: rgba(255, 255, 255, 0.12);
}

.search-icon {
  font-size: 14px;
  color: var(--ink-faint);
}

.search-bar input {
  background: transparent;
  border: none;
  color: white;
  font-size: 13px;
  flex: 1;
  padding: 0;
}
.search-bar input::placeholder {
  color: rgba(255, 255, 255, 0.35);
}
.search-bar input:focus {
  outline: none;
}

.search-clear {
  background: none;
  border: none;
  color: var(--ink-faint);
  cursor: pointer;
  font-size: 14px;
  padding: 0;
}
.search-clear:hover {
  color: white;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.view-toggle {
  display: flex;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(201, 151, 58, 0.3);
  border-radius: 6px;
  overflow: hidden;
}

.toggle-view-btn {
  padding: 6px 12px;
  background: none;
  border: none;
  color: rgba(255, 255, 255, 0.5);
  cursor: pointer;
  font-size: 12px;
  font-family: "Source Sans 3", sans-serif;
  transition: all 0.15s;
}
.toggle-view-btn.active {
  background: var(--gold);
  color: var(--ink);
  font-weight: 600;
}
.toggle-view-btn:not(.active):hover {
  color: white;
  background: rgba(255, 255, 255, 0.08);
}

/* Search banner */
.search-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 24px;
  background: var(--parchment-dark);
  border-bottom: 1px solid var(--gold-dark);
  font-size: 13px;
  color: var(--ink-light);
  flex-shrink: 0;
}

.search-result-count strong {
  color: var(--ink);
}

/* Stats bar */
.stats-bar {
  display: flex;
  align-items: center;
  gap: 0;
  padding: 6px 24px;
  background: var(--cream);
  border-bottom: 1px solid var(--parchment-dark);
  flex-shrink: 0;
  overflow-x: auto;
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 4px 16px;
  border-right: 1px solid var(--parchment-dark);
}

.stat-item.total {
  border-right: none;
}
.stat-item.total .stat-num {
  color: var(--crimson);
}

.stat-num {
  font-family: "Cinzel", serif;
  font-size: 16px;
  font-weight: 700;
  color: var(--gold-dark);
  line-height: 1;
}

.stat-label {
  font-size: 10px;
  color: var(--ink-faint);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-top: 2px;
}

.stat-divider {
  flex: 1;
}

/* Body */
.app-body {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.main-content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.scroll-area {
  flex: 1;
  overflow: auto;
}

/* Loading */
.loading-overlay {
  position: fixed;
  inset: 0;
  background: rgba(245, 240, 232, 0.85);
  backdrop-filter: blur(4px);
  z-index: 500;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
}

.loading-spinner {
  font-size: 48px;
  animation: spin 2s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
