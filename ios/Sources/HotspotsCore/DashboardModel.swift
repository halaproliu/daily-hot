import Combine
import Foundation

@MainActor
public final class DashboardModel: ObservableObject {
    @Published public private(set) var board: Board?
    @Published public private(set) var dates: [String] = []
    @Published public private(set) var isLoading = false
    @Published public private(set) var error: String?
    @Published public private(set) var saved: [Entry]
    @Published public var platform: Platform?
    @Published public var query = ""

    private let api: (any BoardLoading)?
    private let cache: LatestBoardCache?
    private let favorites: Favorites
    private var request = UUID()
    private var requestedDate: String?

    public init(api: (any BoardLoading)?, favorites: Favorites = Favorites(), cache: LatestBoardCache? = nil) {
        self.api = api
        self.cache = cache
        self.favorites = favorites
        saved = favorites.load()
    }

    public var displayedDate: String? { requestedDate ?? board?.date }

    public func makeHistorySearch() -> HistorySearch {
        HistorySearch(api: api, dates: dates, current: error == nil ? board : nil)
    }

    // A nil date asks the server for the latest available day on every refresh.
    public func selectDate(_ date: String?) async {
        if requestedDate != date { board = nil }
        requestedDate = date
        platform = nil
        query = ""
        await refresh()
    }

    public func refreshWhileActive(
        waitForNext: () async throws -> Void = { try await Task.sleep(for: .seconds(15 * 60)) }
    ) async {
        while !Task.isCancelled {
            if requestedDate == nil && !isLoading { await refresh() }
            do {
                try await waitForNext()
            } catch {
                return
            }
        }
    }

    public func refresh() async {
        let id = UUID()
        request = id
        if board == nil { error = nil }
        isLoading = true
        defer { if request == id { isLoading = false } }
        guard let api else {
            error = HotspotsAPI.Failure.invalidURL.localizedDescription
            return
        }
        do {
            let data = try await api.load(date: requestedDate)
            guard request == id, !Task.isCancelled else { return }
            if let requestedDate, requestedDate != data.date {
                throw HotspotsAPI.Failure.invalidResponse
            }
            self.error = nil
            display(data)
            if requestedDate == nil { await cache?.store(data) }
        } catch {
            guard request == id, !Task.isCancelled else { return }
            if !Self.canUseCache(for: error) || board?.snapshots.isEmpty == true {
                board = nil
            } else if board == nil {
                let stored = await cache?.load(date: requestedDate)
                guard request == id, !Task.isCancelled else { return }
                if let stored { display(stored) }
            }
            self.error = (error as? HotspotsAPI.Failure)?.localizedDescription
                ?? "暂时无法加载榜单，请检查网络连接后重试。"
        }
    }

    private func display(_ data: Board) {
        board = data
        dates = data.dates
        if let current = platform {
            platform = data.platforms.first { $0.id == current.id }
        }
    }

    private static func canUseCache(for error: Error) -> Bool {
        if case HotspotsAPI.Failure.http(let status) = error {
            return (500...599).contains(status) || status == 408 || status == 429
        }
        return error is URLError
    }

    public func toggleSave(_ entry: Entry) { saved = favorites.toggle(entry) }
    public func isSaved(_ entry: Entry) -> Bool { saved.contains { $0.id == entry.id } }
}
