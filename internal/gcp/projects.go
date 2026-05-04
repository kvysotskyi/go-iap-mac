package gcp

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"golang.org/x/oauth2"
	cloudresourcemanager "google.golang.org/api/cloudresourcemanager/v1"
	"google.golang.org/api/option"
)

// ListProjects returns active projects visible to the token, optionally filtered by id/name substring.
func ListProjects(ctx context.Context, ts oauth2.TokenSource, filter string) ([]Project, error) {
	crmService, err := cloudresourcemanager.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return nil, fmt.Errorf("failed to create resource manager client: %w", err)
	}

	var projects []Project
	filter = strings.ToLower(filter)

	err = crmService.Projects.List().Pages(ctx, func(page *cloudresourcemanager.ListProjectsResponse) error {
		for _, p := range page.Projects {
			if p.LifecycleState != "ACTIVE" {
				continue
			}
			if filter != "" {
				if !strings.Contains(strings.ToLower(p.ProjectId), filter) &&
					!strings.Contains(strings.ToLower(p.Name), filter) {
					continue
				}
			}
			projects = append(projects, Project{
				ID:   p.ProjectId,
				Name: p.Name,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}

	sort.Slice(projects, func(i, j int) bool {
		return projects[i].Name < projects[j].Name
	})
	return projects, nil
}
