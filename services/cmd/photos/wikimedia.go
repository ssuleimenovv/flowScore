package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/photo"
)

const (
	sparqlURL  = "https://query.wikidata.org/sparql"
	commonsURL = "https://commons.wikimedia.org/w/api.php"
	// Wikimedia turns away programs that do not say what they are
	userAgent = "football-photos/1.0"
)

var client = &http.Client{Timeout: 70 * time.Second}

// The footballers with a photo, by one property's values: ESPN's IDs or
// birthdays. Names come in the languages the squads are written in. Wikidata
// finds the people first (WITH) and only then their names: in one step it
// runs out of time.
const peopleQuery = `SELECT ?i ?born ?espn ?image (GROUP_CONCAT(DISTINCT ?n; separator="|") AS ?names)
WITH {
  SELECT ?i ?born (SAMPLE(?e) AS ?espn) (SAMPLE(?img) AS ?image) WHERE {
    VALUES ?key { %s }
    ?i %s ?key; wdt:P106 wd:Q937857; wdt:P18 ?img; wdt:P569 ?born.
    OPTIONAL { ?i wdt:P3681 ?e }
  } GROUP BY ?i ?born
} AS %%people
WHERE {
  INCLUDE %%people.
  { ?i rdfs:label ?n } UNION { ?i skos:altLabel ?n }
  FILTER(LANG(?n) IN ("en", "mul", "es", "pt", "fr", "de", "it"))
} GROUP BY ?i ?born ?espn ?image`

func byESPN(ctx context.Context, ids []string) ([]person, error) {
	return people(ctx, "wdt:P3681", ids, `"%s"`)
}

func byBirthday(ctx context.Context, days []string) ([]person, error) {
	return people(ctx, "wdt:P569", days, `"%sT00:00:00Z"^^xsd:dateTime`)
}

func people(ctx context.Context, property string, keys []string, literal string) ([]person, error) {
	values := make([]string, len(keys))
	for i, k := range keys {
		values[i] = fmt.Sprintf(literal, k)
	}
	form := url.Values{"query": {fmt.Sprintf(peopleQuery, strings.Join(values, " "), property)}, "format": {"json"}}
	type value struct{ Value string }
	var raw struct {
		Results struct {
			Bindings []struct{ I, Born, Espn, Image, Names value }
		}
	}
	if err := ask(ctx, sparqlURL, form, &raw); err != nil {
		return nil, err
	}
	found := make([]person, 0, len(raw.Results.Bindings))
	for _, b := range raw.Results.Bindings {
		born, _, _ := strings.Cut(b.Born.Value, "T")
		image, err := url.PathUnescape(last(b.Image.Value))
		if err != nil {
			return nil, err
		}
		found = append(found, person{
			id: last(b.I.Value), espn: b.Espn.Value, born: born,
			names: strings.Split(b.Names.Value, "|"), image: image,
		})
	}
	return found, nil
}

// last is an address's part after the last slash
func last(address string) string {
	return address[strings.LastIndex(address, "/")+1:]
}

var tags = regexp.MustCompile(`<[^>]*>`)

// files asks Commons for the pictures, at most 50 at once, by their names
func files(ctx context.Context, names []string) (map[string]photo.Entry, error) {
	form := url.Values{
		"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "prop": {"imageinfo"},
		"iiprop": {"url|extmetadata"}, "iiurlwidth": {"500"}, "iiextmetadatafilter": {"Artist|LicenseShortName"},
		"titles": {"File:" + strings.Join(names, "|File:")},
	}
	var raw struct {
		Query struct {
			Pages []struct {
				Title     string
				ImageInfo []struct {
					ThumbURL       string
					DescriptionURL string
					ExtMetadata    map[string]struct{ Value any }
				}
			}
		}
	}
	if err := ask(ctx, commonsURL, form, &raw); err != nil {
		return nil, err
	}
	found := map[string]photo.Entry{}
	for _, p := range raw.Query.Pages {
		if len(p.ImageInfo) == 0 {
			continue
		}
		info := p.ImageInfo[0]
		text := func(key string) string {
			s, _ := info.ExtMetadata[key].Value.(string)
			return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, " "))), " ")
		}
		address, _, _ := strings.Cut(info.ThumbURL, "?") // Commons marks its links for statistics
		found[strings.TrimPrefix(p.Title, "File:")] = photo.Entry{
			URL: address, Author: text("Artist"), License: text("LicenseShortName"), Page: info.DescriptionURL,
		}
	}
	return found, nil
}

// ask posts a form and reads the JSON answer. Wikidata gives a program about
// a minute of its time per minute, then answers 429 and says how long to
// wait; it sometimes fails too. Both are tried again.
func ask(ctx context.Context, address string, form url.Values, into any) error {
	for try := 1; ; try++ {
		wait, err := post(ctx, address, form, into)
		if err == nil || try == 6 {
			return err
		}
		log.Printf("%v, again in %v", err, wait)
		time.Sleep(wait)
	}
}

// post is one try; after a failed one, wait is how long to hold the next
func post(ctx context.Context, address string, form url.Values, into any) (wait time.Duration, err error) {
	wait = 10 * time.Second
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(form.Encode()))
	if err != nil {
		return wait, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	res, err := client.Do(req)
	if err != nil {
		return wait, err
	}
	defer res.Body.Close()
	if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil {
		wait = time.Duration(s+1) * time.Second
	}
	if res.StatusCode != http.StatusOK {
		return wait, fmt.Errorf("%s: %s", req.URL.Host, res.Status)
	}
	return wait, json.NewDecoder(res.Body).Decode(into)
}
