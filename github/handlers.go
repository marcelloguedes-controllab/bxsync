package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"strings"

	ghlib "github.com/google/go-github/v60/github"
)


type Processor interface {
	SyncGithubToBitrix(event ghlib.IssuesEvent) error
}

func MakeHandler(p Processor, webhookSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		payload, err := ioutil.ReadAll(r.Body)
		if err != nil {
			log.Printf("Error reading github webhook body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Verify Webhook Signature if secret provided
		if webhookSecret != "" {
			signature := r.Header.Get("X-Hub-Signature-256")
			if !VerifySignature(payload, signature, webhookSecret) {
				log.Printf("Invalid GitHub webhook signature")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}

		// Handle issue event
		var event ghlib.IssuesEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			log.Printf("Error unmarshaling github issues event: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		log.Printf("Received GitHub event: %s for issue: %d", *event.Action, *event.Issue.Number)

		// Sync logic
		if event.Issue != nil && event.Action != nil {
			p.SyncGithubToBitrix(event)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Received GitHub Webhook"))
	}
}

func VerifySignature(payload []byte, signature, secret string) bool {
	if signature == "" {
		return false
	}

	actualSig := strings.TrimPrefix(signature, "sha256=")
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	expectedSig := hex.EncodeToString(h.Sum(nil))

	return hmac.Equal([]byte(actualSig), []byte(expectedSig))
}
