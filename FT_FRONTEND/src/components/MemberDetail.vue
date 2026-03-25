<template>
  <div class="detail-panel" :class="{ open: person }">
    <template v-if="person">
      <div class="detail-header">
        <!-- Avatar large -->
        <div class="detail-avatar" :class="`avatar-${person.gender}`">
          <span v-if="!person.photo_url">{{ initial }}</span>
          <img v-else :src="person.photo_url" :alt="person.name" />
        </div>
        <div class="detail-name-block">
          <h2 class="detail-name">{{ person.name }}</h2>
          <div class="detail-badges">
            <span class="badge badge-id">{{
              person.is_root ? "ROOT" : person.id
            }}</span>
            <span class="badge badge-gen" v-if="!person.is_root"
              >Gen {{ person.generation }}</span
            >
            <span
              class="badge"
              :class="person.gender === 'male' ? 'badge-male' : 'badge-female'"
            >
              {{ person.gender === "male" ? "Laki-laki ♂" : "Perempuan ♀" }}
            </span>
            <span v-if="person.spouse_of_id" class="badge badge-spouse"
              >Mantu</span
            >
          </div>
        </div>
        <button class="detail-close" @click="$emit('close')">✕</button>
      </div>

      <div class="ornamental-divider">✦</div>

      <!-- Vitals -->
      <div class="detail-section">
        <div class="detail-row" v-if="person.birth_year || person.death_year">
          <span class="detail-label">Tahun</span>
          <span class="detail-value">
            {{ person.birth_year || "?" }}
            <template v-if="person.death_year">
              – {{ person.death_year }}</template
            >
            <span
              v-if="person.birth_year && !person.death_year"
              class="age-live"
            >
              ({{ currentYear - person.birth_year }} tahun)
            </span>
          </span>
        </div>

        <!-- Parent -->
        <div class="detail-row" v-if="parent">
          <span class="detail-label">Orangtua</span>
          <span class="detail-value link" @click="$emit('select', parent)">
            {{ parent.name }}
            <span class="badge badge-id small">{{ parent.id }}</span>
          </span>
        </div>

        <!-- Spouse of -->
        <div class="detail-row" v-if="spouseOf">
          <span class="detail-label">Pasangan dari</span>
          <span class="detail-value link" @click="$emit('select', spouseOf)">
            {{ spouseOf.name }}
            <span class="badge badge-id small">{{ spouseOf.id }}</span>
          </span>
        </div>

        <!-- Siblings -->
        <div class="detail-row" v-if="siblings.length">
          <span class="detail-label">Saudara</span>
          <span class="detail-value siblings">
            <span
              v-for="s in siblings"
              :key="s.id"
              class="sibling-tag"
              @click="$emit('select', s)"
            >
              {{ s.name }}
            </span>
          </span>
        </div>
      </div>

      <!-- Children -->
      <div class="detail-section" v-if="children.length">
        <div class="section-title">Anak ({{ children.length }})</div>
        <div class="children-list">
          <div
            v-for="child in children"
            :key="child.id"
            class="child-item"
            @click="$emit('select', child)"
          >
            <div class="child-avatar" :class="`avatar-${child.gender}`">
              {{ child.name.charAt(0) }}
            </div>
            <div class="child-info">
              <span class="child-name">{{ child.name }}</span>
              <span class="badge badge-id small">{{ child.id }}</span>
            </div>
            <!-- spouses of child -->
            <div class="child-spouses" v-if="store.spousesOf(child.id).length">
              <span
                v-for="sp in store.spousesOf(child.id)"
                :key="sp.id"
                class="spouse-mini"
              >
                ⚭ {{ sp.name }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Spouses -->
      <div class="detail-section" v-if="spouses.length">
        <div class="section-title">Pasangan ({{ spouses.length }})</div>
        <div class="children-list">
          <div
            v-for="sp in spouses"
            :key="sp.id"
            class="child-item"
            @click="$emit('select', sp)"
          >
            <div class="child-avatar" :class="`avatar-${sp.gender}`">
              {{ sp.name.charAt(0) }}
            </div>
            <div class="child-info">
              <span class="child-name">{{ sp.name }}</span>
              <span class="badge badge-id small">{{ sp.id }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Notes -->
      <div class="detail-section" v-if="person.notes">
        <div class="section-title">Catatan</div>
        <p class="detail-notes">{{ person.notes }}</p>
      </div>

      <!-- Actions -->
      <div class="detail-actions">
        <button class="btn btn-secondary" @click="$emit('edit', person)">
          ✎ Edit
        </button>
        <button
          class="btn btn-primary btn-sm"
          @click="$emit('add-child', person)"
        >
          ＋ Tambah Anak/Pasangan
        </button>
        <button
          v-if="!person.is_root"
          class="btn btn-danger btn-sm"
          @click="$emit('delete', person)"
        >
          ✕ Hapus
        </button>
      </div>
    </template>

    <!-- Empty state -->
    <div v-else class="detail-empty">
      <div class="empty-icon">🌳</div>
      <p>Pilih anggota keluarga untuk melihat detail</p>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { useFamilyStore } from "../stores/family.js";

const props = defineProps({
  person: { type: Object, default: null },
});

defineEmits(["close", "select", "edit", "add-child", "delete"]);

const store = useFamilyStore();
const currentYear = new Date().getFullYear();

const initial = computed(
  () => props.person?.name?.charAt(0)?.toUpperCase() || "?",
);

const parent = computed(() => {
  if (!props.person?.parent_id) return null;
  return store.members[props.person.parent_id] || null;
});

const spouseOf = computed(() => {
  if (!props.person?.spouse_of_id) return null;
  return store.members[props.person.spouse_of_id] || null;
});

const children = computed(() => {
  if (!props.person) return [];
  return store.childrenOf(props.person.id);
});

const spouses = computed(() => {
  if (!props.person) return [];
  return store.spousesOf(props.person.id);
});

const siblings = computed(() => {
  if (!props.person || !props.person.parent_id) return [];
  return store
    .childrenOf(props.person.parent_id)
    .filter((p) => p.id !== props.person.id);
});
</script>

<style scoped>
.detail-panel {
  width: 320px;
  flex-shrink: 0;
  background: var(--cream);
  border-left: 1px solid var(--gold-dark);
  height: 100%;
  overflow-y: auto;
  padding: 20px;
  transition: all 0.3s;
}

.detail-header {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  margin-bottom: 16px;
  position: relative;
}

.detail-avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-family: "Cinzel", serif;
  font-size: 22px;
  color: white;
  overflow: hidden;
}

.avatar-male {
  background: var(--male-border);
}
.avatar-female {
  background: var(--female-border);
}

.detail-name-block {
  flex: 1;
}

.detail-name {
  font-family: "Cinzel", serif;
  font-size: 18px;
  font-weight: 600;
  color: var(--ink);
  margin-bottom: 6px;
  line-height: 1.2;
}

.detail-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.detail-close {
  position: absolute;
  top: 0;
  right: 0;
  background: none;
  border: none;
  font-size: 16px;
  cursor: pointer;
  color: var(--ink-faint);
  padding: 4px;
}

.detail-section {
  margin-bottom: 16px;
}

.section-title {
  font-family: "Cinzel", serif;
  font-size: 11px;
  letter-spacing: 1.5px;
  text-transform: uppercase;
  color: var(--gold-dark);
  margin-bottom: 8px;
  border-bottom: 1px solid var(--parchment-dark);
  padding-bottom: 4px;
}

.detail-row {
  display: flex;
  gap: 10px;
  font-size: 13px;
  margin-bottom: 8px;
  align-items: flex-start;
}

.detail-label {
  color: var(--ink-faint);
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  min-width: 80px;
  padding-top: 2px;
}

.detail-value {
  color: var(--ink);
  flex: 1;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.detail-value.link {
  cursor: pointer;
  color: var(--gold-dark);
}
.detail-value.link:hover {
  color: var(--gold);
  text-decoration: underline;
}

.age-live {
  color: var(--sage);
  font-size: 12px;
}

.siblings {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.sibling-tag {
  padding: 2px 8px;
  background: var(--parchment-dark);
  border-radius: 10px;
  font-size: 12px;
  cursor: pointer;
  color: var(--ink-light);
}
.sibling-tag:hover {
  background: var(--gold-light);
}

.children-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.child-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.15s;
  flex-wrap: wrap;
}
.child-item:hover {
  background: var(--parchment-dark);
}

.child-avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: "Cinzel", serif;
  font-size: 12px;
  color: white;
  flex-shrink: 0;
}

.child-info {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
}

.child-name {
  font-size: 13px;
  color: var(--ink);
}

.child-spouses {
  width: 100%;
  padding-left: 36px;
}

.spouse-mini {
  font-size: 11px;
  color: var(--ink-faint);
  font-style: italic;
}

.small {
  font-size: 10px;
}

.detail-notes {
  font-size: 13px;
  color: var(--ink-light);
  font-style: italic;
  line-height: 1.5;
  background: var(--parchment-dark);
  padding: 8px 10px;
  border-radius: 4px;
  border-left: 3px solid var(--gold);
}

.detail-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding-top: 16px;
  border-top: 1px solid var(--parchment-dark);
  margin-top: 8px;
}

/* Empty */
.detail-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: var(--ink-faint);
  text-align: center;
  gap: 12px;
}

.empty-icon {
  font-size: 40px;
  opacity: 0.4;
}
.detail-empty p {
  font-size: 13px;
  font-style: italic;
}
</style>
