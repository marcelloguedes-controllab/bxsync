package sync

import (
	"fmt"
	"log"
	"strings"
	"time"

	ghlib "github.com/google/go-github/v60/github"
	"github.com/marceloguedes/bxsync/bitrix"
	"github.com/marceloguedes/bxsync/config"
	"github.com/marceloguedes/bxsync/github"
)

type Processor struct {
	githubClient *github.Client
	bitrixClient *bitrix.Client
	cfg          *config.Config
}

func NewProcessor(g *github.Client, b *bitrix.Client, cfg *config.Config) *Processor {
	return &Processor{
		githubClient: g,
		bitrixClient: b,
		cfg:          cfg,
	}
}

func (p *Processor) SyncBitrixToGithub(taskId string) error {
	return nil // Skip GitHub sync for now
}

func (p *Processor) SyncGithubToBitrix(event ghlib.IssuesEvent) error {
	if event.Issue == nil || event.Issue.Title == nil {
		return nil
	}

	// 1. Extract Bitrix Task ID from title "[Bitrix-Task #ID] ..."
	title := *event.Issue.Title
	if !strings.HasPrefix(title, "[Bitrix-Task #") {
		return nil // Not a synced task
	}

	idEnd := strings.Index(title, "]")
	if idEnd == -1 {
		return nil
	}
	taskId := title[14:idEnd]

	// 2. Prepare updates
	updates := make(map[string]interface{})

	// Handle standard status (Closed -> Done)
	if event.Action != nil && *event.Action == "closed" {
		updates["STATUS"] = "5" // Completed in Bitrix
	}

	// Handle assignees (Responsible)
	if len(event.Issue.Assignees) > 0 {
		// Just take the first one's login (or map it if possible, but let's store login/name for now)
		updates[p.cfg.BitrixResponsibleField] = *event.Issue.Assignees[0].Login
	}

	// 3. Fetch ProjectsV2 Custom Fields (Deadline, Status)
	fields, err := p.githubClient.GetProjectV2ItemFields(event.Issue.GetNodeID())
	if err == nil {
		if deadline, ok := fields[p.cfg.GithubDeadlineFieldName]; ok && deadline != "" {
			updates[p.cfg.BitrixDeadlineField] = deadline
		}
		if status, ok := fields[p.cfg.GithubStatusFieldName]; ok && status != "" {
			updates[p.cfg.BitrixStatusField] = status
			if strings.ToLower(status) == "done" {
				updates["STATUS"] = "5"
			}
		}
	} else {
		log.Printf("Could not fetch ProjectsV2 fields: %v", err)
	}

	// 4. Update Bitrix
	if len(updates) > 0 {
		err = p.bitrixClient.UpdateTask(taskId, updates)
		if err != nil {
			return fmt.Errorf("failed to update bitrix task: %v", err)
		}
		log.Printf("Bitrix task %s updated from GitHub Issue", taskId)
	}

	return nil
}

func (p *Processor) HandleBitrixAutomation(taskId string) error {
	if p.cfg.BitrixComiteProjectId == "" || p.cfg.BitrixResponsavelComiteId == "" {
		return nil // Not configured
	}

	task, err := p.bitrixClient.GetTask(taskId)
	if err != nil {
		return fmt.Errorf("failed to get bitrix task: %v", err)
	}

	// 1. Check if the assigned person is the Responsavel do Comite
	if task.ResponsibleId != p.cfg.BitrixResponsavelComiteId {
		log.Printf("[Automation] Task %s is not assigned to Responsável do Comitê (expected %s, got %s)", taskId, p.cfg.BitrixResponsavelComiteId, task.ResponsibleId)
		return nil
	}

	// 2. Check if this is already in the Comite Project to avoid recursiveness
	if task.GroupId == p.cfg.BitrixComiteProjectId {
		return nil
	}

	// 2.1 Check if parent task already has children to avoid duplicates
	subtaskCount, err := p.bitrixClient.GetSubtasksCount(taskId)
	if err == nil && subtaskCount > 0 {
		return nil
	}

	// 3. Get Project Name (Now available directly from task)
	projectName := task.GroupName
	if projectName == "" {
		projectName = "Sem Projeto"
	}

	// 4. Calculate Deadline (+15 days)
	deadline := time.Now().AddDate(0, 0, 15).Format(time.RFC3339)

	subtaskTitle := fmt.Sprintf("[REQTI] %s (%s)", task.Title, projectName)

	// Extract Attachments
	var attachments []interface{}
	ufFiles, ok := task.CustomFields["UF_TASK_WEBDAV_FILES"]
	if !ok || ufFiles == nil {
		ufFiles, ok = task.CustomFields["ufTaskWebdavFiles"]
	}

	if ok && ufFiles != nil {
		if filesArr, isArr := ufFiles.([]interface{}); isArr {
			for _, attInterface := range filesArr {
				attId := fmt.Sprintf("%v", attInterface)
				diskObjId, err := p.bitrixClient.GetDiskObjectIdFromAttachment(attId)
				if err == nil && diskObjId != "" {
					attachments = append(attachments, diskObjId)
				}
			}
		}
	}

	// 5. Create Subtask
	fields := map[string]interface{}{
		"TITLE":          subtaskTitle,
		"DESCRIPTION":    task.Description,
		"PARENT_ID":      task.ID,
		"GROUP_ID":       p.cfg.BitrixComiteProjectId,
		"RESPONSIBLE_ID": p.cfg.BitrixResponsavelComiteId,
		"DEADLINE":       deadline,
		"ACCOMPLICES":    []string{task.CreatedBy},
	}

	if len(attachments) > 0 {
		fields["UF_TASK_WEBDAV_FILES"] = attachments
	}

	newTaskId, err := p.bitrixClient.CreateTask(fields)
	if err != nil {
		return fmt.Errorf("failed to create automated subtask: %v", err)
	}

	log.Printf("Automated subtask created: %s associated with parent %s", newTaskId, taskId)

	// 6. Add Comment to Parent Task (replacing system notification)
	if p.cfg.BitrixNotificationTemplate1 != "" {
		message := strings.ReplaceAll(p.cfg.BitrixNotificationTemplate1, "[SUBTASK_ID]", newTaskId)
		message = strings.ReplaceAll(message, "[SUBTASK_TITLE]", subtaskTitle)
		message = strings.ReplaceAll(message, "[PARENT_ID]", taskId)
		message = strings.ReplaceAll(message, "[PARENT_TITLE]", task.Title)

		err := p.bitrixClient.AddTaskComment(taskId, message)
		if err != nil {
			log.Printf("Warning: failed to add comment to task %s: %v", taskId, err)
		} else {
			log.Printf("Comment added successfully to task %s", taskId)
		}
	}

	return nil
}
