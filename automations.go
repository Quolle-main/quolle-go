package quolle

import (
	"context"
	"net/url"
	"strconv"
)

// Automations manages automations (client.Automations): a trigger, then
// emails, waits and branches. Build and test one, then Enable it. Needs a
// full-access API key.
type Automations struct{ client *Client }

// Step types the API accepts.
const (
	StepTrigger       = "trigger"
	StepDelay         = "delay"
	StepSendEmail     = "send_email"
	StepCondition     = "condition"
	StepWaitForEvent  = "wait_for_event"
	StepContactUpdate = "contact_update"
	StepContactDelete = "contact_delete"
	StepAddToTopic    = "add_to_topic"
	StepAddToList     = "add_to_list"
	StepWebhook       = "webhook"
)

// AutomationStep is one step. Its Config depends on the type, for example:
//   - trigger: {"on": "event", "eventName": …}, {"on": "list", "listId": …}
//     or {"on": "date", "dateField": …, "offsetDays": …}
//   - send_email: {"template": "<slug>", "from": "Acme <hello@…>"}
//   - delay: {"duration": "2d"}
//   - wait_for_event: {"eventName": …}
type AutomationStep struct {
	// Key is unique within the automation; connections refer to it.
	Key    string         `json:"key"`
	Type   string         `json:"type"`
	Config map[string]any `json:"config,omitempty"`
}

// AutomationConnection joins two steps.
type AutomationConnection struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Type is which branch of a condition this follows.
	Type string `json:"type,omitempty"`
}

// AutomationParams creates an automation.
type AutomationParams struct {
	Name        string                 `json:"name"`
	Steps       []AutomationStep       `json:"steps"`
	Connections []AutomationConnection `json:"connections"`
	TopicID     string                 `json:"topicId,omitempty"`
	// Layout is editor positions by step key.
	Layout map[string]map[string]float64 `json:"layout,omitempty"`
}

// UpdateAutomationParams changes an automation. Nil and empty fields are left
// as they are; ClearTopic removes the topic.
type UpdateAutomationParams struct {
	Name        string
	Steps       []AutomationStep
	Connections []AutomationConnection
	TopicID     string
	ClearTopic  bool
	Layout      map[string]map[string]float64
}

// Automation is an automation and its graph.
type Automation struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	TopicID     *string                `json:"topicId"`
	Status      string                 `json:"status"`
	Version     int                    `json:"version"`
	Steps       []AutomationStep       `json:"steps"`
	Connections []AutomationConnection `json:"connections"`
	CreatedAt   string                 `json:"createdAt"`
	UpdatedAt   string                 `json:"updatedAt"`
	// Runs, in List: runs by state.
	Runs *struct {
		Running   int `json:"running"`
		Completed int `json:"completed"`
		Failed    int `json:"failed"`
	} `json:"runs,omitempty"`
	// Event, from Enable: the event name to send, for an automation that starts on one.
	Event *string `json:"event,omitempty"`
}

// AutomationRun is one contact's run through an automation.
type AutomationRun struct {
	ID             string  `json:"id"`
	ContactID      string  `json:"contactId"`
	ContactEmail   *string `json:"contactEmail"`
	Status         string  `json:"status"`
	Version        int     `json:"version"`
	CurrentStepKey *string `json:"currentStepKey"`
	EndedReason    *string `json:"endedReason"`
	LastError      *string `json:"lastError"`
	StartedAt      string  `json:"startedAt"`
	EndedAt        *string `json:"endedAt"`
	Steps          any     `json:"steps"`
}

// TestAutomationParams runs an automation for one contact.
type TestAutomationParams struct {
	Email     string         `json:"email,omitempty"`
	ContactID string         `json:"contactId,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
	Events    []string       `json:"events,omitempty"`
	// SendToMe sends the emails to you instead of the contact.
	SendToMe bool `json:"sendToMe,omitempty"`
}

func automationPath(id string) string { return "/v1/automations/" + esc(id) }

// List returns automations that aren't archived, with run counts, and how many
// contacts are enrolled.
func (a *Automations) List(ctx context.Context) ([]Automation, int, error) {
	var out struct {
		Automations      []Automation `json:"automations"`
		EnrolledContacts int          `json:"enrolledContacts"`
	}
	err := a.client.do(ctx, "GET", "/v1/automations", nil, nil, &out)
	return out.Automations, out.EnrolledContacts, err
}

// Create makes an automation. It starts as a draft: Enable turns it on.
func (a *Automations) Create(ctx context.Context, p AutomationParams) (*Automation, error) {
	return a.one(ctx, "POST", "/v1/automations", p)
}

// Get returns an automation and its graph.
func (a *Automations) Get(ctx context.Context, id string) (*Automation, error) {
	return a.one(ctx, "GET", automationPath(id), nil)
}

// Update changes an automation. Runs in progress finish on the version they started on.
func (a *Automations) Update(ctx context.Context, id string, p UpdateAutomationParams) (*Automation, error) {
	body := map[string]any{}
	if p.Name != "" {
		body["name"] = p.Name
	}
	if p.Steps != nil {
		body["steps"] = p.Steps
	}
	if p.Connections != nil {
		body["connections"] = p.Connections
	}
	if p.ClearTopic {
		body["topicId"] = nil
	} else if p.TopicID != "" {
		body["topicId"] = p.TopicID
	}
	if p.Layout != nil {
		body["layout"] = p.Layout
	}
	return a.one(ctx, "PATCH", automationPath(id), body)
}

// Enable turns an automation on. For one that starts on an event, Event is the name to send.
func (a *Automations) Enable(ctx context.Context, id string) (*Automation, error) {
	return a.one(ctx, "POST", automationPath(id)+"/enable", nil)
}

// Disable turns an automation off. Runs already in progress finish.
func (a *Automations) Disable(ctx context.Context, id string) (*Automation, error) {
	return a.one(ctx, "POST", automationPath(id)+"/disable", nil)
}

// Archive archives an automation and cancels its live runs.
func (a *Automations) Archive(ctx context.Context, id string) error {
	return a.client.do(ctx, "POST", automationPath(id)+"/archive", nil, nil, nil)
}

// Duplicate copies an automation, as a new draft.
func (a *Automations) Duplicate(ctx context.Context, id string) (*Automation, error) {
	return a.one(ctx, "POST", automationPath(id)+"/duplicate", nil)
}

// Runs returns runs and where each one is. status and limit are optional ("",
// 0): 50 by default, at most 200.
func (a *Automations) Runs(ctx context.Context, id, status string, limit int) ([]AutomationRun, error) {
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out struct {
		Runs []AutomationRun `json:"runs"`
	}
	err := a.client.do(ctx, "GET", withQuery(automationPath(id)+"/runs", q), nil, nil, &out)
	return out.Runs, err
}

// Stats returns results per step: how many reached it, and opens and clicks for emails.
func (a *Automations) Stats(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	err := a.client.do(ctx, "GET", automationPath(id)+"/stats", nil, nil, &out)
	return out, err
}

// Test runs an automation for one contact, optionally sending to yourself.
func (a *Automations) Test(ctx context.Context, id string, p TestAutomationParams) (map[string]any, error) {
	out := map[string]any{}
	err := a.client.do(ctx, "POST", automationPath(id)+"/test", p, nil, &out)
	return out, err
}

// CancelRun stops one contact's run.
func (a *Automations) CancelRun(ctx context.Context, runID string) error {
	return a.client.do(ctx, "POST", "/v1/automations/runs/"+esc(runID)+"/cancel", nil, nil, nil)
}

func (a *Automations) one(ctx context.Context, method, path string, body any) (*Automation, error) {
	var out Automation
	if err := a.client.do(ctx, method, path, body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
