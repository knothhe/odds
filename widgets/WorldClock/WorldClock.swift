import AppIntents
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

struct WorldClockWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "world-clock", intent: WorldClockIntent.self, provider: WorldClockProvider()) { entry in
            WorldClockView(entry: entry)
                .containerBackground(.background, for: .widget)
        }
        .configurationDisplayName(Text("widget.name"))
        .description(Text("widget.description"))
        .supportedFamilies([.systemSmall, .systemMedium, .systemLarge])
    }
}

struct WorldClockIntent: WidgetConfigurationIntent {
    static let title: LocalizedStringResource = "intent.title"
    static let description = IntentDescription("intent.description")

    @Parameter(title: "intent.cities", size: [.systemSmall: 2, .systemMedium: 4, .systemLarge: 6])
    var cities: [ClockZone]?
}

struct WorldClockEntry: TimelineEntry {
    let date: Date
    let clocks: [ClockZone]
}

struct WorldClockProvider: AppIntentTimelineProvider {
    func placeholder(in context: Context) -> WorldClockEntry {
        entry(at: .now, cities: nil, family: context.family)
    }

    func snapshot(for configuration: WorldClockIntent, in context: Context) async -> WorldClockEntry {
        entry(at: .now, cities: configuration.cities, family: context.family)
    }

    /// One entry a minute for the next hour; WidgetKit asks again after it.
    func timeline(for configuration: WorldClockIntent, in context: Context) async -> Timeline<WorldClockEntry> {
        let start = Calendar.current.dateInterval(of: .minute, for: .now)?.start ?? .now
        let entries = (0..<60).map {
            entry(at: start.addingTimeInterval(Double($0) * 60), cities: configuration.cities, family: context.family)
        }
        return Timeline(entries: entries, policy: .atEnd)
    }

    private func entry(at date: Date, cities: [ClockZone]?, family: WidgetFamily) -> WorldClockEntry {
        let chosen = cities?.isEmpty == false ? cities! : ClockZone.defaults
        return WorldClockEntry(date: date, clocks: Array(chosen.prefix(clockLimits[family] ?? 4)))
    }
}
