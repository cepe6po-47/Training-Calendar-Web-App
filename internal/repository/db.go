package repository

import (
	"database/sql"
	"errors"
	"time"

	"training-calendar/internal/models"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// EnsureDefaultUsers добавляет admin и employee если их нет
func (r *Repository) EnsureDefaultUsers() {
	var count int
	r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		_, err := r.db.Exec("INSERT INTO users (name, role) VALUES ($1, $2), ($3, $4)",
			"Иван Иванов", "admin", "Пётр Петров", "employee")
		if err != nil {
			println("Error inserting default users:", err.Error())
		}
	}
}

// User methods
func (r *Repository) GetUsers() ([]models.User, error) {
	rows, err := r.db.Query("SELECT id, name, role FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *Repository) GetUserByID(id int) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow("SELECT id, name, role FROM users WHERE id = $1", id).Scan(&u.ID, &u.Name, &u.Role)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Training methods
func (r *Repository) CreateTraining(t *models.Training) error {
	query := `INSERT INTO trainings (title, description, trainer_name, date_time, capacity, status)
			  VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`
	return r.db.QueryRow(query, t.Title, t.Description, t.TrainerName, t.DateTime, t.Capacity, t.Status).
		Scan(&t.ID, &t.CreatedAt)
}

func (r *Repository) GetTrainings(filterStatus, filterDate string) ([]models.Training, error) {
	query := `SELECT t.id, t.title, t.description, t.trainer_name, t.date_time, t.capacity, t.status, t.created_at,
			 (t.capacity - COALESCE(ec.enrolled_count, 0)) as available_seats
		  FROM trainings t
		  LEFT JOIN (
		      SELECT training_id, COUNT(*) as enrolled_count
		      FROM training_enrollments
		      WHERE status = 'active'
		      GROUP BY training_id
		  ) ec ON t.id = ec.training_id
		  WHERE 1=1`
	args := []interface{}{}
	argPos := 1
    
	if filterStatus != "" {
	    query += " AND t.status = $" + string(rune('0'+argPos))
	    args = append(args, filterStatus)
	    argPos++
	}
	if filterDate != "" {
	    query += " AND t.date_time::date = $" + string(rune('0'+argPos))
	    args = append(args, filterDate)
	    argPos++
	}
	query += " ORDER BY t.date_time"
    
	rows, err := r.db.Query(query, args...)
	if err != nil {
	    return nil, err
	}
	defer rows.Close()
    
	var trainings []models.Training
	for rows.Next() {
	    var t models.Training
	    if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.TrainerName, &t.DateTime, &t.Capacity, &t.Status, &t.CreatedAt, &t.AvailableSeats); err != nil {
		return nil, err
	    }
	    trainings = append(trainings, t)
	}
	return trainings, nil
    }

    func (r *Repository) GetTrainingByID(id int) (*models.Training, error) {
	var t models.Training
	query := `SELECT t.id, t.title, t.description, t.trainer_name, t.date_time, t.capacity, t.status, t.created_at,
			 (t.capacity - COALESCE(ec.enrolled_count, 0)) as available_seats
		  FROM trainings t
		  LEFT JOIN (
		      SELECT training_id, COUNT(*) as enrolled_count
		      FROM training_enrollments
		      WHERE status = 'active'
		      GROUP BY training_id
		  ) ec ON t.id = ec.training_id
		  WHERE t.id = $1`
	err := r.db.QueryRow(query, id).Scan(&t.ID, &t.Title, &t.Description, &t.TrainerName,
	    &t.DateTime, &t.Capacity, &t.Status, &t.CreatedAt, &t.AvailableSeats)
	if err != nil {
	    return nil, err
	}
	return &t, nil
    }

func (r *Repository) UpdateTraining(t *models.Training) error {
	query := `UPDATE trainings SET title=$1, description=$2, trainer_name=$3, date_time=$4, capacity=$5, status=$6
			  WHERE id=$7`
	_, err := r.db.Exec(query, t.Title, t.Description, t.TrainerName, t.DateTime, t.Capacity, t.Status, t.ID)
	return err
}

// Enrollment methods
func (r *Repository) EnrollUser(trainingID, userID int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверка, что тренинг ещё не начался
	var dateTime time.Time
	err = tx.QueryRow("SELECT date_time FROM trainings WHERE id = $1", trainingID).Scan(&dateTime)
	if err != nil {
		return err
	}
	if dateTime.Before(time.Now()) {
		return errors.New("training already started")
	}

	// Проверка мест (учитываем только активные записи)
	var available int
	err = tx.QueryRow(`SELECT capacity - (SELECT COUNT(*) FROM training_enrollments 
						WHERE training_id=$1 AND status='active') FROM trainings WHERE id=$1`, trainingID).Scan(&available)
	if err != nil {
		return err
	}
	if available <= 0 {
		return errors.New("no free seats")
	}

	// Проверяем, есть ли уже запись от этого пользователя
	var existingStatus string
	err = tx.QueryRow(`SELECT status FROM training_enrollments 
	                   WHERE training_id=$1 AND user_id=$2`, trainingID, userID).Scan(&existingStatus)
	if err == nil {
		// Запись существует
		if existingStatus == "active" {
			return errors.New("Вы уже записывались!")
		}
		// Если запись отменена, обновляем её на активную
		_, err = tx.Exec(`UPDATE training_enrollments SET status='active', created_at=NOW() 
		                  WHERE training_id=$1 AND user_id=$2`, trainingID, userID)
		if err != nil {
			return err
		}
		return tx.Commit()
	} else if err != sql.ErrNoRows {
		return err
	}

	// Записи нет — создаём новую
	_, err = tx.Exec(`INSERT INTO training_enrollments (training_id, user_id, status) VALUES ($1, $2, 'active')`,
		trainingID, userID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) CancelEnroll(trainingID, userID int) error {
	// Проверка, что тренинг ещё не начался
	var dateTime time.Time
	err := r.db.QueryRow("SELECT date_time FROM trainings WHERE id = $1", trainingID).Scan(&dateTime)
	if err != nil {
		return err
	}
	if dateTime.Before(time.Now()) {
		return errors.New("cannot cancel enrollment after training start")
	}
	_, err = r.db.Exec(`UPDATE training_enrollments SET status='canceled' 
	                    WHERE training_id=$1 AND user_id=$2 AND status='active'`, trainingID, userID)
	return err
}

type EnrollmentWithUser struct {
	ID         int       `json:"id"`
	TrainingID int       `json:"training_id"`
	UserID     int       `json:"user_id"`
	UserName   string    `json:"user_name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r *Repository) GetEnrollments(trainingID int) ([]EnrollmentWithUser, error) {
	rows, err := r.db.Query(`SELECT e.id, e.training_id, e.user_id, e.status, e.created_at, u.name 
	                         FROM training_enrollments e 
	                         JOIN users u ON e.user_id = u.id
	                         WHERE e.training_id = $1 ORDER BY e.created_at`, trainingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EnrollmentWithUser
	for rows.Next() {
		var e EnrollmentWithUser
		if err := rows.Scan(&e.ID, &e.TrainingID, &e.UserID, &e.Status, &e.CreatedAt, &e.UserName); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

func (r *Repository) GetMyEnrollments(userID int) ([]models.MyEnrollment, error) {
	rows, err := r.db.Query(`SELECT t.id, t.title, t.trainer_name, t.date_time, t.status, e.status 
	                         FROM trainings t 
	                         JOIN training_enrollments e ON t.id = e.training_id 
	                         WHERE e.user_id = $1 AND e.status = 'active'
	                         ORDER BY t.date_time`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []models.MyEnrollment
	for rows.Next() {
		var r models.MyEnrollment
		if err := rows.Scan(&r.TrainingID, &r.Title, &r.TrainerName, &r.DateTime, &r.Status, &r.EnrollmentStatus); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, nil
}

func (r *Repository) DeleteEnrollment(enrollmentID int) error {
	_, err := r.db.Exec("DELETE FROM training_enrollments WHERE id = $1", enrollmentID)
	return err
    }

    func (r *Repository) UpdateEnrollment(enrollmentID int, status string) error {
	_, err := r.db.Exec("UPDATE training_enrollments SET status = $1 WHERE id = $2", status, enrollmentID)
	return err
    }

    func (r *Repository) DeleteTraining(id int) error {
	// Сначала удаляем связанные записи (каскадное удаление настроено в БД)
	_, err := r.db.Exec("DELETE FROM trainings WHERE id = $1", id)
	return err
    }

    func (r *Repository) GetEnrollmentCount(trainingID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM training_enrollments WHERE training_id=$1 AND status='active'", trainingID).Scan(&count)
	return count, err
    }