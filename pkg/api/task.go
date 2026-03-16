//Файл содержит функции-обработчики для запроса "/api/task".

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"final-project/pkg/db"
	"final-project/pkg/nextdate"
)

type ResponseID struct {
	ID int64 `json:"id"`
}

func checkDate(task *db.Task) error {
	var next string
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(nextdate.DateFormat)
	}
	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		return errors.New("wrong date format")
	}
	if task.Repeat != "" {
		next, err = nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	if nextdate.AfterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(nextdate.DateFormat)
		} else {
			task.Date = next
		}
	}

	return nil

}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var id int64

	data, err := io.ReadAll(r.Body)
	if err != nil {
		ErrorJson(w, errors.New("error reading request body"), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	err = json.Unmarshal(data, &task)
	if err != nil {
		ErrorJson(w, errors.New("JSON deserialization error"), http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		ErrorJson(w, errors.New("title is empty"), http.StatusBadRequest)
		return
	}
	err = checkDate(&task)
	if err != nil {
		ErrorJson(w, err, http.StatusBadRequest)
		return
	}
	id, err = db.AddTask(&task)
	if err != nil {
		ErrorJson(w, err, http.StatusInternalServerError)
		return
	}

	res := ResponseID{
		ID: id,
	}

	err = writeJson(w, res)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}

}

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		err := fmt.Errorf("ID is required")
		ErrorJson(w, err, http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		if err.Error() == "task not found" {
			ErrorJson(w, err, http.StatusNotFound)
		} else {
			ErrorJson(w, err, http.StatusInternalServerError)
		}
		return
	}

	err = writeJson(w, task)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

func PutTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	data, err := io.ReadAll(r.Body)
	if err != nil {
		ErrorJson(w, errors.New("error reading request body"), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	err = json.Unmarshal(data, &task)
	if err != nil {
		ErrorJson(w, errors.New("JSON deserialization error"), http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		ErrorJson(w, errors.New("title is empty"), http.StatusBadRequest)
		return
	}
	err = checkDate(&task)
	if err != nil {
		ErrorJson(w, err, http.StatusBadRequest)
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		if err.Error() == "task not found" {
			ErrorJson(w, err, http.StatusNotFound)
		} else {
			ErrorJson(w, err, http.StatusInternalServerError)
		}
		return
	}

	err = writeEmptyJson(w)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		err := fmt.Errorf("ID is required")
		ErrorJson(w, err, http.StatusBadRequest)
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		if err.Error() == "task not found" {
			ErrorJson(w, err, http.StatusNotFound)
		} else {
			ErrorJson(w, err, http.StatusInternalServerError)
		}
		return
	}
	err = writeEmptyJson(w)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}
