import Foundation
import XCTest
@testable import HotspotsCore

final class HistorySearchTests: XCTestCase {
    private let dates = (1...8).map { "2026-12-0\($0)" }

    private func board(_ date: String, rank: Int = 1) -> Board {
        let platform = Platform(id: "google", name: "Google Trends", short: "Google", sub: "趋势", metric: "搜索量")
        let topic = Topic(id: "ski", title: "Café Ski", value: "500+", rank: rank, change: 0)
        let snapshot = Snapshot(date: date, platform: platform.id, updatedAt: Date(), sample: true, topics: [topic])
        return Board(date: date, dates: dates, platforms: [platform], snapshots: [snapshot])
    }

    @MainActor
    func testPagingReusesCurrentBoardAndGroupsRepeatedTopicByDate() async throws {
        let boards = dates.enumerated().map { board($1, rank: $0 + 1) }
        let api = ArchiveAPI(boards)
        let search = HistorySearch(api: api, dates: dates + [dates[7]], current: boards[7])
        XCTAssertEqual(search.pageCount, 2)
        await search.loadPage(0)
        let results = search.matches(for: " cafe ")
        XCTAssertEqual(results.map(\.date), Array(dates.reversed().prefix(7)))
        XCTAssertEqual(results.compactMap { $0.entries.first?.topic.rank }, [8, 7, 6, 5, 4, 3, 2])
        XCTAssertEqual(search.matches(for: "GOOGLE").count, 7)
        XCTAssertTrue(search.matches(for: "  ").isEmpty)
        XCTAssertTrue(search.matches(for: "missing").isEmpty)
        await search.loadPage(0)
        let firstPage = await api.requests
        XCTAssertEqual(firstPage.sorted(), Array(dates[1...6]))

        await search.loadPage(1)
        XCTAssertEqual(search.pageDates, [dates[0]])
        XCTAssertEqual(search.matches(for: "ski").map(\.date), [dates[0]])
        await search.loadPage(2)
        XCTAssertEqual(search.pageIndex, 1)
        let allRequests = await api.requests
        XCTAssertEqual(allRequests.count, 7)
    }

    @MainActor
    func testIncompletePageRetriesOnlyUnavailableAndMismatchedDates() async {
        let api = ArchiveAPI([board(dates[0])])
        await api.setResponse(board(dates[0]), for: dates[1])
        let search = HistorySearch(api: api, dates: Array(dates.prefix(3)), current: nil)
        await search.loadPage(0)
        XCTAssertFalse(search.isLoading)
        XCTAssertEqual(search.unavailableDates, [dates[2], dates[1]])
        XCTAssertEqual(search.matches(for: "ski").map(\.date), [dates[0]])
        for date in dates[1...2] { await api.setResponse(board(date), for: date) }
        await search.loadPage(0)
        XCTAssertEqual(search.unavailableDates, [])
        XCTAssertEqual(search.matches(for: "ski").count, 3)
        let requests = await api.requests
        XCTAssertEqual(requests.sorted(), [dates[0], dates[1], dates[1], dates[2], dates[2]])
    }

    @MainActor
    func testLateResponseCannotChangeNewPage() async {
        let api = ArchiveAPI(dates.map { board($0) })
        let search = HistorySearch(api: api, dates: dates, current: nil)
        await api.beforeResponse(for: dates[0]) {
            await search.loadPage(0)
        }
        await search.loadPage(1)
        XCTAssertFalse(search.isLoading)
        XCTAssertEqual(search.pageIndex, 0)
        XCTAssertEqual(search.matches(for: "ski").count, 7)
        XCTAssertFalse(search.matches(for: "ski").contains { $0.date == dates[0] })
    }

    @MainActor
    func testOpeningOlderHitKeepsItsSampleRankAndFavoriteDate() async throws {
        let recent = board(dates[7])
        let older = board(dates[6], rank: 6)
        let api = ArchiveAPI([recent, older])
        let suite = "relang.history-tests.\(UUID().uuidString)"
        let storage = try XCTUnwrap(UserDefaults(suiteName: suite))
        defer { storage.removePersistentDomain(forName: suite) }
        let favorites = Favorites(storage: storage)
        let dashboard = DashboardModel(api: api, favorites: favorites)
        await dashboard.selectDate(recent.date)
        let search = dashboard.makeHistorySearch()
        await search.loadPage(0)
        let matches = search.matches(for: "ski")
        let hit = try XCTUnwrap(matches.last?.entries.first)
        XCTAssertTrue(hit.sample)
        XCTAssertEqual(hit.topic.rank, 6)
        dashboard.toggleSave(hit)
        XCTAssertEqual(favorites.load().first?.date, older.date)
        XCTAssertTrue(dashboard.isSaved(try XCTUnwrap(matches.first?.entries.first)))
        XCTAssertEqual(dashboard.displayedDate, recent.date)
        dashboard.query = "ski"
        await dashboard.selectDate(hit.date)
        XCTAssertEqual(dashboard.board, older)
        XCTAssertEqual(dashboard.query, "")
    }

    @MainActor
    func testHistoryAgainstGoMySQLPreservesDashboard() async throws {
        guard let raw = ProcessInfo.processInfo.environment["RELANG_IOS_E2E_URL"] else {
            throw XCTSkip("Set RELANG_IOS_E2E_URL to exercise the real Go/MySQL service")
        }
        let api = HotspotsAPI(baseURL: try XCTUnwrap(URL(string: raw)))
        let dashboard = DashboardModel(api: api)
        await dashboard.refresh()
        let original = try XCTUnwrap(dashboard.board)
        let previous = try XCTUnwrap(original.dates.dropFirst().first)
        let expected = try await api.load(date: previous)
        let entry = try XCTUnwrap(expected.entries().first)
        let search = dashboard.makeHistorySearch()
        await search.loadPage(0)
        XCTAssertTrue(search.unavailableDates.isEmpty)
        let matches = search.matches(for: entry.topic.title)
        XCTAssertTrue(matches.first { $0.date == previous }?.entries.contains(entry) == true)
        XCTAssertEqual(dashboard.board, original)
        XCTAssertNil(dashboard.error)
    }
}

private actor ArchiveAPI: BoardLoading {
    private var responses: [String: Board]
    private var actions: [String: () async -> Void] = [:]
    private(set) var requests: [String] = []

    init(_ boards: [Board]) {
        responses = Dictionary(uniqueKeysWithValues: boards.map { ($0.date, $0) })
    }

    func setResponse(_ board: Board, for date: String) { responses[date] = board }
    func beforeResponse(for date: String, action: @escaping () async -> Void) { actions[date] = action }

    func load(date: String?) async throws -> Board {
        guard let date else { throw HotspotsAPI.Failure.invalidResponse }
        requests.append(date)
        if let action = actions.removeValue(forKey: date) { await action() }
        guard let board = responses[date] else { throw HotspotsAPI.Failure.http(503) }
        return board
    }
}
