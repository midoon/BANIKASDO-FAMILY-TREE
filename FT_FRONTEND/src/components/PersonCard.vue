<template>
  <div
    class="person-card"
    :class="[
      `gender-${person.gender}`,
      person.spouse_of_id ? 'is-spouse' : '',
      person.is_root ? 'is-root' : '',
      isHighlighted ? 'highlighted' : '',
    ]"
    @click="$emit('select', person)"
  >
    <!-- Avatar -->
    <div class="card-avatar" :class="`avatar-${person.gender}`">
      <span v-if="!person.photo_url" class="avatar-initial">{{ initial }}</span>
      <img v-else :src="person.photo_url" :alt="person.name" />
    </div>

    <!-- Info -->
    <div class="card-body">
      <div class="card-name">{{ person.name }}</div>
      <div class="card-meta">
        <span class="badge badge-id">{{
          person.is_root ? "ROOT" : person.id
        }}</span>
        <span v-if="person.spouse_of_id" class="badge badge-spouse">Mantu</span>
        <span
          class="badge"
          :class="person.gender === 'male' ? 'badge-male' : 'badge-female'"
        >
          {{ person.gender === "male" ? "♂" : "♀" }}
        </span>
      </div>
      <div v-if="person.birth_year" class="card-years">
        {{ person.birth_year
        }}{{ person.death_year ? ` – ${person.death_year}` : "" }}
      </div>
    </div>

    <!-- Actions -->
    <div class="card-actions" @click.stop>
      <button class="action-btn" title="Edit" @click="$emit('edit', person)">
        ✎
      </button>
      <button
        class="action-btn action-add"
        title="Tambah Anak / Mantu"
        @click="$emit('add-child', person)"
      >
        ＋
      </button>
      <button
        v-if="!person.is_root"
        class="action-btn action-del"
        title="Hapus"
        @click="$emit('delete', person)"
      >
        ✕
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";

const props = defineProps({
  person: { type: Object, required: true },
  isHighlighted: { type: Boolean, default: false },
});

defineEmits(["select", "edit", "add-child", "delete"]);

const initial = computed(
  () => props.person.name?.charAt(0)?.toUpperCase() || "?",
);
</script>

<style scoped>
.person-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1.5px solid var(--gold-dark);
  background: var(--cream);
  cursor: pointer;
  transition: all 0.2s;
  position: relative;
  min-width: 180px;
  max-width: 220px;
}

.person-card:hover {
  box-shadow: 0 4px 16px var(--shadow);
  transform: translateY(-2px);
  border-color: var(--gold);
}

.person-card.highlighted {
  border-color: var(--gold);
  box-shadow: 0 0 0 3px rgba(201, 151, 58, 0.3);
  background: #fffdf5;
}

.person-card.is-root {
  border-color: var(--crimson);
  border-width: 2px;
  background: #fff8f8;
}

.person-card.gender-female {
  border-color: var(--female-border);
  background: var(--female-bg);
}

.person-card.gender-male {
  border-color: var(--male-border);
  background: var(--male-bg);
}

.person-card.is-spouse {
  border-style: dashed;
  opacity: 0.9;
}

.card-avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
}

.avatar-male {
  background: var(--male-border);
}
.avatar-female {
  background: var(--female-border);
}

.avatar-initial {
  color: white;
  font-family: "Cinzel", serif;
  font-size: 15px;
  font-weight: 600;
}

.card-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.card-body {
  flex: 1;
  min-width: 0;
}

.card-name {
  font-family: "Lora", serif;
  font-size: 13px;
  font-weight: 500;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-bottom: 4px;
}

.card-meta {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.card-years {
  font-size: 11px;
  color: var(--ink-faint);
  margin-top: 2px;
}

.card-actions {
  display: flex;
  flex-direction: column;
  gap: 3px;
  opacity: 0;
  transition: opacity 0.2s;
}

.person-card:hover .card-actions {
  opacity: 1;
}

.action-btn {
  width: 22px;
  height: 22px;
  border: none;
  border-radius: 4px;
  background: var(--parchment-dark);
  color: var(--ink-faint);
  cursor: pointer;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
}

.action-btn:hover {
  background: var(--gold);
  color: var(--ink);
}
.action-add:hover {
  background: var(--sage);
  color: white;
}
.action-del:hover {
  background: var(--crimson);
  color: white;
}
</style>
