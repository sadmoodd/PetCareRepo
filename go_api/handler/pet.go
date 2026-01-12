package handler

import (
	"encoding/json"
	"net/http"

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

	w.Header().Set("Content-type", "application/json")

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
