// Файл содержит функции-обработчики, указанные в Init().

package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"final-project/pkg/db"
	"final-project/pkg/nextdate"
)

const limit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	date := r.FormValue("date")
	if date == "" {
		http.Error(w, "missing 'date' parameter", http.StatusBadRequest)
		return
	}
	repeat := r.FormValue("repeat")
	if repeat == "" {
		http.Error(w, "missing 'repeat' parameter", http.StatusBadRequest)
		return
	}
	now := r.FormValue("now")
	if now == "" {
		now = time.Now().UTC().Format(nextdate.DateFormat)
	} else {
		_, err := time.Parse(nextdate.DateFormat, now)
		if err != nil {
			http.Error(w, "invalid 'now' parameter format", http.StatusBadRequest)
			return
		}
	}
	nowTime, err := time.Parse(nextdate.DateFormat, now)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	nextDate, err := nextdate.NextDate(nowTime, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDate))

}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		GetTaskHandler(w, r)
	case http.MethodPut:
		PutTaskHandler(w, r)
	case http.MethodDelete:
		DeleteTaskHandler(w, r)
	default:
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
	}
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorJson(w, fmt.Errorf("method not allowed"), http.StatusMethodNotAllowed)
	}
	tasks, err := db.Tasks(limit)
	if err != nil {
		ErrorJson(w, err, http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}
	}
	res := TasksResp{
		Tasks: tasks,
	}

	err = writeJson(w, res)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		err := fmt.Errorf("method not allowed")
		ErrorJson(w, err, http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		err := fmt.Errorf("ID is required")
		ErrorJson(w, err, http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		ErrorJson(w, err, http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			if err.Error() == "task not found" {
				ErrorJson(w, err, http.StatusNotFound)
			} else {
				ErrorJson(w, err, http.StatusInternalServerError)
			}
			return
		}
	} else {
		var next string
		now := time.Now()
		if task.Date == "" {
			task.Date = now.Format(nextdate.DateFormat)
		}

		next, err = nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			ErrorJson(w, err, http.StatusBadRequest)
			return
		}
		err = db.UpdateDate(next, id)
		if err != nil {
			if err.Error() == "task not found" {
				ErrorJson(w, err, http.StatusNotFound)
			} else {
				ErrorJson(w, err, http.StatusInternalServerError)
			}
			return
		}
	}

	err = writeEmptyJson(w)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task/done", taskDoneHandler)
}
