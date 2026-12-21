import Foundation

public struct Board: Codable, Equatable {
    public let date: String
    public let dates: [String]
    public let platforms: [Platform]
    public let snapshots: [Snapshot]

    public func title(now: Date = Date()) -> String {
        date == BeijingDate.day(for: now) ? "今日热点" : BeijingDate.label(date) + "热点"
    }

    public func entries(platformID: String? = nil, overview: Bool = false) -> [Entry] {
        let preview = overview && platformID == nil && snapshots.count > 1
        var entries: [Entry] = []
        for platform in platforms where platformID == nil || platform.id == platformID {
            guard let snapshot = snapshots.first(where: { $0.platform == platform.id }) else { continue }
            let topics = preview ? Array(snapshot.topics.prefix(2)) : snapshot.topics
            entries.append(contentsOf: topics.map { Entry(platform: platform, snapshot: snapshot, topic: $0) })
        }
        if preview {
            let order = Dictionary(platforms.enumerated().map { ($0.element.id, $0.offset) }, uniquingKeysWith: min)
            entries.sort {
                if $0.topic.rank != $1.topic.rank { return $0.topic.rank < $1.topic.rank }
                return order[$0.platform.id, default: Int.max] < order[$1.platform.id, default: Int.max]
            }
        }
        return entries
    }
}

public struct Platform: Codable, Equatable, Identifiable {
    public let id: String
    public let name: String
    public let short: String?
    public let sub: String
    public let metric: String
}

public struct Snapshot: Codable, Equatable {
    public let date: String
    public let platform: String
    public let updatedAt: Date
    public let sample: Bool
    public let topics: [Topic]
}

public struct Topic: Codable, Equatable {
    public let id: String
    public let title: String
    public let value: String
    public let rank: Int
    public let change: Int
}

public struct Entry: Codable, Equatable, Identifiable {
    public struct ID: Hashable {
        public let platform: String
        public let topic: String
    }

    public let platform: Platform
    public let topic: Topic
    public let date: String
    public let updatedAt: Date
    public let sample: Bool
    public var id: ID { ID(platform: platform.id, topic: topic.id) }

    init(platform: Platform, snapshot: Snapshot, topic: Topic) {
        self.platform = platform
        self.topic = topic
        self.date = snapshot.date
        self.updatedAt = snapshot.updatedAt
        self.sample = snapshot.sample
    }

    public static func search(_ entries: [Entry], query: String) -> [Entry] {
        let term = query.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !term.isEmpty else { return entries }
        return entries.filter {
            "\($0.platform.name) \($0.topic.title)".range(of: term, options: [.caseInsensitive, .diacriticInsensitive]) != nil
        }
    }
}

public enum BeijingDate {
    private static let zone = TimeZone(identifier: "Asia/Shanghai") ?? TimeZone(secondsFromGMT: 8 * 3600)!

    private static func formatter(_ pattern: String, locale: String = "en_US_POSIX") -> DateFormatter {
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: locale)
        formatter.timeZone = zone
        formatter.dateFormat = pattern
        return formatter
    }

    public static func day(for date: Date = Date()) -> String {
        formatter("yyyy-MM-dd").string(from: date)
    }

    public static func time(_ date: Date) -> String {
        formatter("HH:mm").string(from: date)
    }

    public static func label(_ day: String, includeWeekday: Bool = false) -> String {
        guard let date = formatter("yyyy-MM-dd").date(from: day) else { return day }
        return formatter(includeWeekday ? "M月d日 · EEEE" : "M月d日", locale: "zh_CN").string(from: date)
    }

    public static func weekday(_ day: String) -> String {
        guard let date = formatter("yyyy-MM-dd").date(from: day) else { return "" }
        return formatter("EEEE", locale: "zh_CN").string(from: date)
    }
}
