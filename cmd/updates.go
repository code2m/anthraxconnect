// Copyright Kailash Nadh (https://github.com/knadh/listmonk)
// SPDX-License-Identifier: AGPL-3.0
// Adapted from listmonk for AnthraxConnect.

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// updateCheckURL points at this repository's latest published GitHub release.
const updateCheckURL = "https://api.github.com/repos/code2m/anthraxconnect/releases/latest"

const updateCheckTimeout = 10 * time.Second

// AppUpdate mirrors the shape the admin UI expects for an available update.
type AppUpdate struct {
	Update struct {
		ReleaseVersion string `json:"release_version"`
		ReleaseDate    string `json:"release_date"`
		URL            string `json:"url"`
		Description    string `json:"description"`

		// This is computed and set locally based on the local version.
		IsNew bool `json:"is_new"`
	} `json:"update"`
}

// githubRelease is the subset of the GitHub releases API this app reads.
type githubRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
}

// checkUpdates is a blocking function that checks for updates to the app
// at the given intervals. On detecting a new update (new semver), it
// sets the global update status that renders a prompt on the UI.
func checkUpdates(curVersion string, interval time.Duration, app *App) {
	client := &http.Client{Timeout: updateCheckTimeout}

	fnCheck := func() {
		out, err := fetchAppUpdate(client, updateCheckURL)
		if err != nil {
			app.lo.Warn("error checking for app updates", "err", err)
			return
		}
		if out == nil {
			return
		}

		if isNewRelease(curVersion, out.Update.ReleaseVersion) {
			out.Update.IsNew = true
			app.lo.Info("new update available", "version", out.Update.ReleaseVersion)
		}

		app.Lock()
		app.update = out
		app.Unlock()
	}

	// Give a 5 minute buffer after app start in case the admin wants to disable
	// update checks entirely and not make a request at startup.
	time.Sleep(time.Minute * 5)
	fnCheck()

	// Thereafter, check every $interval.
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		fnCheck()
	}
}

func isNewRelease(curVersion, releaseVersion string) bool {
	return semver.IsValid(releaseVersion) && semver.Compare(releaseVersion, curVersion) > 0
}

// fetchAppUpdate reads the latest GitHub release and converts it to AppUpdate.
// A repository without any published release (404) is not an error.
func fetchAppUpdate(client *http.Client, url string) (*AppUpdate, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "anthraxconnect")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	if rel.Draft || rel.Prerelease || rel.TagName == "" {
		return nil, nil
	}

	var out AppUpdate
	out.Update.ReleaseVersion = rel.TagName
	out.Update.URL = rel.HTMLURL
	out.Update.Description = releaseDescription(rel)
	if t, err := time.Parse(time.RFC3339, rel.PublishedAt); err == nil {
		out.Update.ReleaseDate = t.Format("2006-01-02")
	}
	return &out, nil
}

// releaseDescription returns a short, single-line summary for the update banner.
func releaseDescription(rel githubRelease) string {
	desc := strings.TrimSpace(rel.Name)
	if desc == "" {
		desc = strings.TrimSpace(strings.SplitN(rel.Body, "\n", 2)[0])
	}
	desc = strings.TrimLeft(desc, "# ")
	if len(desc) > 200 {
		desc = strings.TrimSpace(desc[:200]) + "…"
	}
	return desc
}
