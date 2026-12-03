package worldclock

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/knothhe/odds/source/internal/uicopy"
)

func TestCatalogZonesAndNamesMatchTheWidget(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "widgets", "WorldClock", "Cities.xcstrings"))
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Strings map[string]struct {
			Localizations map[string]struct {
				StringUnit struct{ Value string } `json:"stringUnit"`
			} `json:"localizations"`
		} `json:"strings"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Strings) != len(Catalog) {
		t.Errorf("widget names %d cities, catalog has %d", len(catalog.Strings), len(Catalog))
	}
	for _, zone := range Catalog {
		if _, err := time.LoadLocation(zone); err != nil {
			t.Errorf("%s: %v", zone, err)
		}
		en, zh, ok := uicopy.CityNames(zone)
		widget := catalog.Strings[zone].Localizations
		if !ok || widget["en"].StringUnit.Value != en || widget["zh-Hans"].StringUnit.Value != zh {
			t.Errorf("%s: app %q/%q, widget %q/%q", zone, en, zh, widget["en"].StringUnit.Value, widget["zh-Hans"].StringUnit.Value)
		}
	}
}

func TestCitiesDropUnknownAndDuplicateZonesAndKeepTheLimit(t *testing.T) {
	tool := New()
	tool.settings.Cities = []string{"Asia/Tokyo", "Mars/Olympus", "Asia/Tokyo", Local, "Europe/Paris", "Europe/Berlin", "Asia/Seoul", "UTC", "Asia/Dubai"}
	want := []string{"Asia/Tokyo", Local, "Europe/Paris", "Europe/Berlin", "Asia/Seoul", "UTC"}
	if got := tool.Cities(); !slices.Equal(got, want) {
		t.Fatalf("cities %v, want %v", got, want)
	}
	tool.settings.Cities = []string{"Mars/Olympus"}
	if got := tool.Cities(); !slices.Equal(got, DefaultCities()) {
		t.Fatalf("cities %v, want defaults", got)
	}
}

func TestSettingsSavedReloadsOnlyAfterChanges(t *testing.T) {
	tool := New()
	reloads := 0
	tool.reload = func() error { reloads++; return nil }
	tool.SettingsSaved()
	tool.SettingsSaved()
	if reloads != 1 {
		t.Fatalf("%d reloads at launch, want 1", reloads)
	}
	tool.settings.Cities = []string{"Asia/Tokyo"}
	tool.SettingsSaved()
	if reloads != 2 {
		t.Fatalf("%d reloads after a change, want 2", reloads)
	}
}

func TestSettingsSavedRetriesAfterAFailedReload(t *testing.T) {
	tool := New()
	fail := true
	reloads := 0
	tool.reload = func() error {
		reloads++
		if fail {
			return errors.New("no widget")
		}
		return nil
	}
	tool.SettingsSaved()
	fail = false
	tool.SettingsSaved()
	tool.SettingsSaved()
	if reloads != 2 {
		t.Fatalf("%d reloads, want 2", reloads)
	}
}

func TestSearchFindsCitiesInEitherLanguageAndByZone(t *testing.T) {
	for _, query := range []string{"tok", "东京", "Asia/Tokyo", "  TOKYO "} {
		if !matches("Asia/Tokyo", query) {
			t.Errorf("%q does not find Tokyo", query)
		}
	}
	if matches("Asia/Tokyo", "paris") {
		t.Error("paris finds Tokyo")
	}
}
