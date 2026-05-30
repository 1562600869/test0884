package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Sprint struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type Requirement struct {
	ID               int64   `json:"id"`
	Title            string  `json:"title"`
	SprintID         int64   `json:"sprintId"`
	SprintName       string  `json:"sprintName"`
	Priority         string  `json:"priority"`
	EstimatedHours   float64 `json:"estimatedHours"`
	ActualHours      float64 `json:"actualHours"`
	Status           string  `json:"status"`
	PlannedEndDate   string  `json:"plannedEndDate"`
	ActualEndDate    string  `json:"actualEndDate"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        string  `json:"updatedAt"`
}

type ChangeRecord struct {
	ID              int64  `json:"id"`
	RequirementID   int64  `json:"requirementId"`
	RequirementTitle string `json:"requirementTitle"`
	ChangeType      string `json:"changeType"`
	OldValue        string `json:"oldValue"`
	NewValue        string `json:"newValue"`
	Remark          string `json:"remark"`
	CreatedAt       string `json:"createdAt"`
}

type SprintSummary struct {
	SprintID         int64   `json:"sprintId"`
	SprintName       string  `json:"sprintName"`
	TotalCount       int     `json:"totalCount"`
	CompletedCount   int     `json:"completedCount"`
	OnTimeCount      int     `json:"onTimeCount"`
	DelayedCount     int     `json:"delayedCount"`
	CancelledCount   int     `json:"cancelledCount"`
	CompletionRate   float64 `json:"completionRate"`
	OnTimeRate       float64 `json:"onTimeRate"`
	AvgDelayHours    float64 `json:"avgDelayHours"`
	TotalEstimated   float64 `json:"totalEstimated"`
	TotalActual      float64 `json:"totalActual"`
	ExcludedForDelay int     `json:"excludedForDelay"`
}

var db *sql.DB

func main() {
	port := flag.Int("port", 9700, "server port")
	flag.Parse()

	var err error
	db, err = sql.Open("sqlite3", "./requirement_review.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err = initDB(); err != nil {
		log.Fatal(err)
	}

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/api/sprints", handleSprints)
	http.HandleFunc("/api/sprints/", handleSprint)
	http.HandleFunc("/api/requirements", handleRequirements)
	http.HandleFunc("/api/requirements/", handleRequirement)
	http.HandleFunc("/api/changes", handleChanges)
	http.HandleFunc("/api/changes/", handleChange)
	http.HandleFunc("/api/summary/sprints", handleSprintSummaries)
	http.HandleFunc("/api/summary/sprints/", handleSprintSummary)
	http.HandleFunc("/api/summary/on-time-rate", handleOnTimeRate)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func initDB() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS sprints (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			start_date TEXT NOT NULL,
			end_date TEXT NOT NULL,
			description TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS requirements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			sprint_id INTEGER NOT NULL,
			priority TEXT NOT NULL,
			estimated_hours REAL DEFAULT 0,
			actual_hours REAL DEFAULT 0,
			status TEXT NOT NULL,
			planned_end_date TEXT,
			actual_end_date TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (sprint_id) REFERENCES sprints(id)
		)`,
		`CREATE TABLE IF NOT EXISTS change_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			requirement_id INTEGER NOT NULL,
			change_type TEXT NOT NULL,
			old_value TEXT,
			new_value TEXT,
			remark TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (requirement_id) REFERENCES requirements(id)
		)`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func handleSprints(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getSprints(w, r)
	case http.MethodPost:
		createSprint(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func handleSprint(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/sprints/")
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getSprint(w, r, id)
	case http.MethodPut:
		updateSprint(w, r, id)
	case http.MethodDelete:
		deleteSprint(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func getSprints(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, name, start_date, end_date, description, created_at 
		FROM sprints ORDER BY start_date DESC`)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	sprints := []Sprint{}
	for rows.Next() {
		var s Sprint
		if err := rows.Scan(&s.ID, &s.Name, &s.StartDate, &s.EndDate, &s.Description, &s.CreatedAt); err != nil {
			respondError(w, http.StatusInternalServerError, err)
			return
		}
		sprints = append(sprints, s)
	}
	respondJSON(w, sprints)
}

func getSprint(w http.ResponseWriter, r *http.Request, id int64) {
	var s Sprint
	err := db.QueryRow(`SELECT id, name, start_date, end_date, description, created_at 
		FROM sprints WHERE id = ?`, id).Scan(&s.ID, &s.Name, &s.StartDate, &s.EndDate, &s.Description, &s.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			respondError(w, http.StatusNotFound, fmt.Errorf("sprint not found"))
			return
		}
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, s)
}

func createSprint(w http.ResponseWriter, r *http.Request) {
	var s Sprint
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if s.Name == "" || s.StartDate == "" || s.EndDate == "" {
		respondError(w, http.StatusBadRequest, fmt.Errorf("name, start_date and end_date are required"))
		return
	}

	result, err := db.Exec(`INSERT INTO sprints (name, start_date, end_date, description) 
		VALUES (?, ?, ?, ?)`, s.Name, s.StartDate, s.EndDate, s.Description)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	s.ID, _ = result.LastInsertId()
	s.CreatedAt = time.Now().Format(time.RFC3339)
	respondJSON(w, s)
}

func updateSprint(w http.ResponseWriter, r *http.Request, id int64) {
	var s Sprint
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	_, err := db.Exec(`UPDATE sprints SET name=?, start_date=?, end_date=?, description=? WHERE id=?`,
		s.Name, s.StartDate, s.EndDate, s.Description, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	s.ID = id
	respondJSON(w, s)
}

func deleteSprint(w http.ResponseWriter, r *http.Request, id int64) {
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM requirements WHERE sprint_id = ?`, id).Scan(&count)
	if count > 0 {
		respondError(w, http.StatusBadRequest, fmt.Errorf("cannot delete sprint with requirements"))
		return
	}

	_, err := db.Exec(`DELETE FROM sprints WHERE id=?`, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, map[string]string{"status": "success"})
}

func handleRequirements(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getRequirements(w, r)
	case http.MethodPost:
		createRequirement(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func handleRequirement(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/requirements/")
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getRequirement(w, r, id)
	case http.MethodPut:
		updateRequirement(w, r, id)
	case http.MethodDelete:
		deleteRequirement(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func getRequirements(w http.ResponseWriter, r *http.Request) {
	sprintID := r.URL.Query().Get("sprintId")
	status := r.URL.Query().Get("status")
	priority := r.URL.Query().Get("priority")

	query := `SELECT r.id, r.title, r.sprint_id, s.name, r.priority, r.estimated_hours, 
		r.actual_hours, r.status, r.planned_end_date, r.actual_end_date, r.created_at, r.updated_at 
		FROM requirements r LEFT JOIN sprints s ON r.sprint_id = s.id WHERE 1=1`
	var args []interface{}

	if sprintID != "" {
		query += " AND r.sprint_id = ?"
		args = append(args, sprintID)
	}
	if status != "" {
		query += " AND r.status = ?"
		args = append(args, status)
	}
	if priority != "" {
		query += " AND r.priority = ?"
		args = append(args, priority)
	}
	query += " ORDER BY r.created_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	reqs := []Requirement{}
	for rows.Next() {
		var r Requirement
		if err := rows.Scan(&r.ID, &r.Title, &r.SprintID, &r.SprintName, &r.Priority, 
			&r.EstimatedHours, &r.ActualHours, &r.Status, &r.PlannedEndDate, &r.ActualEndDate, 
			&r.CreatedAt, &r.UpdatedAt); err != nil {
			respondError(w, http.StatusInternalServerError, err)
			return
		}
		reqs = append(reqs, r)
	}
	respondJSON(w, reqs)
}

func getRequirement(w http.ResponseWriter, r *http.Request, id int64) {
	var req Requirement
	err := db.QueryRow(`SELECT r.id, r.title, r.sprint_id, s.name, r.priority, r.estimated_hours, 
		r.actual_hours, r.status, r.planned_end_date, r.actual_end_date, r.created_at, r.updated_at 
		FROM requirements r LEFT JOIN sprints s ON r.sprint_id = s.id WHERE r.id = ?`, id).Scan(
		&req.ID, &req.Title, &req.SprintID, &req.SprintName, &req.Priority, &req.EstimatedHours,
		&req.ActualHours, &req.Status, &req.PlannedEndDate, &req.ActualEndDate, &req.CreatedAt, &req.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			respondError(w, http.StatusNotFound, fmt.Errorf("requirement not found"))
			return
		}
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, req)
}

func createRequirement(w http.ResponseWriter, r *http.Request) {
	var req Requirement
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if req.Title == "" || req.SprintID == 0 || req.Priority == "" || req.Status == "" {
		respondError(w, http.StatusBadRequest, fmt.Errorf("title, sprint_id, priority and status are required"))
		return
	}

	validPriorities := map[string]bool{"P0": true, "P1": true, "P2": true, "P3": true}
	validStatuses := map[string]bool{"待开发": true, "开发中": true, "测试中": true, "已上线": true, "已延期": true, "已取消": true}

	if !validPriorities[req.Priority] {
		respondError(w, http.StatusBadRequest, fmt.Errorf("invalid priority, must be P0/P1/P2/P3"))
		return
	}
	if !validStatuses[req.Status] {
		respondError(w, http.StatusBadRequest, fmt.Errorf("invalid status"))
		return
	}

	now := time.Now().Format(time.RFC3339)
	result, err := db.Exec(`INSERT INTO requirements (title, sprint_id, priority, estimated_hours, 
		actual_hours, status, planned_end_date, actual_end_date, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Title, req.SprintID, req.Priority, req.EstimatedHours, req.ActualHours, req.Status,
		req.PlannedEndDate, req.ActualEndDate, now, now)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	req.ID, _ = result.LastInsertId()

	err = db.QueryRow(`SELECT r.id, r.title, r.sprint_id, s.name, r.priority, r.estimated_hours, 
		r.actual_hours, r.status, r.planned_end_date, r.actual_end_date, r.created_at, r.updated_at 
		FROM requirements r LEFT JOIN sprints s ON r.sprint_id = s.id WHERE r.id = ?`, req.ID).Scan(
		&req.ID, &req.Title, &req.SprintID, &req.SprintName, &req.Priority,
		&req.EstimatedHours, &req.ActualHours, &req.Status, &req.PlannedEndDate,
		&req.ActualEndDate, &req.CreatedAt, &req.UpdatedAt)

	respondJSON(w, req)
}

func updateRequirement(w http.ResponseWriter, r *http.Request, id int64) {
	var oldReq Requirement
	err := db.QueryRow(`SELECT title, sprint_id, priority, estimated_hours, actual_hours, status, 
		planned_end_date, actual_end_date FROM requirements WHERE id = ?`, id).Scan(
		&oldReq.Title, &oldReq.SprintID, &oldReq.Priority, &oldReq.EstimatedHours, 
		&oldReq.ActualHours, &oldReq.Status, &oldReq.PlannedEndDate, &oldReq.ActualEndDate)
	if err != nil {
		if err == sql.ErrNoRows {
			respondError(w, http.StatusNotFound, fmt.Errorf("requirement not found"))
			return
		}
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	var newReq Requirement
	if err := json.NewDecoder(r.Body).Decode(&newReq); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	validPriorities := map[string]bool{"P0": true, "P1": true, "P2": true, "P3": true}
	validStatuses := map[string]bool{"待开发": true, "开发中": true, "测试中": true, "已上线": true, "已延期": true, "已取消": true}

	if !validPriorities[newReq.Priority] {
		respondError(w, http.StatusBadRequest, fmt.Errorf("invalid priority, must be P0/P1/P2/P3"))
		return
	}
	if !validStatuses[newReq.Status] {
		respondError(w, http.StatusBadRequest, fmt.Errorf("invalid status"))
		return
	}

	now := time.Now().Format(time.RFC3339)
	_, err = db.Exec(`UPDATE requirements SET title=?, sprint_id=?, priority=?, estimated_hours=?, 
		actual_hours=?, status=?, planned_end_date=?, actual_end_date=?, updated_at=? WHERE id=?`,
		newReq.Title, newReq.SprintID, newReq.Priority, newReq.EstimatedHours, newReq.ActualHours,
		newReq.Status, newReq.PlannedEndDate, newReq.ActualEndDate, now, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	detectChanges(id, oldReq, newReq)

	err = db.QueryRow(`SELECT r.id, r.title, r.sprint_id, s.name, r.priority, r.estimated_hours, 
		r.actual_hours, r.status, r.planned_end_date, r.actual_end_date, r.created_at, r.updated_at 
		FROM requirements r LEFT JOIN sprints s ON r.sprint_id = s.id WHERE r.id = ?`, id).Scan(
		&newReq.ID, &newReq.Title, &newReq.SprintID, &newReq.SprintName, &newReq.Priority,
		&newReq.EstimatedHours, &newReq.ActualHours, &newReq.Status, &newReq.PlannedEndDate,
		&newReq.ActualEndDate, &newReq.CreatedAt, &newReq.UpdatedAt)

	respondJSON(w, newReq)
}

func detectChanges(reqID int64, old, new Requirement) {
	changeType := ""
	oldVal := ""
	newVal := ""

	if old.Status != new.Status {
		if new.Status == "已延期" {
			changeType = "延期"
		} else if new.Status == "已取消" {
			changeType = "取消"
		} else {
			changeType = "状态变化"
		}
		oldVal = old.Status
		newVal = new.Status
	} else if old.Priority != new.Priority {
		changeType = "优先级变化"
		oldVal = old.Priority
		newVal = new.Priority
	} else if old.EstimatedHours < new.EstimatedHours {
		changeType = "范围扩大"
		oldVal = fmt.Sprintf("%.1f小时", old.EstimatedHours)
		newVal = fmt.Sprintf("%.1f小时", new.EstimatedHours)
	} else if old.EstimatedHours > new.EstimatedHours {
		changeType = "范围缩小"
		oldVal = fmt.Sprintf("%.1f小时", old.EstimatedHours)
		newVal = fmt.Sprintf("%.1f小时", new.EstimatedHours)
	} else if old.PlannedEndDate != new.PlannedEndDate {
		changeType = "延期"
		oldVal = old.PlannedEndDate
		newVal = new.PlannedEndDate
	}

	if changeType != "" {
		db.Exec(`INSERT INTO change_records (requirement_id, change_type, old_value, new_value, remark) 
			VALUES (?, ?, ?, ?, ?)`, reqID, changeType, oldVal, newVal, "")
	}
}

func deleteRequirement(w http.ResponseWriter, r *http.Request, id int64) {
	_, err := db.Exec(`DELETE FROM change_records WHERE requirement_id=?`, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	_, err = db.Exec(`DELETE FROM requirements WHERE id=?`, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, map[string]string{"status": "success"})
}

func handleChanges(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getChanges(w, r)
	case http.MethodPost:
		createChange(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func handleChange(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/changes/")
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	switch r.Method {
	case http.MethodDelete:
		deleteChange(w, r, id)
	default:
		respondError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
	}
}

func getChanges(w http.ResponseWriter, r *http.Request) {
	requirementID := r.URL.Query().Get("requirementId")

	query := `SELECT c.id, c.requirement_id, r.title, c.change_type, c.old_value, c.new_value, c.remark, c.created_at 
		FROM change_records c LEFT JOIN requirements r ON c.requirement_id = r.id WHERE 1=1`
	var args []interface{}

	if requirementID != "" {
		query += " AND c.requirement_id = ?"
		args = append(args, requirementID)
	}
	query += " ORDER BY c.created_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	changes := []ChangeRecord{}
	for rows.Next() {
		var c ChangeRecord
		if err := rows.Scan(&c.ID, &c.RequirementID, &c.RequirementTitle, &c.ChangeType, 
			&c.OldValue, &c.NewValue, &c.Remark, &c.CreatedAt); err != nil {
			respondError(w, http.StatusInternalServerError, err)
			return
		}
		changes = append(changes, c)
	}
	respondJSON(w, changes)
}

func createChange(w http.ResponseWriter, r *http.Request) {
	var c ChangeRecord
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	if c.RequirementID == 0 || c.ChangeType == "" {
		respondError(w, http.StatusBadRequest, fmt.Errorf("requirement_id and change_type are required"))
		return
	}

	validChangeTypes := map[string]bool{
		"范围扩大":   true,
		"范围缩小":   true,
		"优先级变化": true,
		"延期":      true,
		"取消":      true,
		"状态变化":   true,
	}
	if !validChangeTypes[c.ChangeType] {
		respondError(w, http.StatusBadRequest, fmt.Errorf("invalid change_type, must be 范围扩大/范围缩小/优先级变化/延期/取消/状态变化"))
		return
	}

	result, err := db.Exec(`INSERT INTO change_records (requirement_id, change_type, old_value, new_value, remark) 
		VALUES (?, ?, ?, ?, ?)`, c.RequirementID, c.ChangeType, c.OldValue, c.NewValue, c.Remark)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	c.ID, _ = result.LastInsertId()
	c.CreatedAt = time.Now().Format(time.RFC3339)
	respondJSON(w, c)
}

func deleteChange(w http.ResponseWriter, r *http.Request, id int64) {
	_, err := db.Exec(`DELETE FROM change_records WHERE id=?`, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, map[string]string{"status": "success"})
}

func handleSprintSummaries(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, name, start_date, end_date FROM sprints ORDER BY start_date DESC`)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	summaries := []SprintSummary{}
	for rows.Next() {
		var s Sprint
		if err := rows.Scan(&s.ID, &s.Name, &s.StartDate, &s.EndDate); err != nil {
			respondError(w, http.StatusInternalServerError, err)
			return
		}
		summary := calculateSprintSummary(s)
		summaries = append(summaries, summary)
	}
	respondJSON(w, summaries)
}

func handleSprintSummary(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/summary/sprints/")
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	var s Sprint
	err = db.QueryRow(`SELECT id, name, start_date, end_date FROM sprints WHERE id=?`, id).Scan(
		&s.ID, &s.Name, &s.StartDate, &s.EndDate)
	if err != nil {
		if err == sql.ErrNoRows {
			respondError(w, http.StatusNotFound, fmt.Errorf("sprint not found"))
			return
		}
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	summary := calculateSprintSummary(s)
	respondJSON(w, summary)
}

func calculateSprintSummary(s Sprint) SprintSummary {
	summary := SprintSummary{
		SprintID:   s.ID,
		SprintName: s.Name,
	}

	rows, err := db.Query(`SELECT status, planned_end_date, actual_end_date, estimated_hours, actual_hours 
		FROM requirements WHERE sprint_id=?`, s.ID)
	if err != nil {
		return summary
	}
	defer rows.Close()

	sprintEnd, _ := time.Parse("2006-01-02", s.EndDate)
	var totalDelayHours float64
	var validDelayedCount int

	for rows.Next() {
		var status, plannedEnd, actualEnd string
		var estimated, actual float64
		rows.Scan(&status, &plannedEnd, &actualEnd, &estimated, &actual)

		summary.TotalCount++
		summary.TotalEstimated += estimated
		summary.TotalActual += actual

		switch status {
		case "已上线":
			summary.CompletedCount++
			if actualEnd != "" {
				actualEndTime, _ := time.Parse("2006-01-02", actualEnd)
				if !actualEndTime.After(sprintEnd) {
					summary.OnTimeCount++
				} else {
					delay := actualEndTime.Sub(sprintEnd).Hours()
					if estimated > 0 {
						totalDelayHours += delay
						validDelayedCount++
					} else {
						summary.ExcludedForDelay++
					}
					summary.DelayedCount++
				}
			} else {
				summary.OnTimeCount++
			}
		case "已延期":
			summary.DelayedCount++
			if plannedEnd != "" && actualEnd != "" {
				pEnd, _ := time.Parse("2006-01-02", plannedEnd)
				aEnd, _ := time.Parse("2006-01-02", actualEnd)
				if aEnd.After(pEnd) {
					delay := aEnd.Sub(pEnd).Hours()
					if estimated > 0 {
						totalDelayHours += delay
						validDelayedCount++
					} else {
						summary.ExcludedForDelay++
					}
				}
			} else if estimated == 0 {
				summary.ExcludedForDelay++
			}
		case "已取消":
			summary.CancelledCount++
		}
	}

	if summary.TotalCount > 0 {
		summary.CompletionRate = float64(summary.CompletedCount) / float64(summary.TotalCount) * 100
	}
	if summary.CompletedCount > 0 {
		summary.OnTimeRate = float64(summary.OnTimeCount) / float64(summary.CompletedCount) * 100
	}
	if validDelayedCount > 0 {
		summary.AvgDelayHours = totalDelayHours / float64(validDelayedCount)
	}

	return summary
}

func handleOnTimeRate(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, name, start_date, end_date FROM sprints ORDER BY start_date`)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	type OnTimeRateItem struct {
		SprintID    int64   `json:"sprintId"`
		SprintName  string  `json:"sprintName"`
		TotalCount  int     `json:"totalCount"`
		OnTimeCount int     `json:"onTimeCount"`
		OnTimeRate  float64 `json:"onTimeRate"`
		Message     string  `json:"message,omitempty"`
	}

	rates := []OnTimeRateItem{}
	for rows.Next() {
		var s Sprint
		if err := rows.Scan(&s.ID, &s.Name, &s.StartDate, &s.EndDate); err != nil {
			continue
		}

		sprintEnd, _ := time.Parse("2006-01-02", s.EndDate)
		var total, completed, onTime int

		reqRows, _ := db.Query(`SELECT status, actual_end_date FROM requirements WHERE sprint_id=?`, s.ID)
		for reqRows.Next() {
			var status, actualEnd string
			reqRows.Scan(&status, &actualEnd)
			total++
			if status == "已上线" {
				completed++
				if actualEnd != "" {
					actualEndTime, _ := time.Parse("2006-01-02", actualEnd)
					if !actualEndTime.After(sprintEnd) {
						onTime++
					}
				} else {
					onTime++
				}
			}
		}
		reqRows.Close()

		item := OnTimeRateItem{
			SprintID:    s.ID,
			SprintName:  s.Name,
			TotalCount:  total,
			OnTimeCount: onTime,
		}

		if completed == 0 {
			item.Message = "本迭代暂无已完成需求"
		} else {
			item.OnTimeRate = float64(onTime) / float64(total) * 100
		}
		rates = append(rates, item)
	}
	respondJSON(w, rates)
}

func parseID(path, prefix string) (int64, error) {
	idStr := strings.TrimPrefix(path, prefix)
	return strconv.ParseInt(idStr, 10, 64)
}
