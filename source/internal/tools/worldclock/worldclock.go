// Package worldclock keeps the cities of the World Clock widget, which is
// built from widgets/WorldClock and reads them from the saved settings.
package worldclock

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/icons/lucide"

	"github.com/knothhe/odds/source/internal/tool"
	"github.com/knothhe/odds/source/internal/uicopy"
	"github.com/knothhe/odds/source/internal/widgetkit"
)

// Local is the city that follows the Mac's own time zone.
const Local = "local"

// MaxCities is the most clocks a widget shows, in its large size.
const MaxCities = 6

// Catalog lists the cities that can be added, west to east.
var Catalog = []string{
	"Pacific/Honolulu", "America/Anchorage", "America/Los_Angeles", "America/Vancouver",
	"America/Phoenix", "America/Denver", "America/Chicago", "America/Mexico_City",
	"America/Bogota", "America/Lima", "America/New_York", "America/Toronto",
	"America/Halifax", "America/Santiago", "America/Sao_Paulo", "America/Argentina/Buenos_Aires",
	"Atlantic/Reykjavik", "UTC", "Europe/London", "Europe/Dublin", "Europe/Lisbon",
	"Africa/Lagos", "Europe/Paris", "Europe/Berlin", "Europe/Madrid", "Europe/Rome",
	"Europe/Amsterdam", "Europe/Brussels", "Europe/Zurich", "Europe/Vienna", "Europe/Prague",
	"Europe/Warsaw", "Europe/Stockholm", "Europe/Oslo", "Europe/Copenhagen", "Africa/Cairo",
	"Africa/Johannesburg", "Europe/Athens", "Europe/Helsinki", "Asia/Jerusalem",
	"Europe/Istanbul", "Europe/Moscow", "Africa/Nairobi", "Asia/Riyadh", "Asia/Tehran",
	"Asia/Dubai", "Asia/Karachi", "Asia/Kolkata", "Asia/Kathmandu", "Asia/Dhaka",
	"Asia/Urumqi", "Asia/Yangon", "Asia/Bangkok", "Asia/Jakarta", "Asia/Ho_Chi_Minh",
	"Asia/Singapore", "Asia/Kuala_Lumpur", "Asia/Manila", "Asia/Shanghai", "Asia/Hong_Kong",
	"Asia/Taipei", "Australia/Perth", "Asia/Seoul", "Asia/Tokyo", "Australia/Adelaide",
	"Australia/Brisbane", "Australia/Sydney", "Australia/Melbourne", "Pacific/Auckland",
}

// Settings are the tool's stored preferences. The widget reads Cities from
// the configuration file under tools["world-clock"].
type Settings struct {
	Cities []string `json:"cities"`
}

// DefaultCities are shown until the user changes them; the widget falls back
// to the same list.
func DefaultCities() []string {
	return []string{Local, "America/New_York", "Europe/London", "Asia/Tokyo"}
}

// Tool holds the widget's cities.
type Tool struct {
	settings Settings
	// reloaded are the cities the widget was last asked to show.
	reloaded []string
	reload   func() error
	failed   bool
	pick     string
	query    string
}

var _ tool.Tool = (*Tool)(nil)

// New returns the tool with its default cities.
func New() *Tool {
	return &Tool{settings: Settings{Cities: DefaultCities()}, reload: widgetkit.ReloadAll}
}

func (t *Tool) ID() string    { return "world-clock" }
func (t *Tool) Title() string { return uicopy.WorldClock() }
func (t *Tool) Description() string {
	if !widgetsSupported() {
		return uicopy.WidgetsNeedNewerMacOS()
	}
	return ""
}
func (t *Tool) Icon() *ui.SVG          { return lucide.Globe() }
func (t *Tool) Actions() []tool.Action { return nil }
func (t *Tool) Settings() any          { return &t.settings }

// Cities returns the stored cities without duplicates or unknown ones, at
// most MaxCities, or the defaults when none remain.
func (t *Tool) Cities() []string {
	var list []string
	for _, zone := range t.settings.Cities {
		if (zone == Local || slices.Contains(Catalog, zone)) && !slices.Contains(list, zone) && len(list) < MaxCities {
			list = append(list, zone)
		}
	}
	if len(list) == 0 {
		return DefaultCities()
	}
	return list
}

// Name is a city's name in the app's language.
func Name(zone string) string {
	if zone == Local {
		return uicopy.LocalCity()
	}
	return uicopy.City(zone)
}

func (t *Tool) set(cities []string, changed func()) {
	t.settings.Cities = cities
	changed()
}

// SettingsSaved refreshes the widget once the settings it reads are saved,
// and at launch, when it may have been built from older settings.
func (t *Tool) SettingsSaved() {
	cities := t.Cities()
	if t.reloaded != nil && slices.Equal(cities, t.reloaded) {
		return
	}
	if err := t.reload(); err != nil {
		// Runs from source have no widget to refresh.
		if !t.failed {
			log.Printf("world-clock: reload widgets: %v", err)
		}
		t.failed = true
		return
	}
	t.reloaded = cities
}

func (t *Tool) SettingsItems(changed func()) []components.SettingsItem {
	cities := t.Cities()
	var items []components.SettingsItem
	for i, zone := range cities {
		name := Name(zone)
		items = append(items, components.SettingsItem{
			ID: "city-" + zone, Title: name, Keywords: []string{zone},
			Build: func(c *ui.Context) {
				ui.Row(c).Gap(c.Theme().Space(1)).Children(func() {
					up := components.IconButton(c.Key("up-"+zone), lucide.ArrowUp(), fmt.Sprintf(uicopy.MoveCityUp(), name), components.IconButtonPlain).Disabled(i == 0)
					if up.Clicked() && i > 0 {
						next := slices.Clone(cities)
						next[i-1], next[i] = next[i], next[i-1]
						t.set(next, changed)
					}
					remove := components.IconButton(c.Key("remove-"+zone), lucide.X(), fmt.Sprintf(uicopy.RemoveCity(), name), components.IconButtonPlain).Disabled(len(cities) == 1)
					if remove.Clicked() && len(cities) > 1 {
						t.set(slices.Delete(slices.Clone(cities), i, i+1), changed)
					}
				})
			},
		})
	}
	full := len(cities) >= MaxCities
	description := uicopy.CityOrder()
	if full {
		description = fmt.Sprintf(uicopy.CityLimit(), MaxCities)
	}
	items = append(items, components.SettingsItem{
		ID: "add-city", Title: uicopy.AddCity(), Description: description,
		Build: func(c *ui.Context) {
			sel := components.Select(c, &t.pick)
			sel.Trigger.Label(uicopy.AddCity()).MinWidth(160).Disabled(full).Children(func() {
				components.Text(c, uicopy.ChooseCity()).SingleLine().TextColor(c.Theme().TextMuted)
			})
			sel.Popup(func(panel ui.Element) {
				// The popup is no taller than the window; a long list must
				// scroll in a shrinking container or it spills past the panel.
				panel.MaxHeight(c.Theme().Rem(22))
				sel.SearchField(&t.query).Label(uicopy.SearchCities()).Placeholder(uicopy.SearchCities())
				components.ScrollView(c, components.ScrollViewOptions{}).FillWidth().Shrink(1).Children(func() {
					found := false
					for _, zone := range append([]string{Local}, Catalog...) {
						if slices.Contains(cities, zone) || !matches(zone, t.query) {
							continue
						}
						found = true
						sel.Item(zone).Label(Name(zone)).Children(func() { components.Text(c, Name(zone)).SingleLine() })
					}
					if !found {
						components.Text(c, uicopy.NoMatchingCities()).TextColor(c.Theme().TextMuted)
					}
				})
			})
			if t.pick != "" {
				if !full && !slices.Contains(cities, t.pick) {
					t.set(append(slices.Clone(cities), t.pick), changed)
				}
				t.pick, t.query = "", ""
			}
		},
	})
	return items
}

// matches reports whether the query finds the city by its name in either
// language or by its time zone identifier.
func matches(zone, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}
	fields := []string{Name(zone), strings.ReplaceAll(zone, "_", " ")}
	if en, zh, ok := uicopy.CityNames(zone); ok {
		fields = append(fields, en, zh)
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), query) {
			return true
		}
	}
	return false
}
