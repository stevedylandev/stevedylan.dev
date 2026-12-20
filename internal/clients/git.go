package clients

import (
	"context"
	"sort"
	"time"
)

type Repo struct {
	Name       string    `json:"name"`
	URL        string    `json:"url"`
	CloneSSH   string    `json:"clone_ssh"`
	LastCommit time.Time `json:"last_commit"`
}

func (c *Clients) Repos(ctx context.Context) ([]Repo, error) {
	var data struct {
		Repos []Repo `json:"repos"`
	}
	if err := c.getJSON(ctx, c.cfg.Git+"/api/repos", "", &data); err != nil {
		return nil, err
	}
	sort.SliceStable(data.Repos, func(i, j int) bool {
		return data.Repos[i].LastCommit.After(data.Repos[j].LastCommit)
	})
	return data.Repos, nil
}
