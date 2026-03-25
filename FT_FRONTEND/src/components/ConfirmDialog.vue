<template>
  <div class="modal-overlay" @click.self="$emit('cancel')">
    <div class="modal confirm-modal">
      <div class="confirm-icon">⚠️</div>
      <h3 class="modal-title">Konfirmasi Hapus</h3>
      <p class="confirm-text">
        Anda akan menghapus <strong>{{ person?.name }}</strong>
        <span class="badge badge-id">{{ person?.id }}</span>
      </p>
      <p class="confirm-warning" v-if="hasDescendants">
        ⚠️ Anggota ini memiliki keturunan. Semua anak, cucu, dan pasangan mereka
        juga akan ikut terhapus.
      </p>
      <div class="confirm-actions">
        <button class="btn btn-secondary" @click="$emit('cancel')">
          Batal
        </button>
        <button class="btn btn-danger" @click="$emit('confirm')">
          Ya, Hapus
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { useFamilyStore } from "../stores/family.js";

const props = defineProps({
  person: { type: Object, default: null },
});

defineEmits(["confirm", "cancel"]);

const store = useFamilyStore();
const hasDescendants = computed(() => {
  if (!props.person) return false;
  return (
    store.childrenOf(props.person.id).length > 0 ||
    store.spousesOf(props.person.id).length > 0
  );
});
</script>

<style scoped>
.confirm-modal {
  max-width: 380px;
  text-align: center;
}

.confirm-icon {
  font-size: 36px;
  margin-bottom: 10px;
}

.modal-title {
  margin-bottom: 12px;
}

.confirm-text {
  font-size: 14px;
  color: var(--ink-light);
  margin-bottom: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  flex-wrap: wrap;
}

.confirm-text strong {
  font-family: "Lora", serif;
  color: var(--ink);
}

.confirm-warning {
  background: #fff3cd;
  border: 1px solid #e6c200;
  border-radius: 6px;
  padding: 10px 14px;
  font-size: 13px;
  color: #856404;
  margin-bottom: 16px;
  text-align: left;
}

.confirm-actions {
  display: flex;
  justify-content: center;
  gap: 12px;
  margin-top: 16px;
}
</style>
