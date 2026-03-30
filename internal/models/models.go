package models

import (
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type Training struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	TrainerName string    `json:"trainer_name"`
	DateTime    time.Time `json:"date_time"`
	Capacity    int       `json:"capacity"`
	Status      string    `json:"status"` // planned, completed, canceled
	CreatedAt   time.Time `json:"created_at"`
	AvailableSeats int       `json:"available_seats"`
}

type TrainingEnrollment struct {
	ID         int       `json:"id"`
	TrainingID int       `json:"training_id"`
	UserID     int       `json:"user_id"`
	Status     string    `json:"status"` // active, canceled
	CreatedAt  time.Time `json:"created_at"`
}

type MyEnrollment struct {
	TrainingID      int       `json:"training_id"`
	Title           string    `json:"title"`
	TrainerName     string    `json:"trainer_name"`
	DateTime        time.Time `json:"date_time"`
	Status          string    `json:"status"`
	EnrollmentStatus string   `json:"enrollment_status"`
}