package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"strconv"

	"training-calendar/internal/middleware"
	"training-calendar/internal/models"
	"training-calendar/internal/repository"
)

type TrainingHandler struct {
	repo *repository.Repository
}

func NewTrainingHandler(repo *repository.Repository) *TrainingHandler {
	return &TrainingHandler{repo: repo}
}

func (h *TrainingHandler) CreateTraining(w http.ResponseWriter, r *http.Request) {
	var t models.Training
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	// Валидация
	if t.Capacity <= 0 {
		http.Error(w, "capacity must be positive", http.StatusBadRequest)
		return
	}
	if t.DateTime.Before(time.Now()) {
		http.Error(w, "date_time must be in the future", http.StatusBadRequest)
		return
	}
	t.Status = "planned" // при создании всегда planned
	if err := h.repo.CreateTraining(&t); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func (h *TrainingHandler) ListTrainings(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	date := r.URL.Query().Get("date")
	trainings, err := h.repo.GetTrainings(status, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for i := range trainings {
		count, _ := h.repo.GetEnrollmentCount(trainings[i].ID)
		trainings[i].AvailableSeats = trainings[i].Capacity - count
	}
	json.NewEncoder(w).Encode(trainings)
}

func (h *TrainingHandler) GetTraining(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	// idStr уже строка, но нужно преобразовать в int
	var id int
	_, err := fmt.Sscan(idStr, &id)
	if err != nil {
		http.Error(w, "Invalid training id", http.StatusBadRequest)
		return
	}
	training, err := h.repo.GetTrainingByID(id)
	if err != nil {
		http.Error(w, "Training not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(training)
}

func (h *TrainingHandler) UpdateTraining(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	var id int
	_, err := fmt.Sscan(idStr, &id)
	if err != nil {
		http.Error(w, "Invalid training id", http.StatusBadRequest)
		return
	}
	var t models.Training
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	t.ID = id
	// Валидация
	if t.Capacity <= 0 {
		http.Error(w, "capacity must be positive", http.StatusBadRequest)
		return
	}
	if t.DateTime.Before(time.Now()) {
		http.Error(w, "date_time must be in the future", http.StatusBadRequest)
		return
	}
	if err := h.repo.UpdateTraining(&t); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(t)
}

func (h *TrainingHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)
	idStr := r.PathValue("id")
	var id int
	_, err := fmt.Sscan(idStr, &id)
	if err != nil {
		http.Error(w, "Invalid training id", http.StatusBadRequest)
		return
	}
	if err := h.repo.EnrollUser(id, userID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "enrolled"})
}

func (h *TrainingHandler) CancelEnroll(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)
	idStr := r.PathValue("id")
	var id int
	_, err := fmt.Sscan(idStr, &id)
	if err != nil {
		http.Error(w, "Invalid training id", http.StatusBadRequest)
		return
	}
	if err := h.repo.CancelEnroll(id, userID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "canceled"})
}

func (h *TrainingHandler) GetEnrollments(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	var id int
	_, err := fmt.Sscan(idStr, &id)
	if err != nil {
		http.Error(w, "Invalid training id", http.StatusBadRequest)
		return
	}
	enrollments, err := h.repo.GetEnrollments(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(enrollments)
}

func (h *TrainingHandler) GetMyEnrollments(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)
	enrollments, err := h.repo.GetMyEnrollments(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(enrollments)
}

func (h *TrainingHandler) DeleteEnrollment(w http.ResponseWriter, r *http.Request) {
	enrollmentIDStr := r.PathValue("enrollment_id")
	id, err := strconv.Atoi(enrollmentIDStr)
	if err != nil {
	    http.Error(w, "Invalid enrollment id", http.StatusBadRequest)
	    return
	}
	if err := h.repo.DeleteEnrollment(id); err != nil {
	    http.Error(w, err.Error(), http.StatusInternalServerError)
	    return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TrainingHandler) UpdateEnrollment(w http.ResponseWriter, r *http.Request) {
    enrollmentIDStr := r.PathValue("id")
    var enrollmentID int
    _, err := fmt.Sscan(enrollmentIDStr, &enrollmentID)
    if err != nil {
        http.Error(w, "Invalid enrollment id", http.StatusBadRequest)
        return
    }

    var req struct {
        Status string `json:"status"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }
    if req.Status != "active" && req.Status != "canceled" {
        http.Error(w, "Status must be 'active' or 'canceled'", http.StatusBadRequest)
        return
    }

    if err := h.repo.UpdateEnrollment(enrollmentID, req.Status); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"message": "updated"})
}

    func (h *TrainingHandler) DeleteTraining(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	var id int
	_, err := fmt.Sscan(idStr, &id)
	if err != nil {
	    http.Error(w, "Invalid training id", http.StatusBadRequest)
	    return
	}
	if err := h.repo.DeleteTraining(id); err != nil {
	    http.Error(w, err.Error(), http.StatusInternalServerError)
	    return
	}
	w.WriteHeader(http.StatusNoContent)
    }