<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal">
      <div class="modal-header">
        <h3 class="modal-title">{{ title }}</h3>
        <button class="modal-close" @click="$emit('close')">✕</button>
      </div>

      <!-- Mode info (add child / spouse) -->
      <div v-if="mode === 'add'" class="add-mode-info">
        <p class="info-text">
          Menambahkan ke: <strong>{{ parentPerson?.name }}</strong>
          <span class="badge badge-id">{{ parentPerson?.id || "ROOT" }}</span>
        </p>
        <div class="relation-toggle">
          <button
            class="toggle-btn"
            :class="{ active: form.relation_type === 'child' }"
            @click="form.relation_type = 'child'"
          >
            👶 Anak
          </button>
          <button
            class="toggle-btn"
            :class="{ active: form.relation_type === 'spouse' }"
            @click="form.relation_type = 'spouse'"
          >
            💍 Pasangan
          </button>
        </div>
        <div v-if="form.relation_type" class="id-preview">
          <span class="preview-label">ID yang akan dibuat:</span>
          <span class="badge badge-id">{{ previewId }}</span>
        </div>
      </div>

      <!-- Form -->
      <div class="form-group">
        <label>Nama *</label>
        <input
          v-model="form.name"
          type="text"
          placeholder="Nama lengkap"
          autofocus
        />
      </div>

      <div class="form-group">
        <label>Jenis Kelamin *</label>
        <select v-model="form.gender">
          <option value="">Pilih...</option>
          <option value="male">Laki-laki ♂</option>
          <option value="female">Perempuan ♀</option>
        </select>
      </div>

      <div class="form-row">
        <div class="form-group">
          <label>Tahun Lahir</label>
          <input
            v-model.number="form.birth_year"
            type="number"
            placeholder="e.g. 1980"
            min="1800"
            :max="currentYear"
          />
        </div>
        <div class="form-group">
          <label>Tahun Wafat</label>
          <input
            v-model.number="form.death_year"
            type="number"
            placeholder="e.g. 2020"
            min="1800"
            :max="currentYear"
          />
        </div>
      </div>

      <div class="form-group">
        <label>Catatan</label>
        <textarea
          v-model="form.notes"
          placeholder="Catatan tambahan..."
        ></textarea>
      </div>

      <div class="form-actions">
        <button class="btn btn-secondary" @click="$emit('close')">Batal</button>
        <button
          class="btn btn-primary"
          @click="handleSubmit"
          :disabled="!isValid"
        >
          {{ mode === "edit" ? "Simpan" : "Tambah" }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from "vue";
import { useFamilyStore } from "../stores/family.js";

const props = defineProps({
  mode: { type: String, default: "add" }, // 'add' | 'edit'
  person: { type: Object, default: null }, // for edit
  parentPerson: { type: Object, default: null }, // for add
});

const emit = defineEmits(["close", "saved"]);
const store = useFamilyStore();

const currentYear = new Date().getFullYear();

const form = ref({
  name: "",
  gender: "",
  birth_year: null,
  death_year: null,
  notes: "",
  relation_type: "child",
});

// populate form on edit
watch(
  () => props.person,
  (p) => {
    if (p && props.mode === "edit") {
      form.value = {
        name: p.name,
        gender: p.gender,
        birth_year: p.birth_year || null,
        death_year: p.death_year || null,
        notes: p.notes || "",
        relation_type: "child",
      };
    }
  },
  { immediate: true },
);

const title = computed(() => {
  if (props.mode === "edit") return `Edit: ${props.person?.name}`;
  return `Tambah Anggota`;
});

const isValid = computed(() => form.value.name && form.value.gender);

// Preview generated ID
const previewId = computed(() => {
  if (!props.parentPerson) return "?";
  const parentId = props.parentPerson.id;
  const isRoot = props.parentPerson.is_root;
  const members = store.members;

  if (form.value.relation_type === "spouse") {
    const spouseCount = Object.values(members).filter(
      (p) => p.spouse_of_id === parentId,
    ).length;
    return parentId + "-S" + (spouseCount + 1);
  } else {
    const childCount = Object.values(members).filter(
      (p) => p.parent_id === parentId && !p.spouse_of_id,
    ).length;
    const nextNum = String(childCount + 1).padStart(2, "0");
    if (isRoot) return nextNum;
    return parentId + "-" + nextNum;
  }
});

async function handleSubmit() {
  if (!isValid.value) return;

  try {
    if (props.mode === "edit") {
      await store.updateMember(props.person.id, {
        name: form.value.name,
        gender: form.value.gender,
        birth_year: form.value.birth_year || null,
        death_year: form.value.death_year || null,
        notes: form.value.notes,
      });
    } else {
      await store.addMember({
        name: form.value.name,
        gender: form.value.gender,
        birth_year: form.value.birth_year || null,
        notes: form.value.notes,
        parent_id: props.parentPerson.id,
        relation_type: form.value.relation_type,
      });
    }
    emit("saved");
    emit("close");
  } catch (e) {
    console.error(e);
  }
}
</script>

<style scoped>
.add-mode-info {
  background: var(--parchment-dark);
  border-radius: 6px;
  padding: 12px;
  margin-bottom: 16px;
}

.info-text {
  font-size: 13px;
  color: var(--ink-faint);
  margin-bottom: 10px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.info-text strong {
  color: var(--ink);
  font-family: "Lora", serif;
}

.relation-toggle {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.toggle-btn {
  flex: 1;
  padding: 8px;
  border: 1.5px solid var(--gold-dark);
  border-radius: 6px;
  background: var(--cream);
  color: var(--ink-faint);
  cursor: pointer;
  font-size: 13px;
  font-family: "Source Sans 3", sans-serif;
  transition: all 0.2s;
}

.toggle-btn.active {
  background: var(--gold);
  color: var(--ink);
  border-color: var(--gold);
  font-weight: 600;
}

.id-preview {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--ink-faint);
}

.preview-label {
  font-weight: 500;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
  padding-top: 16px;
  border-top: 1px solid var(--parchment-dark);
}
</style>
