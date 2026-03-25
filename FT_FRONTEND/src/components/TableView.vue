<template>
  <div class="table-view">
    <table class="member-table">
      <thead>
        <tr>
          <th>ID</th>
          <th>Nama</th>
          <th>Gen</th>
          <th>Jenis Kelamin</th>
          <th>Orangtua</th>
          <th>Pasangan dari</th>
          <th>Lahir</th>
          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="person in members"
          :key="person.id"
          :class="[
            `row-${person.gender}`,
            person.spouse_of_id ? 'row-spouse' : '',
            person.is_root ? 'row-root' : '',
            highlightIds.has(person.id) ? 'row-highlighted' : '',
          ]"
          @click="$emit('select', person)"
        >
          <td>
            <span class="badge badge-id">{{
              person.is_root ? "ROOT" : person.id
            }}</span>
          </td>
          <td class="name-cell">
            <div class="name-avatar" :class="`avatar-${person.gender}`">
              {{ person.name.charAt(0) }}
            </div>
            {{ person.name }}
          </td>
          <td>
            <span v-if="!person.is_root" class="badge badge-gen">{{
              person.generation
            }}</span>
            <span
              v-else
              class="badge"
              style="background: var(--crimson); color: white"
              >Root</span
            >
          </td>
          <td>
            <span
              class="badge"
              :class="person.gender === 'male' ? 'badge-male' : 'badge-female'"
            >
              {{ person.gender === "male" ? "♂ Laki-laki" : "♀ Perempuan" }}
            </span>
          </td>
          <td>
            <span
              v-if="getParent(person)"
              class="parent-link"
              @click.stop="$emit('select', getParent(person))"
            >
              {{ getParent(person).name }}
            </span>
            <span v-else class="empty-dash">—</span>
          </td>
          <td>
            <span
              v-if="getSpouseOf(person)"
              class="parent-link"
              @click.stop="$emit('select', getSpouseOf(person))"
            >
              {{ getSpouseOf(person).name }}
            </span>
            <span v-else class="empty-dash">—</span>
          </td>
          <td class="year-cell">{{ person.birth_year || "—" }}</td>
          <td class="action-cell" @click.stop>
            <button
              class="btn btn-secondary btn-sm"
              @click="$emit('edit', person)"
            >
              Edit
            </button>
            <button
              class="btn btn-primary btn-sm"
              @click="$emit('add-child', person)"
            >
              ＋
            </button>
            <button
              v-if="!person.is_root"
              class="btn btn-danger btn-sm"
              @click="$emit('delete', person)"
            >
              ✕
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { useFamilyStore } from "../stores/family.js";

const props = defineProps({
  members: { type: Array, required: true },
  highlightIds: { type: Set, default: () => new Set() },
});

defineEmits(["select", "edit", "add-child", "delete"]);

const store = useFamilyStore();

function getParent(person) {
  if (!person.parent_id) return null;
  return store.members[person.parent_id] || null;
}

function getSpouseOf(person) {
  if (!person.spouse_of_id) return null;
  return store.members[person.spouse_of_id] || null;
}
</script>

<style scoped>
.table-view {
  overflow-x: auto;
  padding: 16px;
}

.member-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.member-table th {
  font-family: "Cinzel", serif;
  font-size: 11px;
  letter-spacing: 1px;
  text-transform: uppercase;
  color: var(--gold-dark);
  padding: 10px 12px;
  text-align: left;
  border-bottom: 2px solid var(--gold);
  background: var(--cream);
  position: sticky;
  top: 0;
  z-index: 1;
}

.member-table td {
  padding: 8px 12px;
  border-bottom: 1px solid var(--parchment-dark);
  vertical-align: middle;
}

.member-table tr {
  cursor: pointer;
  transition: background 0.15s;
}

.member-table tr:hover td {
  background: var(--parchment-dark);
}

.row-root td {
  background: #fff8f8;
}
.row-spouse td {
  opacity: 0.85;
}

.row-highlighted td {
  background: #fffdf0 !important;
  border-left: 3px solid var(--gold);
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  font-family: "Lora", serif;
  font-size: 13px;
  font-weight: 500;
}

.name-avatar {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: "Cinzel", serif;
  font-size: 11px;
  color: white;
  flex-shrink: 0;
}
.avatar-male {
  background: var(--male-border);
}
.avatar-female {
  background: var(--female-border);
}

.parent-link {
  color: var(--gold-dark);
  cursor: pointer;
  font-style: italic;
}
.parent-link:hover {
  color: var(--gold);
  text-decoration: underline;
}

.empty-dash {
  color: var(--ink-faint);
}
.year-cell {
  font-size: 12px;
  color: var(--ink-faint);
}

.action-cell {
  display: flex;
  gap: 6px;
  align-items: center;
  min-width: 120px;
}
</style>
