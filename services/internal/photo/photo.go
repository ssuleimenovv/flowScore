// Package photo has the players' photos. ESPN has almost none, so they are
// Wikimedia Commons', found once by cmd/photos and kept in photos.json: a
// request never waits for Wikidata.
package photo

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Photo is a player's picture and whom to credit for it: the licences of
// Commons ask for the author, the licence and a link to the file's page.
type Photo struct {
	URL     string `json:"url"`   // about 500 px wide
	Thumb   string `json:"thumb"` // about 250 px wide, for lists
	Author  string `json:"author"`
	License string `json:"license"` // "CC BY-SA 4.0"
	Page    string `json:"page"`    // the file's page on Commons
}

// Entry is a photo as photos.json keeps it. The names are there for
// whoever reads the file.
type Entry struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Author  string `json:"author"`
	License string `json:"license"`
	Page    string `json:"page"`
}

//go:embed photos.json
var file []byte

var photos = func() map[string]*Photo {
	var entries map[string]Entry
	if err := json.Unmarshal(file, &entries); err != nil {
		panic("photo: photos.json: " + err.Error())
	}
	byPlayer := make(map[string]*Photo, len(entries))
	for id, e := range entries {
		byPlayer[id] = &Photo{URL: e.URL, Thumb: thumb(e.URL), Author: e.Author, License: e.License, Page: e.Page}
	}
	return byPlayer
}()

// Of is the photo of a player by ESPN's ID; nil for one without
func Of(playerID string) *Photo {
	return photos[playerID]
}

// thumb is the same picture at half the width. Commons names the width in
// the address, and serves only a few of them: 250 and 500 are two. A picture
// smaller than 500 px comes whole, without a width.
func thumb(url string) string {
	return strings.Replace(url, "/500px-", "/250px-", 1)
}
