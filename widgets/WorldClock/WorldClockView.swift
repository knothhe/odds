import SwiftUI
import WidgetKit

/// What a clock shows at one moment, relative to the Mac's own time zone.
struct ClockReading {
    let zone: ClockZone
    let date: Date

    var time: String {
        date.formatted(Date.FormatStyle(date: .omitted, time: .shortened, timeZone: zone.timeZone))
    }

    var hour: Int { calendar(zone.timeZone).component(.hour, from: date) }
    var minute: Int { calendar(zone.timeZone).component(.minute, from: date) }
    var isDaytime: Bool { (6..<18).contains(hour) }

    /// −1, 0 or 1: the clock's calendar day against the local one.
    var dayOffset: Int {
        let fields: Set<Calendar.Component> = [.year, .month, .day]
        let utc = calendar(.gmt)
        guard let there = utc.date(from: calendar(zone.timeZone).dateComponents(fields, from: date)),
              let here = utc.date(from: calendar(.autoupdatingCurrent).dateComponents(fields, from: date))
        else { return 0 }
        return utc.dateComponents([.day], from: here, to: there).day ?? 0
    }

    /// Today, Tomorrow or Yesterday, then how far the clock is from local time.
    var detail: String {
        let day: String = switch dayOffset {
        case 1: String(localized: "day.tomorrow")
        case -1: String(localized: "day.yesterday")
        default: String(localized: "day.today")
        }
        let difference = zone.timeZone.secondsFromGMT(for: date) - TimeZone.autoupdatingCurrent.secondsFromGMT(for: date)
        if difference == 0 {
            return day
        }
        let hours = ClockZone.signedHours(difference)
        let offset = abs(difference) == 3600
            ? String(localized: "offset.hour \(hours)")
            : String(localized: "offset.hours \(hours)")
        return String(localized: "detail \(day) \(offset)")
    }

    private func calendar(_ timeZone: TimeZone) -> Calendar {
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = timeZone
        return calendar
    }
}

struct WorldClockView: View {
    @Environment(\.widgetFamily) private var family
    let entry: WorldClockEntry

    var body: some View {
        ClockLayout(family: family, entry: entry)
    }
}

/// The clocks of an entry, laid out for one widget size.
struct ClockLayout: View {
    let family: WidgetFamily
    let entry: WorldClockEntry

    private var readings: [ClockReading] {
        entry.clocks.map { ClockReading(zone: $0, date: entry.date) }
    }

    var body: some View {
        switch family {
        case .systemSmall:
            if readings.count == 1 {
                SingleClock(reading: readings[0])
            } else {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(Array(readings.enumerated()), id: \.offset) { index, reading in
                        if index > 0 {
                            Divider().padding(.vertical, 8)
                        }
                        DigitalClock(reading: reading)
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
            }
        case .systemMedium:
            HStack(alignment: .top, spacing: 8) {
                ForEach(Array(readings.enumerated()), id: \.offset) { _, reading in
                    ClockColumn(reading: reading)
                        .frame(maxWidth: .infinity)
                }
            }
            .frame(maxHeight: .infinity)
        default:
            VStack(spacing: 0) {
                ForEach(Array(readings.enumerated()), id: \.offset) { index, reading in
                    if index > 0 {
                        Divider()
                    }
                    ClockRow(reading: reading)
                        .frame(maxHeight: .infinity)
                }
            }
        }
    }
}

private struct SingleClock: View {
    let reading: ClockReading

    var body: some View {
        VStack(spacing: 6) {
            AnalogClock(reading: reading)
                .frame(width: 76, height: 76)
            Text(reading.zone.name)
                .font(.headline)
                .lineLimit(1)
            Text(reading.time)
                .font(.subheadline.monospacedDigit())
                .foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

private struct DigitalClock: View {
    let reading: ClockReading

    var body: some View {
        VStack(alignment: .leading, spacing: 1) {
            Text(reading.zone.name)
                .font(.subheadline.weight(.semibold))
                .lineLimit(1)
            Text(reading.time)
                .font(.system(.title2, design: .rounded).weight(.semibold).monospacedDigit())
                .lineLimit(1)
                .minimumScaleFactor(0.7)
                .widgetAccentable()
            Text(reading.detail)
                .font(.caption2)
                .foregroundStyle(.secondary)
                .lineLimit(1)
        }
    }
}

private struct ClockColumn: View {
    let reading: ClockReading

    var body: some View {
        VStack(spacing: 3) {
            AnalogClock(reading: reading)
                .frame(width: 56, height: 56)
                .padding(.bottom, 4)
            Text(reading.zone.name)
                .font(.caption.weight(.semibold))
            Text(reading.time)
                .font(.caption.monospacedDigit())
            Text(reading.detail)
                .font(.caption2)
                .foregroundStyle(.secondary)
        }
        .lineLimit(1)
        .minimumScaleFactor(0.8)
    }
}

private struct ClockRow: View {
    let reading: ClockReading

    var body: some View {
        HStack(spacing: 10) {
            AnalogClock(reading: reading)
                .frame(width: 30, height: 30)
            VStack(alignment: .leading, spacing: 1) {
                Text(reading.zone.name)
                    .font(.headline)
                Text(reading.detail)
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
            .lineLimit(1)
            Spacer(minLength: 8)
            Text(reading.time)
                .font(.system(.title2, design: .rounded).weight(.semibold).monospacedDigit())
                .lineLimit(1)
                .widgetAccentable()
        }
    }
}

/// A clock face: light by day, dark by night, as in a world clock.
private struct AnalogClock: View {
    let reading: ClockReading

    var body: some View {
        GeometryReader { proxy in
            let size = min(proxy.size.width, proxy.size.height)
            // Fixed, so that day stays light and night dark in either appearance.
            let face = Color(white: reading.isDaytime ? 0.93 : 0.22)
            let ink = Color(white: reading.isDaytime ? 0.1 : 0.95)
            let hour = Double(reading.hour % 12) + Double(reading.minute) / 60
            ZStack {
                Circle().fill(face)
                if size >= 40 {
                    ForEach(0..<12, id: \.self) { tick in
                        Capsule()
                            .fill(ink.opacity(tick % 3 == 0 ? 0.6 : 0.3))
                            .frame(width: size * 0.025, height: size * (tick % 3 == 0 ? 0.09 : 0.06))
                            .offset(y: -size * 0.4)
                            .rotationEffect(.degrees(Double(tick) * 30))
                    }
                }
                hand(length: size * 0.26, width: size * 0.06, angle: hour * 30, color: ink)
                hand(length: size * 0.38, width: size * 0.04, angle: Double(reading.minute) * 6, color: ink)
                Circle()
                    .fill(Color.accentColor)
                    .frame(width: size * 0.09, height: size * 0.09)
                    .widgetAccentable()
            }
            .frame(width: size, height: size)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }

    private func hand(length: Double, width: Double, angle: Double, color: Color) -> some View {
        Capsule()
            .fill(color)
            .frame(width: width, height: length)
            .offset(y: -length / 2)
            .rotationEffect(.degrees(angle))
    }
}
