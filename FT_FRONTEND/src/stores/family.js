import { defineStore } from "pinia";
import axios from "axios";

export const useFamilyStore = defineStore("family", {
  state: () => ({
    members: {},
    treeConfig: { root_id: "root", tree_name: "" },
    loading: false,
    error: null,
    searchResults: null,
    searchQuery: "",
  }),

  getters: {
    rootMember: (state) => state.members[state.treeConfig.root_id],

    memberList: (state) => Object.values(state.members),

    // Group by generation
    byGeneration: (state) => {
      const groups = {};
      for (const p of Object.values(state.members)) {
        const g = p.generation;
        if (!groups[g]) groups[g] = [];
        groups[g].push(p);
      }
      // sort each generation by ID
      for (const g in groups) {
        groups[g].sort((a, b) => a.id.localeCompare(b.id));
      }
      return groups;
    },

    maxGeneration: (state) => {
      let max = 0;
      for (const p of Object.values(state.members)) {
        if (p.generation > max) max = p.generation;
      }
      return max;
    },

    // Get children of a person
    childrenOf: (state) => (parentId) => {
      return Object.values(state.members)
        .filter((p) => p.parent_id === parentId && !p.spouse_of_id)
        .sort((a, b) => a.id.localeCompare(b.id));
    },

    // Get spouses of a person
    spousesOf: (state) => (personId) => {
      return Object.values(state.members)
        .filter((p) => p.spouse_of_id === personId)
        .sort((a, b) => a.id.localeCompare(b.id));
    },

    // Get parent of a person
    parentOf: (state) => (personId) => {
      const person = state.members[personId];
      if (!person || !person.parent_id) return null;
      return state.members[person.parent_id] || null;
    },
  },

  actions: {
    async fetchTree() {
      this.loading = true;
      try {
        const [treeRes, configRes] = await Promise.all([
          axios.get("/api/members"),
          axios.get("/api/tree/config"),
        ]);
        const membersArr = treeRes.data;
        const memberMap = {};
        for (const m of membersArr) memberMap[m.id] = m;
        this.members = memberMap;
        this.treeConfig = configRes.data;
      } catch (e) {
        this.error = e.message;
      } finally {
        this.loading = false;
      }
    },

    async addMember(payload) {
      const res = await axios.post("/api/members", payload);
      this.members[res.data.id] = res.data;
      return res.data;
    },

    async updateMember(id, payload) {
      const res = await axios.put(`/api/members/${id}`, payload);
      this.members[id] = res.data;
      return res.data;
    },

    async deleteMember(id) {
      const res = await axios.delete(`/api/members/${id}`);
      // refetch to ensure consistency after cascade delete
      await this.fetchTree();
      return res.data;
    },

    async search(q) {
      this.searchQuery = q;
      if (!q) {
        this.searchResults = null;
        return;
      }
      const res = await axios.get(`/api/search?q=${encodeURIComponent(q)}`);
      this.searchResults = res.data;
    },

    clearSearch() {
      this.searchResults = null;
      this.searchQuery = "";
    },

    async updateTreeName(name) {
      const res = await axios.put("/api/tree/config", { name });
      this.treeConfig.tree_name = res.data.tree_name;
    },
  },
});
