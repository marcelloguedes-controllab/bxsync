package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	GithubToken                 string
	GithubOwner                 string
	GithubRepo                  string
	GithubWebhookSecret         string
	BitrixDomain                string
	BitrixUserId                int
	BitrixWebhookCode           string
	BitrixProjectId             int
	BitrixGithubProjectField    string
	BitrixGithubIssueIdField    string
	BitrixDeadlineField         string
	BitrixStatusField           string
	BitrixResponsibleField      string
	BitrixComiteProjectId       string
	BitrixResponsavelComiteId   string
	BitrixNotificationTemplate1 string
	GithubDeadlineFieldName     string
	GithubStatusFieldName       string
	ServerPort                  string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables directly")
	}

	userIdStr := os.Getenv("BITRIX24_RESPONSAVEL_COMITE_ID")
	userId, _ := strconv.Atoi(userIdStr)

	projectIdStr := os.Getenv("BITRIX24_COMITE_PROJECT_ID")
	projectId, _ := strconv.Atoi(projectIdStr)

	return &Config{
		GithubToken:                 os.Getenv("GITHUB_TOKEN"),
		GithubOwner:                 os.Getenv("GITHUB_OWNER"),
		GithubRepo:                  os.Getenv("GITHUB_REPO"),
		GithubWebhookSecret:         os.Getenv("GITHUB_WEBHOOK_SECRET"),
		BitrixDomain:                os.Getenv("BITRIX24_DOMAIN"),
		BitrixUserId:                userId,
		BitrixWebhookCode:           os.Getenv("BITRIX24_WEBHOOK_CODE"),
		BitrixProjectId:             projectId,
		BitrixGithubProjectField:    os.Getenv("BITRIX24_GITHUB_PROJECT_FIELD"),
		BitrixGithubIssueIdField:    os.Getenv("BITRIX24_GITHUB_ISSUE_ID_FIELD"),
		BitrixDeadlineField:         os.Getenv("BITRIX24_DEADLINE_FIELD"),
		BitrixStatusField:           os.Getenv("BITRIX24_STATUS_FIELD"),
		BitrixResponsibleField:      os.Getenv("BITRIX24_RESPONSIBLE_FIELD"),
		BitrixComiteProjectId:       os.Getenv("BITRIX24_COMITE_PROJECT_ID"),
		BitrixResponsavelComiteId:   os.Getenv("BITRIX24_RESPONSAVEL_COMITE_ID"),
		BitrixNotificationTemplate1: os.Getenv("BITRIX24_NOTIFICATION_TEMPLATE1"),
		GithubDeadlineFieldName:     os.Getenv("GITHUB_DEADLINE_FIELD_NAME"),
		GithubStatusFieldName:       os.Getenv("GITHUB_STATUS_FIELD_NAME"),
		ServerPort:                  os.Getenv("SERVER_PORT"),
	}
}
