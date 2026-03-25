package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
)

// =====================
// DATA MODELS
// =====================

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

type RelationType string

const (
	RelationChild  RelationType = "child"
	RelationSpouse RelationType = "spouse"
)

type Person struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Gender     Gender `json:"gender"`
	BirthYear  *int   `json:"birth_year,omitempty"`
	DeathYear  *int   `json:"death_year,omitempty"`
	PhotoURL   string `json:"photo_url,omitempty"`
	Notes      string `json:"notes,omitempty"`
	ParentID   string `json:"parent_id,omitempty"`    // bloodline parent
	SpouseOfID string `json:"spouse_of_id,omitempty"` // if this person is spouse of someone
	IsRoot     bool   `json:"is_root"`
	Generation int    `json:"generation"` // 0 = root
}

type FamilyTree struct {
	RootID  string             `json:"root_id"`
	Name    string             `json:"name"` // e.g. "Bani Andi"
	Members map[string]*Person `json:"members"`
}

// =====================
// CODE GENERATION
// =====================

// getChildrenOf returns all children (bloodline) of a person, ordered by their child number
func getChildrenOf(parentID string, members map[string]*Person) []*Person {
	var children []*Person
	for _, p := range members {
		if p.ParentID == parentID && p.SpouseOfID == "" {
			children = append(children, p)
		}
	}
	sort.Slice(children, func(i, j int) bool {
		return extractChildNumber(children[i].ID) < extractChildNumber(children[j].ID)
	})
	return children
}

// extractChildNumber gets the last numeric segment from an ID like "01-02-03" -> 3
func extractChildNumber(id string) int {
	if id == "" {
		return 0
	}
	parts := strings.Split(id, "-")
	lastPart := parts[len(parts)-1]
	// ignore spouse suffixes
	if strings.HasPrefix(lastPart, "S") {
		if len(parts) < 2 {
			return 0
		}
		lastPart = parts[len(parts)-2]
	}
	n, _ := strconv.Atoi(lastPart)
	return n
}

// generateChildID generates the next available child ID for a parent
func generateChildID(parentID string, members map[string]*Person, isRoot bool) string {
	// count existing children
	count := 0
	for _, p := range members {
		if p.ParentID == parentID && p.SpouseOfID == "" {
			count++
		}
	}
	nextNum := fmt.Sprintf("%02d", count+1)

	if isRoot {
		return nextNum
	}
	return parentID + "-" + nextNum
}

// generateSpouseID generates a spouse ID for a given person
func generateSpouseID(personID string, members map[string]*Person) string {
	// count existing spouses
	count := 0
	for _, p := range members {
		if p.SpouseOfID == personID {
			count++
		}
	}
	return personID + "-S" + strconv.Itoa(count+1)
}

// getGeneration calculates generation from ID
func getGenerationFromID(id string, isRoot bool) int {
	if isRoot {
		return 0
	}
	parts := strings.Split(id, "-")
	gen := 0
	for _, p := range parts {
		if !strings.HasPrefix(p, "S") {
			gen++
		}
	}
	return gen
}

// =====================
// IN-MEMORY STORE
// =====================

type Store struct {
	mu   sync.RWMutex
	tree FamilyTree
}

var store = &Store{}

func init() {
	// Seed with example "Bani Andi"
	budi_gen := 1977
	joko_gen := 1980

	store.tree = FamilyTree{
		RootID: "root",
		Name:   "Bani Andi",
		Members: map[string]*Person{
			"root": {
				ID:         "root",
				Name:       "Andi",
				Gender:     GenderMale,
				BirthYear:  nil,
				IsRoot:     true,
				Generation: 0,
			},
			"01": {
				ID:         "01",
				Name:       "Budi",
				Gender:     GenderMale,
				BirthYear:  &budi_gen,
				ParentID:   "root",
				IsRoot:     false,
				Generation: 1,
			},
			"02": {
				ID:         "02",
				Name:       "Joko",
				Gender:     GenderMale,
				BirthYear:  &joko_gen,
				ParentID:   "root",
				IsRoot:     false,
				Generation: 1,
			},
			"01-01": {
				ID:         "01-01",
				Name:       "Ibnu",
				Gender:     GenderMale,
				ParentID:   "01",
				IsRoot:     false,
				Generation: 2,
			},
			"01-02": {
				ID:         "01-02",
				Name:       "Siti",
				Gender:     GenderFemale,
				ParentID:   "01",
				IsRoot:     false,
				Generation: 2,
			},
			"02-01": {
				ID:         "02-01",
				Name:       "Wisnu",
				Gender:     GenderMale,
				ParentID:   "02",
				IsRoot:     false,
				Generation: 2,
			},
			"02-01-S1": {
				ID:         "02-01-S1",
				Name:       "Dewi",
				Gender:     GenderFemale,
				SpouseOfID: "02-01",
				IsRoot:     false,
				Generation: 2,
			},
			"01-01-01": {
				ID:         "01-01-01",
				Name:       "Ari",
				Gender:     GenderMale,
				ParentID:   "01-01",
				IsRoot:     false,
				Generation: 3,
			},
			"01-01-02": {
				ID:         "01-01-02",
				Name:       "Mai",
				Gender:     GenderFemale,
				ParentID:   "01-01",
				IsRoot:     false,
				Generation: 3,
			},
			"01-01-03": {
				ID:         "01-01-03",
				Name:       "Joni",
				Gender:     GenderMale,
				ParentID:   "01-01",
				IsRoot:     false,
				Generation: 3,
			},
			"02-01-01": {
				ID:         "02-01-01",
				Name:       "Sari",
				Gender:     GenderFemale,
				ParentID:   "02-01",
				IsRoot:     false,
				Generation: 3,
			},
		},
	}
}

// =====================
// HTTP HANDLERS
// =====================

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jsonResponse(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

// GET /api/tree
func getTree(w http.ResponseWriter, r *http.Request) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	jsonResponse(w, 200, store.tree)
}

// GET /api/members
func getMembers(w http.ResponseWriter, r *http.Request) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	// build list sorted by ID
	members := make([]*Person, 0, len(store.tree.Members))
	for _, p := range store.tree.Members {
		members = append(members, p)
	}
	sort.Slice(members, func(i, j int) bool {
		return members[i].ID < members[j].ID
	})
	jsonResponse(w, 200, members)
}

// GET /api/members/{id}
func getMember(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	store.mu.RLock()
	defer store.mu.RUnlock()

	p, ok := store.tree.Members[id]
	if !ok {
		jsonResponse(w, 404, map[string]string{"error": "member not found"})
		return
	}
	jsonResponse(w, 200, p)
}

// POST /api/members
// Body: { name, gender, birth_year?, notes?, parent_id, relation_type: "child"|"spouse" }
type AddMemberRequest struct {
	Name         string `json:"name"`
	Gender       Gender `json:"gender"`
	BirthYear    *int   `json:"birth_year,omitempty"`
	Notes        string `json:"notes,omitempty"`
	ParentID     string `json:"parent_id"`     // required (even for root context use "root")
	RelationType string `json:"relation_type"` // "child" or "spouse"
}

func addMember(w http.ResponseWriter, r *http.Request) {
	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" {
		jsonResponse(w, 400, map[string]string{"error": "name is required"})
		return
	}
	if req.ParentID == "" {
		jsonResponse(w, 400, map[string]string{"error": "parent_id is required"})
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	// check parent exists
	parent, ok := store.tree.Members[req.ParentID]
	if !ok {
		jsonResponse(w, 404, map[string]string{"error": "parent not found"})
		return
	}

	var newID string
	var spouseOfID string

	if req.RelationType == "spouse" {
		// spouse of parent
		newID = generateSpouseID(req.ParentID, store.tree.Members)
		spouseOfID = req.ParentID
	} else {
		// child
		newID = generateChildID(req.ParentID, store.tree.Members, parent.IsRoot)
	}

	gen := getGenerationFromID(newID, false)

	newPerson := &Person{
		ID:         newID,
		Name:       req.Name,
		Gender:     req.Gender,
		BirthYear:  req.BirthYear,
		Notes:      req.Notes,
		ParentID:   req.ParentID,
		SpouseOfID: spouseOfID,
		IsRoot:     false,
		Generation: gen,
	}

	if req.RelationType == "spouse" {
		newPerson.ParentID = ""
	}

	store.tree.Members[newID] = newPerson
	jsonResponse(w, 201, newPerson)
}

// PUT /api/members/{id}
type UpdateMemberRequest struct {
	Name      string `json:"name"`
	Gender    Gender `json:"gender"`
	BirthYear *int   `json:"birth_year,omitempty"`
	DeathYear *int   `json:"death_year,omitempty"`
	Notes     string `json:"notes,omitempty"`
	PhotoURL  string `json:"photo_url,omitempty"`
}

func updateMember(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req UpdateMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, 400, map[string]string{"error": "invalid request"})
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	p, ok := store.tree.Members[id]
	if !ok {
		jsonResponse(w, 404, map[string]string{"error": "member not found"})
		return
	}

	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Gender != "" {
		p.Gender = req.Gender
	}
	p.BirthYear = req.BirthYear
	p.DeathYear = req.DeathYear
	p.Notes = req.Notes
	p.PhotoURL = req.PhotoURL

	jsonResponse(w, 200, p)
}

// DELETE /api/members/{id}
func deleteMember(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	store.mu.Lock()
	defer store.mu.Unlock()

	if id == store.tree.RootID {
		jsonResponse(w, 400, map[string]string{"error": "cannot delete root member"})
		return
	}

	_, ok := store.tree.Members[id]
	if !ok {
		jsonResponse(w, 404, map[string]string{"error": "member not found"})
		return
	}

	// collect all IDs to delete (this person + all descendants + their spouses)
	toDelete := collectDescendants(id, store.tree.Members)
	toDelete[id] = true

	for delID := range toDelete {
		delete(store.tree.Members, delID)
	}

	jsonResponse(w, 200, map[string]interface{}{
		"deleted": len(toDelete),
		"ids":     keys(toDelete),
	})
}

func collectDescendants(parentID string, members map[string]*Person) map[string]bool {
	result := map[string]bool{}
	for id, p := range members {
		if p.ParentID == parentID || p.SpouseOfID == parentID {
			result[id] = true
			sub := collectDescendants(id, members)
			for k := range sub {
				result[k] = true
			}
		}
	}
	return result
}

func keys(m map[string]bool) []string {
	res := make([]string, 0, len(m))
	for k := range m {
		res = append(res, k)
	}
	return res
}

// GET /api/search?q=name
func searchMembers(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(r.URL.Query().Get("q"))
	if q == "" {
		jsonResponse(w, 400, map[string]string{"error": "q is required"})
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	var results []*Person
	for _, p := range store.tree.Members {
		if strings.Contains(strings.ToLower(p.Name), q) ||
			strings.Contains(strings.ToLower(p.ID), q) {
			results = append(results, p)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].ID < results[j].ID
	})

	jsonResponse(w, 200, results)
}

// GET /api/tree/config
func getTreeConfig(w http.ResponseWriter, r *http.Request) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	jsonResponse(w, 200, map[string]string{
		"root_id":   store.tree.RootID,
		"tree_name": store.tree.Name,
	})
}

// PUT /api/tree/config
func updateTreeConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if req.Name != "" {
		store.tree.Name = req.Name
	}
	jsonResponse(w, 200, map[string]string{"tree_name": store.tree.Name})
}

// =====================
// MAIN
// =====================

func main() {
	r := mux.NewRouter()
	r.Use(corsMiddleware)

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/tree", getTree).Methods("GET", "OPTIONS")
	api.HandleFunc("/tree/config", getTreeConfig).Methods("GET", "OPTIONS")
	api.HandleFunc("/tree/config", updateTreeConfig).Methods("PUT", "OPTIONS")
	api.HandleFunc("/members", getMembers).Methods("GET", "OPTIONS")
	api.HandleFunc("/members", addMember).Methods("POST", "OPTIONS")
	api.HandleFunc("/members/{id}", getMember).Methods("GET", "OPTIONS")
	api.HandleFunc("/members/{id}", updateMember).Methods("PUT", "OPTIONS")
	api.HandleFunc("/members/{id}", deleteMember).Methods("DELETE", "OPTIONS")
	api.HandleFunc("/search", searchMembers).Methods("GET", "OPTIONS")

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
