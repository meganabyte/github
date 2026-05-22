package issues_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/google/go-github/v28/github"
)

func TestGetIssueCreatedTimes(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/repos/o/r/issues", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error()
		}
		want := url.Values{}
		want.Set("milestone", "*")
		want.Set("state", "closed")
		want.Set("assignee", "a")
		want.Set("creator", "c")
		want.Set("mentioned", "m")
		want.Set("labels", "a,b")
		want.Set("sort", "updated")
		want.Set("direction", "asc")
		want.Set("since", "2013-08-01T00:00:00Z")

		r.ParseForm()
		if !reflect.DeepEqual(r.Form, want) {
			t.Errorf("Request parameters: %v, want %v", r.Form, url.Values{})
		}
		fmt.Fprintf(w, `[{"number" : 1}]`)
	})

	opt := &github.IssueListByRepoOptions{
		Milestone: "*",
		State:     "closed",
		Assignee:  "a",
		Creator:   "c",
		Mentioned: "m",
		Labels:    []string{"a", "b"},
		Sort:      "updated",
		Direction: "asc",
		Since:     time.Date(2013, time.August, 1, 0, 0, 0, 0, time.UTC),
		ListOptions: github.ListOptions{Page: 0, PerPage: 0},
	}
	issues, _, err := client.Issues.ListByRepo(context.Background(), "o", "r", opt)
	if err != nil {
		t.Errorf("GetIssuesCreated returned error %v", err)
	}
	num := 1
	gotTime := issues[0].GetCreatedAt().Format("2006-01-02T15:04:05Z07:00")
	wantIssues := []*github.Issue{{Number: &num}}
	wantTime := wantIssues[0].GetCreatedAt().Format("2006-01-02T15:04:05Z07:00")
	if !reflect.DeepEqual(gotTime, wantTime) {
		t.Errorf("GetIssuesCreated returned %+v, want %+v", gotTime, wantTime)
	}
}

func setup() (client *github.Client, mux *http.ServeMux, teardown func()) {
	mux = http.NewServeMux()
	handler := http.NewServeMux()
	handler.Handle("/api-v3/", http.StripPrefix("/api-v3", mux))
	handler.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {})
	server := httptest.NewServer(handler)

	client = github.NewClient(nil)
	u, _ := url.Parse(server.URL + "/api-v3/")
	client.BaseURL = u
	client.UploadURL = u

	return client, mux, server.Close
}
