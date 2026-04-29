package investigator

import (
	"context"

	"github.com/your-org/sre-agent/internal/alertmanager"
)

type Context struct {
	Alert AlertContext `json:"alert"`
	Facts []Fact       `json:"facts"`
	Notes []string     `json:"notes,omitempty"`
}

type AlertContext struct {
	Name        string            `json:"name"`
	Status      string            `json:"status"`
	Severity    string            `json:"severity,omitempty"`
	Namespace   string            `json:"namespace,omitempty"`
	Pod         string            `json:"pod,omitempty"`
	Container   string            `json:"container,omitempty"`
	Node        string            `json:"node,omitempty"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
}

type Fact struct {
	Source string `json:"source"`
	Key    string `json:"key"`
	Value  string `json:"value"`
}

type Investigator interface {
	Investigate(ctx context.Context, alert alertmanager.Alert) (*Context, error)
}

func NewContext(alert alertmanager.Alert) *Context {
	return &Context{
		Alert: AlertContext{
			Name:        alert.Name(),
			Status:      alert.Status,
			Severity:    alert.Labels["severity"],
			Namespace:   alert.Namespace(),
			Pod:         alert.Pod(),
			Container:   alert.Container(),
			Node:        alert.Node(),
			Labels:      alert.Labels,
			Annotations: alert.Annotations,
		},
		Facts: []Fact{},
	}
}

func (c *Context) AddFact(source, key, value string) {
	c.Facts = append(c.Facts, Fact{
		Source: source,
		Key:    key,
		Value:  value,
	})
}
