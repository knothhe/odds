import WidgetKit

// Loaded by odds (internal/widgetkit) to refresh its widgets after their
// settings change. WidgetCenter has no Objective-C or C interface, so this
// gives it one.
@_cdecl("odds_reload_widgets")
public func oddsReloadWidgets() {
    WidgetCenter.shared.reloadAllTimelines()
}
