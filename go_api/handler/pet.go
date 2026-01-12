package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"go-api/model"
	"go-api/repository"
)

type PetHandler struct {
	Repo *repository.PetRepository
}

func (h *PetHandler) CreatePet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var pet model.Pet

	err := json.NewDecoder(r.Body).Decode(&pet)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid json"}`))
		return
	}

	id, err := h.Repo.Store(pet)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"cannot insert object"}`))
		return
	}

	pet, err = h.Repo.GetByID(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"cannot insert object"}`))
		return
	}

	json.NewEncoder(w).Encode(pet)

}

func (h *PetHandler) GetPets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid request"}`))
		return
	}

	w.Header().Set("Conctent-Type", "application/json")

	pets, err := h.Repo.GetAll()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"cannot get object"}`))
		return
	}

	json.NewEncoder(w).Encode(pets)

}

func (h *PetHandler) GetOnePet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid request"}`))
		return
	}

	w.Header().Set("Conctent-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/api/pets/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	pet, err := h.Repo.GetByID(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"object is not found"}`))
		return
	}

	json.NewEncoder(w).Encode(pet)

}

func (h *PetHandler) UpdatePet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/pets/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var pet model.Pet
	if err := json.NewDecoder(r.Body).Decode(&pet); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.Repo.Update(id, pet); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	pet, _ = h.Repo.GetByID(id)
	json.NewEncoder(w).Encode(pet)
}

func (h *PetHandler) DeletePet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/pets/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.Repo.Delete(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *PetHandler) HandlePet(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetOnePet(w, r)
	case http.MethodPut:
		h.UpdatePet(w, r)
	case http.MethodDelete:
		h.DeletePet(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *PetHandler) HandlePets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetPets(w, r)
	case http.MethodPost:
		h.CreatePet(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
