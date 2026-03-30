package bitrix

import (
	"log"
	"net/http"
)

type Processor interface {
	SyncBitrixToGithub(taskId string) error
	HandleBitrixAutomation(taskId string) error
}

func MakeHandler(p Processor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseForm()
		if err != nil {
			log.Printf("Error parsing bitrix webhook form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// Bitrix24 POST webhooks come as form data
		taskId := extractTaskId(r)

		// Only log and process if taskId exists
		if taskId == "" {
			w.WriteHeader(http.StatusOK)
			return
		}

		log.Printf("----------")
		log.Printf("Bitrix - New event received: task: %s - %s", taskId, r.FormValue("event"))

		// 1. Existing Sync Logic
		err = p.SyncBitrixToGithub(taskId)
		if err != nil {
			log.Printf("Sync error: %v", err)
		}

		// 2. New Automation Logic (Bitrix Only)
		err = p.HandleBitrixAutomation(taskId)
		if err != nil {
			log.Printf("Automation error: %v", err)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Bitrix automation check completed"))
	}
}

func extractTaskId(r *http.Request) string {
	if taskId := r.FormValue("data[FIELDS_BEFORE][ID]"); taskId != "" {
		return taskId
	}
	if taskId := r.FormValue("data[ID]"); taskId != "" {
		return taskId
	}
	return r.FormValue("data[FIELDS_AFTER][ID]")
}
