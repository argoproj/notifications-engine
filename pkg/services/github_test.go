package services

import (
	"context"
	"testing"
	"text/template"
	"time"

	"github.com/google/go-github/v69/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTemplater_GitHub(t *testing.T) {
	n := Notification{
		GitHub: &GitHubNotification{
			Status: &GitHubStatus{
				State:     "{{.context.state}}",
				Label:     "continuous-delivery/{{.app.metadata.name}}",
				TargetURL: "{{.context.argocdUrl}}/applications/{{.app.metadata.name}}",
			},
		},
	}
	templater, err := n.GetTemplater("", template.FuncMap{})

	require.NoError(t, err)

	var notification Notification
	err = templater(&notification, map[string]any{
		"context": map[string]any{
			"argocdUrl": "https://example.com",
			"state":     "success",
		},
		"app": map[string]any{
			"metadata": map[string]any{
				"name": "argocd-notifications",
			},
			"spec": map[string]any{
				"source": map[string]any{
					"repoURL": "https://github.com/argoproj-labs/argocd-notifications.git",
				},
			},
			"status": map[string]any{
				"operationState": map[string]any{
					"syncResult": map[string]any{
						"revision": "0123456789",
					},
				},
			},
		},
	})

	require.NoError(t, err)

	assert.Equal(t, "https://github.com/argoproj-labs/argocd-notifications.git", notification.GitHub.repoURL)
	assert.Equal(t, "0123456789", notification.GitHub.revision)
	assert.Equal(t, "success", notification.GitHub.Status.State)
	assert.Equal(t, "continuous-delivery/argocd-notifications", notification.GitHub.Status.Label)
	assert.Equal(t, "https://example.com/applications/argocd-notifications", notification.GitHub.Status.TargetURL)
}

func TestGetTemplater_GitHub_Custom_Resource(t *testing.T) {
	n := Notification{
		GitHub: &GitHubNotification{
			RepoURLPath:  "{{.sync.spec.git.repo}}",
			RevisionPath: "{{.sync.status.lastSyncedCommit}}",
			Status: &GitHubStatus{
				State: "synced",
				Label: "continuous-delivery/{{.sync.metadata.name}}",
			},
		},
	}
	templater, err := n.GetTemplater("", template.FuncMap{})

	require.NoError(t, err)

	var notification Notification
	err = templater(&notification, map[string]any{
		"sync": map[string]any{
			"metadata": map[string]any{
				"name": "root-sync-test",
			},
			"spec": map[string]any{
				"git": map[string]any{
					"repo": "https://github.com/argoproj-labs/argocd-notifications.git",
				},
			},
			"status": map[string]any{
				"lastSyncedCommit": "0123456789",
			},
		},
	})

	require.NoError(t, err)

	assert.Equal(t, "{{.sync.spec.git.repo}}", notification.GitHub.RepoURLPath)
	assert.Equal(t, "{{.sync.status.lastSyncedCommit}}", notification.GitHub.RevisionPath)
	assert.Equal(t, "https://github.com/argoproj-labs/argocd-notifications.git", notification.GitHub.repoURL)
	assert.Equal(t, "0123456789", notification.GitHub.revision)
	assert.Equal(t, "synced", notification.GitHub.Status.State)
	assert.Equal(t, "continuous-delivery/root-sync-test", notification.GitHub.Status.Label)
	assert.Empty(t, notification.GitHub.Status.TargetURL)
}

func TestSend_GitHubService_BadURL(t *testing.T) {
	e := gitHubService{}.Send(
		Notification{
			GitHub: &GitHubNotification{
				repoURL: "hello",
			},
		},
		Destination{
			Service:   "",
			Recipient: "",
		},
	)
	require.ErrorContains(t, e, "does not have a `/`")
}

func TestGetTemplater_GitHub_Deployment(t *testing.T) {
	f := false
	tr := true
	n := Notification{
		GitHub: &GitHubNotification{
			RepoURLPath:  "{{.sync.spec.git.repo}}",
			RevisionPath: "{{.sync.status.lastSyncedCommit}}",
			Deployment: &GitHubDeployment{
				Reference:            "v0.0.1",
				State:                "success",
				Environment:          "production",
				EnvironmentURL:       "https://argoproj.github.io",
				LogURL:               "https://argoproj.github.io/log",
				RequiredContexts:     []string{},
				AutoMerge:            &f,
				TransientEnvironment: &tr,
			},
		},
	}
	templater, err := n.GetTemplater("", template.FuncMap{})

	require.NoError(t, err)

	var notification Notification
	err = templater(&notification, map[string]any{
		"sync": map[string]any{
			"metadata": map[string]any{
				"name": "root-sync-test",
			},
			"spec": map[string]any{
				"git": map[string]any{
					"repo": "https://github.com/argoproj-labs/argocd-notifications.git",
				},
			},
			"status": map[string]any{
				"lastSyncedCommit": "0123456789",
			},
		},
	})

	require.NoError(t, err)

	assert.Equal(t, "{{.sync.spec.git.repo}}", notification.GitHub.RepoURLPath)
	assert.Equal(t, "{{.sync.status.lastSyncedCommit}}", notification.GitHub.RevisionPath)
	assert.Equal(t, "https://github.com/argoproj-labs/argocd-notifications.git", notification.GitHub.repoURL)
	assert.Equal(t, "0123456789", notification.GitHub.revision)
	assert.Equal(t, "success", notification.GitHub.Deployment.State)
	assert.Equal(t, "production", notification.GitHub.Deployment.Environment)
	assert.Equal(t, "https://argoproj.github.io", notification.GitHub.Deployment.EnvironmentURL)
	assert.Equal(t, "https://argoproj.github.io/log", notification.GitHub.Deployment.LogURL)
	assert.Empty(t, notification.GitHub.Deployment.RequiredContexts)
	assert.Equal(t, &f, notification.GitHub.Deployment.AutoMerge)
	assert.Equal(t, &tr, notification.GitHub.Deployment.TransientEnvironment)
	assert.Equal(t, "v0.0.1", notification.GitHub.Deployment.Reference)
}

func TestNewGitHubService_GitHubOptions(t *testing.T) {
	tests := []struct {
		name                  string
		appID, installationID any
	}{
		{
			name:           "nil",
			appID:          nil,
			installationID: nil,
		},
		{
			name:           "int",
			appID:          123456789,
			installationID: 123456789,
		},
		{
			name:           "string",
			appID:          "123456789",
			installationID: "123456789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewGitHubService(GitHubOptions{
				AppID:          tt.appID,
				InstallationID: tt.installationID,
				PrivateKey:     "-----BEGIN RSA PRIVATE KEY-----\nMIICWgIBAAKBgFPm23ojxbC1wC8X73f3aE9JEUrNEGuuj9TXscgp8HEqCHEOSh2/\nlwiPckhcdxnvu23uHGL4jwSHJe5jj4IgOUDjl/KSplJFuZYYfegQYjsOR512s4zn\nNVFsstfCNH6w7SQKsT5jVe3WPsCCuVyCZMTgEpJF2cQ7VNDYMT6hZn0NAgMBAAEC\ngYAVL7V6STAxaCPIgI3KyGHBq5y/O7sKxgCx6WmONvDtUoThL4+NpYSY98gO97Jn\njT7SCo+Gemd66Dmu0ds6K7LpIsqdGOJwp/YxgGBSxAjhL1qFHnOjhPgzE80c0aMB\ngFUnfqrxl7OqpUisrQP8K4XOPzRC/ukhI4YPG23zRi9l4QJBAJPeuqu5P0Aiy8TV\nsyxNSEaLp5QSjhrV41ooF/7Yb41crGoDPHwT5dIKi9jLMpzERY2wtL0SomNN1Bv8\nBOJIHHkCQQCRQUWVqHHLpMhmWLk9b/8q3ZFZ7mNinTaZjekhtYP1CcuFG1b9UCJE\nuJeEUH+ijYUrRKv/y8mkzkB7l5VaZ1g1AkBmxhFcNV6+xvB1mEn16qjnTz1j7xmR\nkUN5cBBtciTmTZkP/bvWSUYcnHPidChzSP9GoaCdIQx4lKlt4dXLKG+RAkBoXNxR\nFdCE/2UY2+Bj+wb71mvrkHMJ1Gj5VNPO62re8OWwQh9zK1MjyvjaEThTI5ktqE5o\nIBRF/AaqhhPB+4SNAkBko5ygyfmdooxEeM2PSCIcL/Jjs8ogOk+kPYMRtVKzdaGU\naDbUQ7GRzo2mJEuq4pGhkAh3b00Zc5Eapy5EFQlu\n-----END RSA PRIVATE KEY-----",
			})

			require.NoError(t, err)
		})
	}
}

func TestGetTemplater_Github_PullRequestComment(t *testing.T) {
	n := Notification{
		GitHub: &GitHubNotification{
			RepoURLPath:  "{{.sync.spec.git.repo}}",
			RevisionPath: "{{.sync.status.lastSyncedCommit}}",
			PullRequestComment: &GitHubPullRequestComment{
				Content: "This is a comment",
			},
		},
	}
	templater, err := n.GetTemplater("", template.FuncMap{})

	require.NoError(t, err)

	var notification Notification
	err = templater(&notification, map[string]any{
		"sync": map[string]any{
			"metadata": map[string]any{
				"name": "root-sync-test",
			},
			"spec": map[string]any{
				"git": map[string]any{
					"repo": "https://github.com/argoproj-labs/argocd-notifications.git",
				},
			},
			"status": map[string]any{
				"lastSyncedCommit": "0123456789",
			},
		},
	})

	require.NoError(t, err)

	assert.Equal(t, "{{.sync.spec.git.repo}}", notification.GitHub.RepoURLPath)
	assert.Equal(t, "{{.sync.status.lastSyncedCommit}}", notification.GitHub.RevisionPath)
	assert.Equal(t, "https://github.com/argoproj-labs/argocd-notifications.git", notification.GitHub.repoURL)
	assert.Equal(t, "0123456789", notification.GitHub.revision)
	assert.Equal(t, "This is a comment", notification.GitHub.PullRequestComment.Content)
}

func TestGetTemplater_Github_RepositoryDispatch(t *testing.T) {
	n := Notification{
		GitHub: &GitHubNotification{
			RepoURLPath:  "{{.sync.spec.git.repo}}",
			RevisionPath: "{{.sync.status.lastSyncedCommit}}",
			RepositoryDispatch: &GitHubRepositoryDispatch{
				EventType:     "sync",
				ClientPayload: `{ "sha": "{{.sync.status.lastSyncedCommit}}" }`,
			},
		},
	}
	templater, err := n.GetTemplater("", template.FuncMap{})

	require.NoError(t, err)

	var notification Notification
	err = templater(&notification, map[string]any{
		"sync": map[string]any{
			"metadata": map[string]any{
				"name": "root-sync-test",
			},
			"spec": map[string]any{
				"git": map[string]any{
					"repo": "https://github.com/argoproj-labs/argocd-notifications.git",
				},
			},
			"status": map[string]any{
				"lastSyncedCommit": "0123456789",
			},
		},
	})

	require.NoError(t, err)

	assert.Equal(t, "{{.sync.spec.git.repo}}", notification.GitHub.RepoURLPath)
	assert.Equal(t, "{{.sync.status.lastSyncedCommit}}", notification.GitHub.RevisionPath)
	assert.Equal(t, "https://github.com/argoproj-labs/argocd-notifications.git", notification.GitHub.repoURL)
	assert.Equal(t, "0123456789", notification.GitHub.revision)
	assert.Equal(t, "sync", notification.GitHub.RepositoryDispatch.EventType)
	assert.JSONEq(t, `{ "sha": "0123456789" }`, notification.GitHub.RepositoryDispatch.ClientPayload)
}

func TestGetTemplater_Github_PullRequestCommentWithTag(t *testing.T) {
	n := Notification{
		GitHub: &GitHubNotification{
			RepoURLPath:  "{{.sync.spec.git.repo}}",
			RevisionPath: "{{.sync.status.lastSyncedCommit}}",
			PullRequestComment: &GitHubPullRequestComment{
				Content:    "This is a comment",
				CommentTag: "test-tag",
			},
		},
	}
	templater, err := n.GetTemplater("", template.FuncMap{})
	require.NoError(t, err)

	var notification Notification
	err = templater(&notification, map[string]any{
		"sync": map[string]any{
			"spec": map[string]any{
				"git": map[string]any{
					"repo": "https://github.com/owner/repo",
				},
			},
			"status": map[string]any{
				"lastSyncedCommit": "abc123",
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "This is a comment\n<!-- argocd-notifications test-tag -->", notification.GitHub.PullRequestComment.Content)
}

func TestGitHubCheckRunNotification(t *testing.T) {
	checkRun := &GitHubCheckRun{
		Name:        "ArgoCD GitHub Check Run",
		DetailsURL:  "http://example.com/build/status",
		Status:      "completed",
		Conclusion:  "success",
		StartedAt:   time.Now().Format(time.RFC3339),
		CompletedAt: time.Now().Add(5 * time.Minute).Format(time.RFC3339),
		Output: &GitHubCheckRunOutput{
			Title:   "Test Check Run",
			Summary: "All tests passed.",
			Text:    "All unit tests and integration tests passed successfully.",
		},
	}

	githubNotification := &GitHubNotification{
		CheckRun: checkRun,
	}

	vars := map[string]any{
		"app": map[string]any{
			"spec": map[string]any{
				"source": map[string]any{
					"repoURL": "https://github.com/argoproj/argo-cd.git",
				},
			},
			"status": map[string]any{
				"operationState": map[string]any{
					"syncResult": map[string]any{
						"revision": "abc123",
					},
				},
			},
		},
	}

	templater, err := githubNotification.GetTemplater("checkRun", nil)
	require.NoError(t, err)

	notification := &Notification{}

	err = templater(notification, vars)
	require.NoError(t, err)

	assert.NotNil(t, notification.GitHub)
	assert.NotNil(t, notification.GitHub.CheckRun)
	assert.Equal(t, "ArgoCD GitHub Check Run", notification.GitHub.CheckRun.Name)
	assert.Equal(t, "completed", notification.GitHub.CheckRun.Status)
	assert.Equal(t, "success", notification.GitHub.CheckRun.Conclusion)
	assert.Equal(t, "All tests passed.", notification.GitHub.CheckRun.Output.Summary)
}

func TestGitHubCheckRun_ConclusionRequired(t *testing.T) {
	service := &gitHubService{client: &githubClientAdapter{client: github.NewClient(nil)}}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			CheckRun: &GitHubCheckRun{
				Status:      "completed",
				Conclusion:  "",
				StartedAt:   time.Now().Format(time.RFC3339),
				CompletedAt: time.Now().Add(1 * time.Minute).Format(time.RFC3339),
			},
		},
	}, Destination{})

	require.Error(t, err)
	require.Contains(t, err.Error(), "conclusion is required")
}

// Mock implementations
type mockIssuesService struct {
	comments        []*github.IssueComment
	commentedIssues []int
}

type mockPullRequestsService struct {
	prs       []*github.PullRequest
	listCalls int
}

type mockRepositoriesService struct {
	dispatches []github.DispatchRequestOptions
}

func (m *mockRepositoriesService) CreateStatus(_ context.Context, _, _, _ string, status *github.RepoStatus) (*github.RepoStatus, *github.Response, error) {
	return status, nil, nil
}

func (m *mockRepositoriesService) ListDeployments(_ context.Context, _, _ string, _ *github.DeploymentsListOptions) ([]*github.Deployment, *github.Response, error) {
	return nil, nil, nil
}

func (m *mockRepositoriesService) CreateDeployment(_ context.Context, _, _ string, _ *github.DeploymentRequest) (*github.Deployment, *github.Response, error) {
	return &github.Deployment{ID: github.Ptr(int64(1))}, nil, nil
}

func (m *mockRepositoriesService) CreateDeploymentStatus(_ context.Context, _, _ string, _ int64, _ *github.DeploymentStatusRequest) (*github.DeploymentStatus, *github.Response, error) {
	return &github.DeploymentStatus{}, nil, nil
}

func (m *mockRepositoriesService) Dispatch(_ context.Context, _, _ string, request github.DispatchRequestOptions) (*github.Repository, *github.Response, error) {
	m.dispatches = append(m.dispatches, request)
	return &github.Repository{}, nil, nil
}

type mockChecksService struct {
	lastOpts github.CreateCheckRunOptions
	calls    int
}

func (m *mockChecksService) CreateCheckRun(_ context.Context, _, _ string, opts github.CreateCheckRunOptions) (*github.CheckRun, *github.Response, error) {
	m.lastOpts = opts
	m.calls++
	return &github.CheckRun{}, nil, nil
}

// Mock client implementation
type mockGitHubClientImpl struct {
	issues *mockIssuesService
	prs    *mockPullRequestsService
	repos  *mockRepositoriesService
	checks *mockChecksService
}

func (m *mockGitHubClientImpl) GetIssues() issuesService             { return m.issues }
func (m *mockGitHubClientImpl) GetPullRequests() pullRequestsService { return m.prs }
func (m *mockGitHubClientImpl) GetRepositories() repositoriesService { return m.repos }
func (m *mockGitHubClientImpl) GetChecks() checksService             { return m.checks }

func setupMockServices() (*mockIssuesService, *mockPullRequestsService, *mockRepositoriesService, githubClient) {
	issues := &mockIssuesService{comments: []*github.IssueComment{}}
	pulls := &mockPullRequestsService{prs: []*github.PullRequest{{Number: github.Ptr(1)}}}
	repos := &mockRepositoriesService{}
	checks := &mockChecksService{}
	client := &mockGitHubClientImpl{
		issues: issues,
		prs:    pulls,
		repos:  repos,
		checks: checks,
	}
	return issues, pulls, repos, client
}

func TestGitHubService_Send_RepositoryDispatch(t *testing.T) {
	_, _, repos, client := setupMockServices()

	service := &gitHubService{client: client}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			RepositoryDispatch: &GitHubRepositoryDispatch{
				EventType:     "sync",
				ClientPayload: `{ "sha": "12345678" }`,
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Len(t, repos.dispatches, 1)
	assert.Equal(t, "sync", repos.dispatches[0].EventType)

	payload, err := repos.dispatches[0].ClientPayload.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{ "sha": "12345678" }`, string(payload))
}

func TestGitHubService_Send_PullRequestCommentWithTag(t *testing.T) {
	issues, _, _, client := setupMockServices()

	service := &gitHubService{client: client}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			PullRequestComment: &GitHubPullRequestComment{
				Content:    "test comment",
				CommentTag: "test-tag",
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Len(t, issues.comments, 1)
	assert.Contains(t, *issues.comments[0].Body, "test comment")
	assert.Contains(t, *issues.comments[0].Body, "<!-- argocd-notifications test-tag -->")
}

// Update mock implementation to match the interface from github.go
func (m *mockPullRequestsService) ListPullRequestsWithCommit(_ context.Context, _, _, _ string, _ *github.ListOptions) ([]*github.PullRequest, *github.Response, error) {
	m.listCalls++
	return m.prs, nil, nil
}

// Add these methods back
func (m *mockIssuesService) ListComments(_ context.Context, _, _ string, _ int, _ *github.IssueListCommentsOptions) ([]*github.IssueComment, *github.Response, error) {
	return m.comments, nil, nil
}

func (m *mockIssuesService) CreateComment(_ context.Context, _, _ string, number int, comment *github.IssueComment) (*github.IssueComment, *github.Response, error) {
	m.comments = append(m.comments, comment)
	m.commentedIssues = append(m.commentedIssues, number)
	return comment, nil, nil
}

func (m *mockIssuesService) EditComment(_ context.Context, _, _ string, commentID int64, comment *github.IssueComment) (*github.IssueComment, *github.Response, error) {
	for i, c := range m.comments {
		if c.ID != nil && *c.ID == commentID {
			m.comments[i] = comment
			return comment, nil, nil
		}
	}
	return nil, nil, nil
}

func TestGitHubService_Send_UpdateExistingComment(t *testing.T) {
	issues := &mockIssuesService{
		comments: []*github.IssueComment{
			{
				ID:   github.Ptr(int64(1)),
				Body: github.Ptr("old comment\n<!-- argocd-notifications test-tag -->"),
			},
		},
	}
	pulls := &mockPullRequestsService{
		prs: []*github.PullRequest{{Number: github.Ptr(1)}},
	}
	client := &mockGitHubClientImpl{
		issues: issues,
		prs:    pulls,
		repos:  &mockRepositoriesService{},
		checks: &mockChecksService{},
	}

	service := &gitHubService{client: client}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			PullRequestComment: &GitHubPullRequestComment{
				Content:    "updated comment",
				CommentTag: "test-tag",
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Len(t, issues.comments, 1)
	assert.Equal(t, "updated comment\n<!-- argocd-notifications test-tag -->", *issues.comments[0].Body)
}

func TestGitHubService_Send_CheckRun_InProgress_NoConclusion(t *testing.T) {
	_, _, _, client := setupMockServices()
	mockClient := client.(*mockGitHubClientImpl)

	start := time.Now().Format(time.RFC3339)

	service := &gitHubService{client: mockClient}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			CheckRun: &GitHubCheckRun{
				Name:       "cd/app",
				DetailsURL: "http://example.com",
				Status:     "in_progress",
				StartedAt:  start,
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Equal(t, 1, mockClient.checks.calls)
	if assert.NotNil(t, mockClient.checks.lastOpts.Status) {
		assert.Equal(t, "in_progress", *mockClient.checks.lastOpts.Status)
	}
	assert.Nil(t, mockClient.checks.lastOpts.Conclusion) // conclusion omitted
	assert.NotNil(t, mockClient.checks.lastOpts.StartedAt)
	assert.Nil(t, mockClient.checks.lastOpts.CompletedAt)
}

func TestGitHubService_Send_CheckRun_ConclusionSetsCompletedStatus(t *testing.T) {
	_, _, _, client := setupMockServices()
	mockClient := client.(*mockGitHubClientImpl)

	start := time.Now().Format(time.RFC3339)

	service := &gitHubService{client: mockClient}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			CheckRun: &GitHubCheckRun{
				Name:       "cd/app",
				DetailsURL: "http://example.com",
				Conclusion: "success",
				StartedAt:  start,
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Equal(t, 1, mockClient.checks.calls)
	if assert.NotNil(t, mockClient.checks.lastOpts.Status) {
		assert.Equal(t, "completed", *mockClient.checks.lastOpts.Status)
	}
	if assert.NotNil(t, mockClient.checks.lastOpts.Conclusion) {
		assert.Equal(t, "success", *mockClient.checks.lastOpts.Conclusion)
	}
}

func TestGitHubService_Send_CheckRun_CompletedAtRequiresConclusion(t *testing.T) {
	_, _, _, client := setupMockServices()

	service := &gitHubService{client: client}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			CheckRun: &GitHubCheckRun{
				Name:        "cd/app",
				DetailsURL:  "http://example.com",
				Status:      "in_progress",
				StartedAt:   time.Now().Format(time.RFC3339),
				CompletedAt: time.Now().Add(1 * time.Minute).Format(time.RFC3339),
				// Conclusion intentionally omitted
			},
		},
	}, Destination{})

	require.Error(t, err)
	require.Contains(t, err.Error(), "conclusion is required")
}

func TestGetTemplater_Github_PullRequestCommentNumber(t *testing.T) {
	vars := map[string]any{
		"app": map[string]any{
			"spec": map[string]any{
				"source":      map[string]any{"repoURL": "https://github.com/owner/repo"},
				"destination": map[string]any{"namespace": "28250"},
			},
		},
	}
	render := func(path string) (*GitHubPullRequestComment, error) {
		n := Notification{
			GitHub: &GitHubNotification{
				RepoURLPath: "{{.app.spec.source.repoURL}}",
				PullRequestComment: &GitHubPullRequestComment{
					Content:               "deployed",
					PullRequestNumberPath: path,
				},
			},
		}
		templater, err := n.GetTemplater("", template.FuncMap{})
		require.NoError(t, err)
		var notification Notification
		err = templater(&notification, vars)
		if err != nil {
			return nil, err
		}
		return notification.GitHub.PullRequestComment, nil
	}

	t.Run("renders the pull request number", func(t *testing.T) {
		c, err := render("{{.app.spec.destination.namespace}}")
		require.NoError(t, err)
		assert.Equal(t, 28250, c.pullRequestNumber)
		assert.Equal(t, "{{.app.spec.destination.namespace}}", c.PullRequestNumberPath)
	})

	t.Run("unset keeps the commit lookup", func(t *testing.T) {
		c, err := render("")
		require.NoError(t, err)
		assert.Equal(t, 0, c.pullRequestNumber)
	})

	t.Run("rejects a value that is not a pull request number", func(t *testing.T) {
		_, err := render("{{.app.spec.source.repoURL}}")
		require.ErrorContains(t, err, "not a pull request number")
		_, err = render("0")
		require.ErrorContains(t, err, "not a pull request number")
	})
}

func TestGitHubService_Send_PullRequestCommentToNumber(t *testing.T) {
	issues, pulls, _, client := setupMockServices()
	pulls.prs = []*github.PullRequest{{Number: github.Ptr(28250)}, {Number: github.Ptr(28251)}, {Number: github.Ptr(28252)}}

	service := &gitHubService{client: client}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			PullRequestComment: &GitHubPullRequestComment{
				Content:           "deployed to preview 28250",
				pullRequestNumber: 28250,
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Equal(t, []int{28250}, issues.commentedIssues)
	assert.Equal(t, 0, pulls.listCalls, "the commit lookup must be skipped when a pull request number is set")
}

func TestGitHubService_Send_PullRequestCommentToAllPullRequestsWithCommit(t *testing.T) {
	issues, pulls, _, client := setupMockServices()
	pulls.prs = []*github.PullRequest{{Number: github.Ptr(28250)}, {Number: github.Ptr(28251)}}

	service := &gitHubService{client: client}

	err := service.Send(Notification{
		GitHub: &GitHubNotification{
			repoURL:  "https://github.com/owner/repo",
			revision: "abc123",
			PullRequestComment: &GitHubPullRequestComment{
				Content: "deployed",
			},
		},
	}, Destination{})

	require.NoError(t, err)
	assert.Equal(t, []int{28250, 28251}, issues.commentedIssues)
	assert.Equal(t, 1, pulls.listCalls)
}
