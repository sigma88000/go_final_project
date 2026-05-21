package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

type Task struct {
	ID      string `json:"id,omitempty"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat,omitempty"`
}

type tasksResponse struct {
	Tasks []Task `json:"tasks"`
}

type idResponse struct {
	ID string `json:"id"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, msg string, status int) {
	writeJSON(w, errorResponse{Error: msg}, status)
}

func statusFromError(err error) int {
	if err == nil {
		return http.StatusOK
	}

	switch err.Error() {
	case "invalid id", "invalid date":
		return http.StatusBadRequest
	case "task not found":
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func today() time.Time {
	return normalizeDate(time.Now())
}

func parseTaskDate(dateStr string, repeat string) (string, error) {
	now := today()

	if strings.TrimSpace(dateStr) == "" {
		return now.Format(dateFormat), nil
	}

	t, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		return "", errors.New("invalid date")
	}
	t = normalizeDate(t)

	if t.Before(now) {
		if strings.TrimSpace(repeat) == "" {
			return now.Format(dateFormat), nil
		}
		next, err := NextDate(now, dateStr, repeat)
		if err != nil {
			return "", err
		}
		return next, nil
	}

	return t.Format(dateFormat), nil
}

func decodeTask(r *http.Request) (Task, error) {
	var t Task
	err := json.NewDecoder(r.Body).Decode(&t)
	return t, err
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		editTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := decodeTask(r)
	if err != nil {
		writeError(w, "invalid json", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeError(w, "title is required", http.StatusBadRequest)
		return
	}

	if task.Repeat != "" {
		if _, err := NextDate(today(), today().Format(dateFormat), task.Repeat); err != nil {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	task.Date, err = parseTaskDate(task.Date, task.Repeat)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(db.Task{
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	})
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, idResponse{ID: strconv.FormatInt(id, 10)}, http.StatusOK)
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "id is required", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), statusFromError(err))
		return
	}

	writeJSON(w, Task{
		ID:      task.ID,
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	}, http.StatusOK)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := decodeTask(r)
	if err != nil {
		writeError(w, "invalid json", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.ID) == "" {
		writeError(w, "id is required", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(task.Title) == "" {
		writeError(w, "title is required", http.StatusBadRequest)
		return
	}

	if task.Repeat != "" {
		if _, err := NextDate(today(), today().Format(dateFormat), task.Repeat); err != nil {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	task.Date, err = parseTaskDate(task.Date, task.Repeat)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(db.Task{
		ID:      task.ID,
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	})
	if err != nil {
		writeError(w, err.Error(), statusFromError(err))
		return
	}

	writeJSON(w, map[string]string{}, http.StatusOK)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "id is required", http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeError(w, err.Error(), statusFromError(err))
		return
	}

	writeJSON(w, map[string]string{}, http.StatusOK)
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "id is required", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), statusFromError(err))
		return
	}

	if strings.TrimSpace(task.Repeat) == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeError(w, err.Error(), statusFromError(err))
			return
		}
		writeJSON(w, map[string]string{}, http.StatusOK)
		return
	}

	next, err := NextDate(today(), task.Date, task.Repeat)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	task.Date = next
	err = db.UpdateTask(task)
	if err != nil {
		writeError(w, err.Error(), statusFromError(err))
		return
	}

	writeJSON(w, map[string]string{}, http.StatusOK)
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	list, err := db.Tasks(50)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	res := tasksResponse{Tasks: make([]Task, 0, len(list))}
	for _, t := range list {
		res.Tasks = append(res.Tasks, Task{
			ID:      t.ID,
			Date:    t.Date,
			Title:   t.Title,
			Comment: t.Comment,
			Repeat:  t.Repeat,
		})
	}

	writeJSON(w, res, http.StatusOK)
}
