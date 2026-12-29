package youtube

import (
	_ "embed"
	"encoding/json"
)

// The clubs' own channels by ESPN's team ID. YouTube cannot be asked which
// channel is a club's, so the list is made by hand: the clubs of the five
// leagues in 2026/27. The names are there for whoever edits the file.
//
//go:embed channels.json
var channelsFile []byte

var channels = func() map[string]string {
	var file map[string]struct{ Channel string }
	if err := json.Unmarshal(channelsFile, &file); err != nil {
		panic("youtube: channels.json: " + err.Error())
	}
	byTeam := make(map[string]string, len(file))
	for id, c := range file {
		byTeam[id] = c.Channel
	}
	return byTeam
}()

// ChannelOf is a club's channel; "" for a club without one
func ChannelOf(teamID string) string {
	return channels[teamID]
}
