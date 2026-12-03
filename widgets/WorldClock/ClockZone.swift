import Foundation

/// A clock the widget shows: a time zone, or the Mac's own zone.
struct ClockZone: Hashable {
    /// The zone that follows the Mac's own time zone.
    static let local = "local"

    /// A time zone identifier such as Asia/Tokyo, or local.
    let zone: String

    init?(zone: String) {
        guard zone == Self.local || TimeZone(identifier: zone) != nil else { return nil }
        self.zone = zone
    }

    var isLocal: Bool { zone == Self.local }

    var timeZone: TimeZone {
        isLocal ? .autoupdatingCurrent : TimeZone(identifier: zone) ?? .gmt
    }

    /// The city's name in the widget's language: a translated name when the
    /// catalog has one, otherwise the city part of the identifier.
    var name: String {
        if isLocal {
            return String(localized: "city.local")
        }
        let fallback = zone.split(separator: "/").last.map { $0.replacingOccurrences(of: "_", with: " ") } ?? zone
        return Bundle.main.localizedString(forKey: zone, value: fallback, table: "Cities")
    }

    /// The clocks a widget shows before odds has saved any: the defaults of
    /// worldclock.DefaultCities.
    static let defaults = [local, "America/New_York", "Europe/London", "Asia/Tokyo"].compactMap(ClockZone.init(zone:))

    /// +8, −5:30, using the minus sign for negative offsets.
    static func signedHours(_ seconds: Int) -> String {
        let minutes = abs(seconds) / 60
        let hours = "\(minutes / 60)" + (minutes % 60 == 0 ? "" : String(format: ":%02d", minutes % 60))
        return (seconds < 0 ? "\u{2212}" : "+") + hours
    }
}
