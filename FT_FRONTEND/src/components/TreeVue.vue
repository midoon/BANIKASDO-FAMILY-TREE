<template>
  <div class="tree-view">
    <!-- Root node -->
    <div class="tree-root-row" v-if="root">
      <div class="root-label">⬟ ROOT</div>
      <PersonCard
        :person="root"
        :isHighlighted="highlightIds.has(root.id)"
        @select="$emit('select', $event)"
        @edit="$emit('edit', $event)"
        @add-child="$emit('add-child', $event)"
        @delete="$emit('delete', $event)"
      />
    </div>

    <!-- Generations -->
    <div v-for="gen in maxGen" :key="gen" class="generation-block">
      <div class="gen-header">
        <div class="gen-label">
          <span class="gen-roman">{{ romanize(gen) }}</span>
          <span class="gen-text">Generasi {{ gen }}</span>
        </div>
        <div class="gen-line"></div>
        <div class="gen-count">{{ membersByGen[gen]?.length || 0 }} orang</div>
      </div>

      <!-- Group members by family unit (parent) -->
      <div class="gen-families">
        <div
          v-for="family in getFamilyGroups(gen)"
          :key="family.parentId"
          class="family-group"
        >
          <!-- Parent connector label -->
          <div class="family-connector">
            <span class="connector-arrow">↳</span>
            <span class="connector-from">
              anak dari <strong>{{ getPersonName(family.parentId) }}</strong>
            </span>
          </div>

          <!-- Members in this family -->
          <div class="family-members">
            <div
              v-for="person in family.members"
              :key="person.id"
              class="member-unit"
            >
              <PersonCard
                :person="person"
                :isHighlighted="highlightIds.has(person.id)"
                @select="$emit('select', $event)"
                @edit="$emit('edit', $event)"
                @add-child="$emit('add-child', $event)"
                @delete="$emit('delete', $event)"
              />
              <!-- Spouses inline -->
              <div v-if="getSpouses(person.id).length" class="spouse-chain">
                <div
                  v-for="spouse in getSpouses(person.id)"
                  :key="spouse.id"
                  class="spouse-unit"
                >
                  <div class="spouse-connector">⚭</div>
                  <PersonCard
                    :person="spouse"
                    :isHighlighted="highlightIds.has(spouse.id)"
                    @select="$emit('select', $event)"
                    @edit="$emit('edit', $event)"
                    @add-child="$emit('add-child', $event)"
                    @delete="$emit('delete', $event)"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from "vue";
import { useFamilyStore } from "../stores/family.js";
import PersonCard from "./PersonCard.vue";

const props = defineProps({
  highlightIds: { type: Set, default: () => new Set() },
});

defineEmits(["select", "edit", "add-child", "delete"]);

const store = useFamilyStore();

const root = computed(() => store.rootMember);
const maxGen = computed(() => store.maxGeneration);
const membersByGen = computed(() => store.byGeneration);

function romanize(num) {
  const vals = [10, 9, 5, 4, 1];
  const syms = ["X", "IX", "V", "IV", "I"];
  let result = "";
  for (let i = 0; i < vals.length; i++) {
    while (num >= vals[i]) {
      result += syms[i];
      num -= vals[i];
    }
  }
  return result;
}

function getPersonName(id) {
  if (id === "root") return store.rootMember?.name || "Root";
  return store.members[id]?.name || id;
}

function getSpouses(personId) {
  return store.spousesOf(personId);
}

// Group members of a generation by their parent
function getFamilyGroups(gen) {
  const members = (membersByGen.value[gen] || []).filter(
    (p) => !p.spouse_of_id,
  );
  const grouped = {};

  for (const m of members) {
    const parentId = m.parent_id || "root";
    if (!grouped[parentId]) {
      grouped[parentId] = { parentId, members: [] };
    }
    grouped[parentId].members.push(m);
  }

  // Sort by parentId to maintain consistent ordering
  return Object.values(grouped).sort((a, b) =>
    a.parentId.localeCompare(b.parentId),
  );
}
</script>

<style scoped>
.tree-view {
  padding: 20px;
  min-width: 600px;
}

/* Root */
.tree-root-row {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 32px;
  padding-bottom: 24px;
  border-bottom: 2px solid var(--gold);
  justify-content: center;
}

.root-label {
  font-family: "Cinzel", serif;
  font-size: 11px;
  color: var(--crimson);
  letter-spacing: 2px;
  writing-mode: vertical-rl;
  text-orientation: mixed;
  transform: rotate(180deg);
}

/* Generation Block */
.generation-block {
  margin-bottom: 32px;
}

.gen-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}

.gen-label {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex-shrink: 0;
  width: 64px;
}

.gen-roman {
  font-family: "Cinzel", serif;
  font-size: 18px;
  font-weight: 700;
  color: var(--gold);
  line-height: 1;
}

.gen-text {
  font-size: 9px;
  color: var(--ink-faint);
  letter-spacing: 0.8px;
  text-transform: uppercase;
  margin-top: 2px;
}

.gen-line {
  flex: 1;
  height: 1px;
  background: linear-gradient(to right, var(--gold), transparent);
}

.gen-count {
  font-size: 11px;
  color: var(--ink-faint);
  flex-shrink: 0;
  font-style: italic;
}

/* Family group */
.gen-families {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding-left: 80px;
}

.family-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.family-connector {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--ink-faint);
}

.connector-arrow {
  color: var(--gold);
  font-size: 14px;
}

.connector-from strong {
  color: var(--ink-light);
  font-family: "Lora", serif;
  font-style: italic;
}

.family-members {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  padding-left: 16px;
  border-left: 2px solid var(--parchment-dark);
}

/* Member unit with spouse */
.member-unit {
  display: flex;
  align-items: center;
  gap: 0;
}

.spouse-chain {
  display: flex;
}

.spouse-unit {
  display: flex;
  align-items: center;
}

.spouse-connector {
  font-size: 16px;
  color: var(--gold);
  padding: 0 6px;
  opacity: 0.8;
}
</style>
