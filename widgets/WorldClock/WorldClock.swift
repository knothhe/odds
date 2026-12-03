import SwiftUI
import WidgetKit

@main
struct OddsWidgets: WidgetBundle {
    var body: some Widget {
        WorldClockWidget()
    }
}

/// How many clocks each widget size shows.
let clockLimits: [WidgetFamily: Int] = [.systemSmall: 2, .systemMedium: 4, .systemLarge: 6]

/// The cities are chosen in odds Settings rather than in the widget's own
/// configuration: macOS decodes App Intents configurations only for apps
/// signed by an Apple team, which odds is not.
struct WorldClockWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "world-clock", provider: WorldClockProvider()) { entry in
            WorldClockView(entry: entry)
                .containerBackground(.background, for: .widget)
        }
        .configurationDisplayName(Text("widget.name"))
        .description(Text("widget.description"))
        .supportedFamilies([.systemSmall, .systemMedium, .systemLarge])
    }
}

struct WorldClockEntry: TimelineEntry {
    let date: Date
    let clocks: [ClockZone]
}

struct WorldClockProvider: TimelineProvider {
    func placeholder(in context: Context) -> WorldClockEntry {
        entry(at: .now, clocks: ClockZone.defaults, family: context.family)
    }

    func getSnapshot(in context: Context, completion: @escaping (WorldClockEntry) -> Void) {
        completion(entry(at: .now, clocks: Settings.load(), family: context.family))
    }

    /// One entry a minute for the next hour; WidgetKit asks again after it,
    /// and odds asks again whenever its settings change.
    func getTimeline(in context: Context, completion: @escaping (Timeline<WorldClockEntry>) -> Void) {
        let clocks = Settings.load()
        let start = Calendar.current.dateInterval(of: .minute, for: .now)?.start ?? .now
        let entries = (0..<60).map {
            entry(at: start.addingTimeInterval(Double($0) * 60), clocks: clocks, family: context.family)
        }
        completion(Timeline(entries: entries, policy: .atEnd))
    }

    private func entry(at date: Date, clocks: [ClockZone], family: WidgetFamily) -> WorldClockEntry {
        WorldClockEntry(date: date, clocks: Array(clocks.prefix(clockLimits[family] ?? 4)))
    }
}

/// The world clock settings odds saves in its configuration file, which the
/// widget's sandbox may read: tools["world-clock"].cities.
enum Settings {
    static func load() -> [ClockZone] {
        guard let directory = Bundle.main.object(forInfoDictionaryKey: "OddsDataDirectory") as? String,
              let home = getpwuid(getuid())?.pointee.pw_dir
        else { return ClockZone.defaults }
        let file = URL(fileURLWithPath: String(cString: home))
            .appendingPathComponent("Library/Application Support", isDirectory: true)
            .appendingPathComponent(directory, isDirectory: true)
            .appendingPathComponent("config.json")
        guard let data = try? Data(contentsOf: file),
              let config = try? JSONDecoder().decode(Config.self, from: data),
              let cities = config.tools?.worldClock?.cities
        else { return ClockZone.defaults }
        let clocks = cities.compactMap(ClockZone.init(zone:))
        return clocks.isEmpty ? ClockZone.defaults : clocks
    }

    private struct Config: Decodable {
        let tools: Tools?
    }

    private struct Tools: Decodable {
        let worldClock: WorldClock?
        enum CodingKeys: String, CodingKey { case worldClock = "world-clock" }
    }

    private struct WorldClock: Decodable {
        let cities: [String]?
    }
}
