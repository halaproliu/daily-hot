import Foundation
import XCTest
@testable import HotspotsCore

final class BoardTests: XCTestCase {
    private let response = """
    {
      "date":"2026-12-19","dates":["2026-12-19"],"platforms":[
        {"id":"google","name":"Google Trends","short":"Google","sub":"搜索趋势","metric":"搜索量"},
        {"id":"douyin","name":"抖音","sub":"热榜","metric":"热度"}
      ],"snapshots":[
        {"date":"2026-12-19","platform":"douyin","updatedAt":"2026-12-19T00:00:00Z","sample":true,
         "topics":[{"id":"winter","title":"冬日穿搭","value":"500万","rank":1,"change":0}]},
        {"date":"2026-12-19","platform":"google","updatedAt":"2026-12-19T00:15:00.125Z","sample":false,
         "topics":[{"id":"ski","title":"Café Ski","value":"2,000+","rank":1,"change":1},
                   {"id":"ice","title":"Ice Rink","value":"500+","rank":2,"change":-1},
                   {"id":"snow","title":"Snow","value":"200+","rank":3,"change":0}]}
      ]
    }
    """

    func testAPIModelDecodesBothTimestampFormatsAndStatus() throws {
        let board = try HotspotsAPI.decode(Data(response.utf8))
        XCTAssertEqual(board.platforms.count, 2)
        XCTAssertEqual(board.snapshots.map(\.sample), [true, false])
        XCTAssertEqual(board.snapshots[1].updatedAt.timeIntervalSince(board.snapshots[0].updatedAt), 900.125, accuracy: 0.0001)
        XCTAssertEqual(BeijingDate.time(board.snapshots[1].updatedAt), "08:15")
        XCTAssertEqual(BeijingDate.label(board.date), "12月19日")
        XCTAssertEqual(BeijingDate.day(for: board.snapshots[0].updatedAt.addingTimeInterval(-1)), "2026-12-19")
    }

    func testPlatformFilterOverviewAndSearch() throws {
        let board = try HotspotsAPI.decode(Data(response.utf8))
        XCTAssertEqual(board.entries(platformID: "douyin").map(\.topic.id), ["winter"])
        XCTAssertEqual(board.entries(overview: true).map(\.topic.id), ["ski", "winter", "ice"])
        let single = Board(date: board.date, dates: board.dates, platforms: board.platforms,
                           snapshots: board.snapshots.filter { $0.platform == "google" })
        XCTAssertEqual(single.entries(overview: true).map(\.topic.id), ["ski", "ice", "snow"])
        XCTAssertEqual(Entry.search(board.entries(), query: "  cafe ").map(\.topic.id), ["ski"])
        XCTAssertEqual(Entry.search(board.entries(), query: "抖音").map(\.topic.id), ["winter"])
        XCTAssertEqual(Entry.search(board.entries(), query: "不存在"), [])
    }

    func testSampleTitleFollowsBeijingMidnight() throws {
        let sample = response.replacingOccurrences(of: "\"sample\":false", with: "\"sample\":true")
        let board = try HotspotsAPI.decode(Data(sample.utf8))
        let midnight = try XCTUnwrap(ISO8601DateFormatter().date(from: "2026-12-19T16:00:00Z"))
        XCTAssertEqual(board.title(now: midnight.addingTimeInterval(-1)), "今日热点")
        XCTAssertEqual(board.title(now: midnight), "12月19日热点")
    }

    @MainActor
    func testRefreshRetriesSelectedDayAndTodayResetsFilters() async throws {
        let history = try HotspotsAPI.decode(Data(response.utf8))
        let api = TestAPI(history: history)
        let model = DashboardModel(api: api)
        await model.selectDate(history.date)
        model.platform = history.platforms[0]
        model.query = "ski"

        await api.failNextRequest()
        await model.refresh()
        XCTAssertNotNil(model.error)
        XCTAssertFalse(model.isLoading)
        await model.refresh()
        XCTAssertNil(model.error)
        XCTAssertEqual(model.board?.date, history.date)
        XCTAssertEqual(model.platform?.id, "google")
        XCTAssertEqual(model.query, "ski")

        await model.selectDate(nil)
        XCTAssertEqual(model.board?.date, "2026-12-21")
        XCTAssertNil(model.platform)
        XCTAssertTrue(model.query.isEmpty)
        let requests = await api.requestedDates
        XCTAssertEqual(requests, [history.date, history.date, history.date, nil])
    }

    @MainActor
    func testActiveRefreshFollowsNewDayAndPreservesFiltersDuringRecovery() async throws {
        let first = try HotspotsAPI.decode(Data(response.utf8))
        let next = try HotspotsAPI.decode(Data(response.replacingOccurrences(
            of: "2026-12-19", with: "2026-12-20").utf8))
        let api = TestAPI(history: first, latest: first)
        let model = DashboardModel(api: api)
        var checks = 0
        await model.refreshWhileActive {
            checks += 1
            switch checks {
            case 1:
                XCTAssertEqual(model.board, first)
                model.platform = first.platforms[0]
                model.query = "ski"
                await api.setLatest(next)
                await api.failNextRequest()
            case 2:
                XCTAssertNotNil(model.error)
                XCTAssertEqual(model.board, first)
            default:
                throw CancellationError()
            }
        }
        XCTAssertNil(model.error)
        XCTAssertEqual(model.board, next)
        XCTAssertEqual(model.platform?.id, "google")
        XCTAssertEqual(model.query, "ski")
        let requests = await api.requestedDates
        XCTAssertEqual(requests, [nil, nil, nil])
    }

    @MainActor
    func testActiveCheckSkipsInFlightManualRefresh() async throws {
        let board = try HotspotsAPI.decode(Data(response.utf8))
        let api = TestAPI(history: board, latest: board)
        let model = DashboardModel(api: api)
        await api.beforeNextResponse {
            await model.refreshWhileActive { throw CancellationError() }
        }
        await model.refresh()
        let requests = await api.requestedDates
        XCTAssertEqual(requests, [nil])
        XCTAssertEqual(model.board, board)
        XCTAssertFalse(model.isLoading)
    }

    @MainActor
    func testActiveRefreshSkipsPinnedDateUntilReturningToToday() async throws {
        let history = try HotspotsAPI.decode(Data(response.utf8))
        let api = TestAPI(history: history)
        let model = DashboardModel(api: api)
        await model.selectDate(history.date)
        model.platform = history.platforms[1]
        await model.refreshWhileActive { throw CancellationError() }
        XCTAssertEqual(model.board, history)
        XCTAssertEqual(model.platform?.id, "douyin")
        await model.selectDate(nil)
        await model.refreshWhileActive { throw CancellationError() }
        let requests = await api.requestedDates
        XCTAssertEqual(requests, [history.date, nil, nil])
    }

    @MainActor
    func testOfflineRelaunchRespectsSourceAndDateAndRecovers() async throws {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: file) }
        let source = try XCTUnwrap(URL(string: "https://example.com"))
        let cache = LatestBoardCache(service: source, file: file)
        let archive = try HotspotsAPI.decode(Data(response.utf8))
        let latest = try HotspotsAPI.decode(Data(response.replacingOccurrences(
            of: "2026-12-19", with: "2026-12-21").utf8))
        let api = TestAPI(history: archive, latest: latest)
        let first = DashboardModel(api: api, cache: cache)
        await first.refresh()
        await first.selectDate(archive.date)
        XCTAssertEqual(first.board, archive)

        let other = LatestBoardCache(service: source.appendingPathComponent("other"), file: file)
        let wrongService = await other.load(date: nil)
        XCTAssertNil(wrongService)
        let model = DashboardModel(api: api, cache: LatestBoardCache(service: source, file: file))
        await api.failNextRequest(URLError(.notConnectedToInternet))
        await model.refresh()
        XCTAssertEqual(model.board, latest)
        XCTAssertNotNil(model.error)
        XCTAssertEqual(model.dates, latest.dates)

        await api.failNextRequest()
        await model.selectDate(archive.date)
        XCTAssertNil(model.board)
        XCTAssertEqual(model.displayedDate, archive.date)
        XCTAssertEqual(model.dates, latest.dates)
        XCTAssertNotNil(model.error)

        await api.failNextRequest(HotspotsAPI.Failure.http(404))
        await model.selectDate(latest.date)
        XCTAssertNil(model.board)
        await model.selectDate(nil)
        XCTAssertEqual(model.board, latest)
        XCTAssertNil(model.error)
    }

    func testMissingCorruptAndEmptyCacheAreIgnored() async throws {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: file) }
        let cache = LatestBoardCache(service: try XCTUnwrap(URL(string: "https://example.com")), file: file)
        let missing = await cache.load(date: nil)
        XCTAssertNil(missing)
        try Data("invalid".utf8).write(to: file)
        let corrupt = await cache.load(date: nil)
        XCTAssertNil(corrupt)
        let board = try HotspotsAPI.decode(Data(response.utf8))
        await cache.store(board)
        let restored = await cache.load(date: board.date)
        XCTAssertEqual(restored, board)
        await cache.store(Board(date: "", dates: [], platforms: board.platforms, snapshots: []))
        let empty = await cache.load(date: nil)
        XCTAssertNil(empty)
    }

    func testFavoritesRestoreAcrossInstancesAndToggleByStableID() throws {
        let suite = "relang.favorites-tests.\(UUID().uuidString)"
        let storage = try XCTUnwrap(UserDefaults(suiteName: suite))
        defer { storage.removePersistentDomain(forName: suite) }
        let board = try HotspotsAPI.decode(Data(response.utf8))
        let entry = try XCTUnwrap(board.entries().first)
        XCTAssertEqual(Favorites(storage: storage).toggle(entry), [entry])
        XCTAssertEqual(Favorites(storage: storage).load(), [entry])
        let later = try HotspotsAPI.decode(Data(response.replacingOccurrences(of: "2026-12-19", with: "2026-12-20").utf8))
        let updated = try XCTUnwrap(later.entries().first)
        XCTAssertEqual(updated.id, entry.id)
        XCTAssertEqual(Favorites(storage: storage).toggle(updated), [])
        XCTAssertEqual(Favorites(storage: storage).load(), [])
    }

    private func localAPI() throws -> HotspotsAPI {
        guard let raw = ProcessInfo.processInfo.environment["RELANG_IOS_E2E_URL"] else {
            throw XCTSkip("Set RELANG_IOS_E2E_URL to exercise the real Go/MySQL service")
        }
        return HotspotsAPI(baseURL: try XCTUnwrap(URL(string: raw)))
    }

    @MainActor
    func testNextAutomaticCheckRestoresCacheFromGoMySQL() async throws {
        let api = try localAPI()
        let file = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: file) }
        let cache = LatestBoardCache(service: api.baseURL, file: file)
        let model = DashboardModel(api: api, cache: cache)
        var checks = 0
        await model.refreshWhileActive {
            checks += 1
            XCTAssertNil(model.error)
            let stored = await cache.load(date: nil)
            XCTAssertNotNil(stored)
            XCTAssertEqual(stored, model.board)
            if checks == 2 { throw CancellationError() }
            // Simulate eviction between checks without waiting 15 minutes.
            try FileManager.default.removeItem(at: file)
        }
        XCTAssertEqual(checks, 2)
    }

    func testRealGoMySQLEndToEnd() async throws {
        let api = try localAPI()
        let latest = try await api.load()
        XCTAssertEqual(latest.platforms.count, 6)
        XCTAssertFalse(latest.date.isEmpty)
        XCTAssertFalse(latest.snapshots.isEmpty)
        let historicalDate = try XCTUnwrap(latest.dates.last)
        let history = try await api.load(date: historicalDate)
        XCTAssertEqual(history.date, historicalDate)
        XCTAssertTrue(history.snapshots.allSatisfy { $0.date == historicalDate })
        do {
            _ = try await api.load(date: "1900-01-01")
            XCTFail("expected an error for an absent date")
        } catch let error as HotspotsAPI.Failure {
            XCTAssertEqual(error, .http(404))
        }
    }
}

private actor TestAPI: BoardLoading {
    let history: Board
    private var latest: Board
    private var failure: Error?
    private var beforeResponse: (() async -> Void)?
    private(set) var requestedDates: [String?] = []

    init(history: Board, latest: Board? = nil) {
        self.history = history
        self.latest = latest ?? Board(date: "2026-12-21", dates: ["2026-12-21", history.date],
                                     platforms: history.platforms, snapshots: [])
    }

    func failNextRequest(_ error: Error = HotspotsAPI.Failure.http(503)) { failure = error }
    func setLatest(_ board: Board) { latest = board }
    func beforeNextResponse(_ action: @escaping () async -> Void) { beforeResponse = action }

    func load(date: String?) async throws -> Board {
        requestedDates.append(date)
        if let action = beforeResponse {
            beforeResponse = nil
            await action()
        }
        if let failure {
            self.failure = nil
            throw failure
        }
        if date == history.date { return history }
        return latest
    }
}
