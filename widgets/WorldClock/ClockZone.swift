import AppIntents
import Foundation

/// A clock the widget shows: a time zone identifier, or the Mac's own zone.
struct ClockZone: AppEntity, Hashable {
    static let localID = "local"
    static let typeDisplayRepresentation: TypeDisplayRepresentation = "entity.type"
    static let defaultQuery = ClockZoneQuery()

    let id: String

    init?(id: String) {
        guard id == Self.localID || TimeZone(identifier: id) != nil else { return nil }
        self.id = id
    }

    var isLocal: Bool { id == Self.localID }

    var timeZone: TimeZone {
        isLocal ? .autoupdatingCurrent : TimeZone(identifier: id) ?? .gmt
    }

    /// The city's name in the widget's language: a translated name when the
    /// catalog has one, otherwise the city part of the identifier.
    var name: String {
        if isLocal {
            return String(localized: "city.local")
        }
        let fallback = id.split(separator: "/").last.map { $0.replacingOccurrences(of: "_", with: " ") } ?? id
        return Bundle.main.localizedString(forKey: id, value: fallback, table: "Cities")
    }

    var displayRepresentation: DisplayRepresentation {
        let zone = timeZone.localizedName(for: .generic, locale: .current) ?? timeZone.identifier
        return DisplayRepresentation(
            title: "\(name)",
            subtitle: LocalizedStringResource("entity.subtitle \(zone) \(Self.gmtOffset(timeZone.secondsFromGMT()))")
        )
    }

    /// The clocks a widget shows before the user picks any.
    static let defaults: [ClockZone] = {
        let current = TimeZone.current.identifier
        let others = ["America/New_York", "Europe/London", "Asia/Tokyo", "Asia/Shanghai"]
            .filter { $0 != current }
        return ([localID] + others.prefix(3)).compactMap(ClockZone.init(id:))
    }()

    /// Cities offered before the user searches, west to east.
    static let suggested: [ClockZone] = {
        let now = Date()
        let cities = catalog.compactMap(ClockZone.init(id:))
            .sorted { $0.timeZone.secondsFromGMT(for: now) < $1.timeZone.secondsFromGMT(for: now) }
        return [ClockZone(id: localID)!] + cities
    }()

    static let catalog = [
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
    ]

    /// A UTC offset such as GMT+8 or GMT−5:30. It is notation, not copy.
    static func gmtOffset(_ seconds: Int) -> String {
        seconds == 0 ? "GMT" : "GMT" + signedHours(seconds)
    }

    /// +8, −5:30, using the minus sign for negative offsets.
    static func signedHours(_ seconds: Int) -> String {
        let minutes = abs(seconds) / 60
        let hours = "\(minutes / 60)" + (minutes % 60 == 0 ? "" : String(format: ":%02d", minutes % 60))
        return (seconds < 0 ? "\u{2212}" : "+") + hours
    }
}

struct ClockZoneQuery: EntityStringQuery {
    func entities(for identifiers: [ClockZone.ID]) async throws -> [ClockZone] {
        identifiers.compactMap(ClockZone.init(id:))
    }

    func suggestedEntities() async throws -> [ClockZone] {
        ClockZone.suggested
    }

    func entities(matching string: String) async throws -> [ClockZone] {
        let query = string.trimmingCharacters(in: .whitespaces)
        guard !query.isEmpty else { return ClockZone.suggested }
        let options: String.CompareOptions = [.caseInsensitive, .diacriticInsensitive, .widthInsensitive]
        let identifiers = [ClockZone.localID, "UTC"] + TimeZone.knownTimeZoneIdentifiers
        var seen = Set<String>()
        return identifiers.compactMap { id -> ClockZone? in
            guard seen.insert(id).inserted, let zone = ClockZone(id: id) else { return nil }
            let tz = zone.timeZone
            let fields = [
                zone.name, id.replacingOccurrences(of: "_", with: " "),
                tz.localizedName(for: .generic, locale: .current) ?? "",
                tz.abbreviation() ?? "",
            ]
            return fields.contains { $0.range(of: query, options: options) != nil } ? zone : nil
        }
    }
}
