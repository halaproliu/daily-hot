import Combine
import Foundation

public struct HistoryMatches: Identifiable {
    public let date: String
    public let entries: [Entry]
    public var id: String { date }
}

@MainActor
public final class HistorySearch: ObservableObject {
    private static let pageSize = 7
    private let api: (any BoardLoading)?
    private let dates: [String]
    private let current: Board?
    private var request = UUID()

    @Published private var entries: [String: [Entry]] = [:]
    @Published public private(set) var pageIndex = 0
    @Published public private(set) var isLoading = true

    init(api: (any BoardLoading)?, dates: [String], current: Board?) {
        self.api = api
        self.dates = Set(dates).sorted(by: >)
        self.current = current
    }

    public var pageCount: Int { (dates.count + Self.pageSize - 1) / Self.pageSize }

    public var pageDates: [String] {
        Array(dates.dropFirst(pageIndex * Self.pageSize).prefix(Self.pageSize))
    }

    public var unavailableDates: [String] {
        isLoading ? [] : pageDates.filter { entries[$0] == nil }
    }

    public func matches(for query: String) -> [HistoryMatches] {
        guard !query.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return [] }
        return pageDates.compactMap { date in
            guard let topics = entries[date] else { return nil }
            let hits = Entry.search(topics, query: query)
            return hits.isEmpty ? nil : HistoryMatches(date: date, entries: hits)
        }
    }

    // Loading the same page again retries only the missing dates.
    public func loadPage(_ index: Int) async {
        guard (0..<pageCount).contains(index), !Task.isCancelled else { return }
        let id = UUID()
        request = id
        isLoading = true
        defer { if request == id { isLoading = false } }
        if index != pageIndex {
            entries = [:]
            pageIndex = index
        }
        if let current, pageDates.contains(current.date) { include(current) }
        guard let api else { return }
        await withTaskGroup(of: Board?.self) { group in
            for date in pageDates where entries[date] == nil {
                group.addTask {
                    guard let board = try? await api.load(date: date),
                          board.date == date, !board.snapshots.isEmpty,
                          board.snapshots.allSatisfy({ $0.date == date }) else { return nil }
                    return board
                }
            }
            for await board in group {
                guard request == id, !Task.isCancelled else {
                    group.cancelAll()
                    return
                }
                if let board { include(board) }
            }
        }
    }

    private func include(_ board: Board) {
        entries[board.date] = board.entries()
    }
}
