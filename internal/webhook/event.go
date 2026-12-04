package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

type Action string

const (
	ActionDeploy   Action = "deploy"
	ActionTeardown Action = "teardown"
)

type Event struct {
	DeliveryID string
	Action     Action
	Repo       string
	PRNumber   int
	HeadSHA    string
}

var (
	errInvalidPayload = errors.New("invalid payload")
	repoPattern       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9_.-]+$`)
)

type pullRequestPayload struct {
	Action      string `json:"action"`
	Number      int    `json:"number"`
	PullRequest struct {
		Head struct {
			SHA string `json:"sha"`
		} `json:"head"`
	} `json:"pull_request"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func parsePullRequest(deliveryID string, body []byte) (Event, bool, error) {
	var p pullRequestPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Event{}, false, fmt.Errorf("%w: %w", errInvalidPayload, err)
	}

	action, relevant := mapAction(p.Action)
	if !relevant {
		return Event{}, false, nil
	}
	if p.Number <= 0 {
		return Event{}, false, fmt.Errorf("%w: pull request number", errInvalidPayload)
	}
	if !repoPattern.MatchString(p.Repository.FullName) {
		return Event{}, false, fmt.Errorf("%w: repository full_name", errInvalidPayload)
	}
	if action == ActionDeploy && p.PullRequest.Head.SHA == "" {
		return Event{}, false, fmt.Errorf("%w: head sha", errInvalidPayload)
	}

	return Event{
		DeliveryID: deliveryID,
		Action:     action,
		Repo:       p.Repository.FullName,
		PRNumber:   p.Number,
		HeadSHA:    p.PullRequest.Head.SHA,
	}, true, nil
}

func mapAction(githubAction string) (Action, bool) {
	switch githubAction {
	case "opened", "reopened", "synchronize":
		return ActionDeploy, true
	case "closed":
		return ActionTeardown, true
	default:
		return "", false
	}
}
