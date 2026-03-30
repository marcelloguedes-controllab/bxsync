package bitrix

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	Domain      string
	UserId      int
	WebhookCode string
}

func NewClient(domain string, userId int, webhookCode string) *Client {
	return &Client{
		Domain:      domain,
		UserId:      userId,
		WebhookCode: webhookCode,
	}
}

type Task struct {
	ID           string                 `json:"ID"`
	Title        string                 `json:"TITLE"`
	Description  string                 `json:"DESCRIPTION"`
	Status       string                 `json:"STATUS"`
	CreatedBy    string                 `json:"CREATED_BY"`
	GroupId      string                 `json:"GROUP_ID"`
	GroupName    string                 `json:"-"`
	ResponsibleId string                `json:"RESPONSIBLE_ID"`
	Accomplices   []string              `json:"ACCOMPLICES"`
	CustomFields  map[string]interface{} `json:"-"`
}

type Response struct {
	Result interface{} `json:"result"`
}

func (c *Client) GetTask(id string) (*Task, error) {
	u := fmt.Sprintf("https://%s/rest/%d/%s/tasks.task.get.json?taskId=%s&select[]=*&select[]=UF_*", c.Domain, c.UserId, c.WebhookCode, id)

	// log.Printf("[Bitrix API] Calling: %s", u)

	resp, err := http.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("[Bitrix API Error] Status: %d, Body: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("bitrix API failed with status %d", resp.StatusCode)
	}

	var br Response
	err = json.Unmarshal(body, &br)
	if err != nil {
		log.Printf("[Bitrix API] Error unmarshaling: %v (Body: %s)", err, string(body))
		return nil, err
	}

	// tasks.task.get returns {"result": {"task": {...}}}
	// If task is not found or no access, result might be []
	resultObj, ok := br.Result.(map[string]interface{})
	if !ok {
		// If it's an empty slice [], it means task not found or access denied
		if arr, ok := br.Result.([]interface{}); ok && len(arr) == 0 {
			return nil, fmt.Errorf("task not found or access denied (Result: [])")
		}
		log.Printf("[Bitrix API Error] Unexpected result type: %T (Result: %+v)", br.Result, br.Result)
		return nil, fmt.Errorf("unexpected result format for tasks.task.get")
	}

	taskData, ok := resultObj["task"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("task data not found in response result: %+v", resultObj)
	}

	// Helper to get value from Bitrix response (handles "ID" vs "id", etc.)
	getFieldValue := func(data map[string]interface{}, key string) string {
		if val, ok := data[key]; ok && val != nil {
			return fmt.Sprintf("%v", val)
		}
		// Try lowercase for tasks.task.get
		lowerKey := strings.ToLower(key[:1]) + key[1:]
		if val, ok := data[lowerKey]; ok && val != nil {
			return fmt.Sprintf("%v", val)
		}
		return ""
	}

	task := &Task{
		ID:            getFieldValue(taskData, "id"),
		Title:         getFieldValue(taskData, "title"),
		Status:        getFieldValue(taskData, "status"),
		CreatedBy:     getFieldValue(taskData, "createdBy"),
		GroupId:       getFieldValue(taskData, "groupId"),
		ResponsibleId: getFieldValue(taskData, "responsibleId"),
		CustomFields:  taskData,
	}

	// Extract Group Name from nested 'group' object if available
	if g, ok := taskData["group"].(map[string]interface{}); ok {
		if name, ok := g["name"].(string); ok {
			task.GroupName = name
		}
	} else if name, ok := taskData["groupName"].(string); ok {
		task.GroupName = name
	}

	if task.GroupName == "" {
		task.GroupName = "Sem Projeto"
	}

	task.Description = getFieldValue(taskData, "description")

	// Handle Accomplices (array)
	if acc, ok := taskData["accomplices"].([]interface{}); ok {
		for _, a := range acc {
			if id, ok := a.(string); ok {
				task.Accomplices = append(task.Accomplices, id)
			} else if meta, ok := a.(map[string]interface{}); ok {
				if id, ok := meta["id"].(string); ok {
					task.Accomplices = append(task.Accomplices, id)
				}
			}
		}
	} else if acc, ok := taskData["ACCOMPLICES"].([]interface{}); ok {
		for _, a := range acc {
			if id, ok := a.(string); ok {
				task.Accomplices = append(task.Accomplices, id)
			}
		}
	}

	return task, nil
}

func (c *Client) AddTaskComment(taskId string, message string) error {
	u := fmt.Sprintf("https://%s/rest/%d/%s/task.commentitem.add.json?TASK_ID=%s", c.Domain, c.UserId, c.WebhookCode, taskId)

	v := url.Values{}
	v.Add("FIELDS[POST_MESSAGE]", message)

	resp, err := http.PostForm(u, v)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Printf("[Bitrix API Error] AddTaskComment status: %d, Body: %s", resp.StatusCode, string(body))
		return fmt.Errorf("bitrix API failed with status %d", resp.StatusCode)
	}

	return nil
}

func (c *Client) UpdateTask(id string, fields map[string]interface{}) error {
	u := fmt.Sprintf("https://%s/rest/%d/%s/tasks.task.update.json", c.Domain, c.UserId, c.WebhookCode)

	v := url.Values{}
	v.Add("taskId", id)
	for key, value := range fields {
		v.Add(fmt.Sprintf("fields[%s]", key), fmt.Sprintf("%v", value))
	}

	resp, err := http.PostForm(u, v)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bitrix API failed with status %d", resp.StatusCode)
	}

	return nil
}

func (c *Client) CreateTask(fields map[string]interface{}) (string, error) {
	u := fmt.Sprintf("https://%s/rest/%d/%s/tasks.task.add.json", c.Domain, c.UserId, c.WebhookCode)

	v := url.Values{}
	for key, value := range fields {
		if key == "ACCOMPLICES" || key == "UF_TASK_WEBDAV_FILES" {
			prefix := ""
			if key == "UF_TASK_WEBDAV_FILES" {
				prefix = "n"
			}
			if arr, ok := value.([]string); ok {
				for _, a := range arr {
					if prefix != "" && !strings.HasPrefix(a, prefix) {
						a = prefix + a
					}
					v.Add(fmt.Sprintf("fields[%s][]", key), a)
				}
				continue
			} else if arr, ok := value.([]interface{}); ok {
				for _, a := range arr {
					strVal := fmt.Sprintf("%v", a)
					if prefix != "" && !strings.HasPrefix(strVal, prefix) {
						strVal = prefix + strVal
					}
					v.Add(fmt.Sprintf("fields[%s][]", key), strVal)
				}
				continue
			}
		}
		v.Add(fmt.Sprintf("fields[%s]", key), fmt.Sprintf("%v", value))
	}

	resp, err := http.PostForm(u, v)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bitrix API failed with status %d: %s", resp.StatusCode, string(body))
	}

	var br Response
	err = json.Unmarshal(body, &br)
	if err != nil {
		return "", err
	}

	// tasks.task.add usually returns {"result": {"task": {"id": 123}}}
	var taskId string
	switch res := br.Result.(type) {
	case map[string]interface{}:
		if task, ok := res["task"].(map[string]interface{}); ok {
			if id, ok := task["id"]; ok {
				taskId = fmt.Sprintf("%v", id)
			}
		}
	case float64:
		taskId = fmt.Sprintf("%.0f", res)
	case string:
		taskId = res
	}

	return taskId, nil
}

func (c *Client) GetSubtasksCount(parentId string) (int, error) {
	u := fmt.Sprintf("https://%s/rest/%d/%s/tasks.task.list.json", c.Domain, c.UserId, c.WebhookCode)

	v := url.Values{}
	v.Add("filter[PARENT_ID]", parentId)
	v.Add("select[0]", "ID") // Minimal data needed

	resp, err := http.PostForm(u, v)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("bitrix API failed with status %d: %s", resp.StatusCode, string(body))
	}

	var br struct {
		Result interface{} `json:"result"`
		Total  int         `json:"total"`
	}
	err = json.Unmarshal(body, &br)
	if err != nil {
		return 0, err
	}

	return br.Total, nil
}

func (c *Client) GetGroup(id string) (string, error) {
	if id == "0" || id == "" {
		return "Sem Projeto", nil
	}
	u := fmt.Sprintf("https://%s/rest/%d/%s/sonet_group.get.json?ID=%s", c.Domain, c.UserId, c.WebhookCode, id)

	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		log.Printf("[Bitrix API Error] GetGroup status: %d, Body: %s", resp.StatusCode, string(body))
		return "", fmt.Errorf("bitrix API failed with status %d", resp.StatusCode)
	}

	body, _ := ioutil.ReadAll(resp.Body)
	var br struct {
		Result []struct {
			NAME string `json:"NAME"`
		} `json:"result"`
	}
	err = json.Unmarshal(body, &br)
	if err != nil {
		return "", err
	}

	if len(br.Result) > 0 {
		return br.Result[0].NAME, nil
	}

	return "Desconhecido", nil
}

func (c *Client) GetDiskObjectIdFromAttachment(attachedId string) (string, error) {
	u := fmt.Sprintf("https://%s/rest/%d/%s/disk.attachedObject.get.json?id=%s", c.Domain, c.UserId, c.WebhookCode, attachedId)
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bitrix API failed with status %d", resp.StatusCode)
	}

	body, _ := ioutil.ReadAll(resp.Body)
	var br struct {
		Result struct {
			ObjectId interface{} `json:"OBJECT_ID"`
		} `json:"result"`
	}
	err = json.Unmarshal(body, &br)
	if err != nil {
		return "", err
	}

	if br.Result.ObjectId != nil {
		return fmt.Sprintf("%v", br.Result.ObjectId), nil
	}

	return "", fmt.Errorf("object_id not found in response")
}
