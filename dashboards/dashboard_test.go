package dashboards

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestDashboardsArePortable checks every shipped dashboard is valid JSON that
// imports cleanly into any Grafana: no pinned data source, no dashboard id and
// no private network addresses.
func TestDashboardsArePortable(t *testing.T) {
	files, err := filepath.Glob("*.json")
	if err != nil {
		t.Fatal(err)
	}

	if len(files) == 0 {
		t.Fatal("no dashboards found")
	}

	privateIP := regexp.MustCompile(`\b(10\.\d+\.\d+\.\d+|192\.168\.\d+\.\d+|172\.(1[6-9]|2\d|3[01])\.\d+\.\d+)\b`)
	pinnedDS := regexp.MustCompile(`"uid":\s*"P[A-F0-9]{15}"`)

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}

		var dash struct {
			ID         *int `json:"id"`
			Templating struct {
				List []struct {
					Name    string         `json:"name"`
					Type    string         `json:"type"`
					Current map[string]any `json:"current"`
				} `json:"list"`
			} `json:"templating"`
		}

		if err := json.Unmarshal(raw, &dash); err != nil {
			t.Fatalf("%s is not valid JSON: %v", f, err)
		}

		if dash.ID != nil {
			t.Errorf("%s: id must be null so it imports cleanly", f)
		}

		for _, v := range dash.Templating.List {
			if v.Type == "datasource" && len(v.Current) != 0 {
				t.Errorf("%s: data source variable %q must not pin a data source", f, v.Name)
			}
		}

		if pinnedDS.Match(raw) {
			t.Errorf("%s: references a hardcoded data source uid", f)
		}

		if m := privateIP.Find(raw); m != nil {
			t.Errorf("%s: contains a private IP address %s", f, m)
		}
	}
}
