import Foundation

public protocol BoardLoading {
    func load(date: String?) async throws -> Board
}

public struct HotspotsAPI: BoardLoading {
    public enum Failure: LocalizedError, Equatable {
        case invalidURL
        case http(Int)
        case invalidResponse

        public var errorDescription: String? {
            switch self {
            case .invalidURL: return "请配置有效的榜单服务地址。"
            case .http(404): return "该日期暂无榜单。"
            case .http, .invalidResponse: return "暂时无法加载榜单。"
            }
        }
    }

    public let baseURL: URL
    private let session: URLSession

    public init(baseURL: URL, session: URLSession = .shared) {
        self.baseURL = baseURL
        self.session = session
    }

    public func load(date: String? = nil) async throws -> Board {
        let url = baseURL.appendingPathComponent("api").appendingPathComponent("snapshots")
        guard var components = URLComponents(url: url, resolvingAgainstBaseURL: false),
              let scheme = components.scheme, ["http", "https"].contains(scheme),
              components.host != nil else { throw Failure.invalidURL }
        if let date, !date.isEmpty { components.queryItems = [URLQueryItem(name: "date", value: date)] }
        guard let endpoint = components.url else { throw Failure.invalidURL }
        var request = URLRequest(url: endpoint, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 12)
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        let (data, response) = try await session.data(for: request)
        guard let http = response as? HTTPURLResponse else { throw Failure.invalidResponse }
        guard http.statusCode == 200 else { throw Failure.http(http.statusCode) }
        return try Self.decode(data)
    }

    public static func decode(_ data: Data) throws -> Board {
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .custom { container in
            let raw = try container.singleValueContainer().decode(String.self)
            let formatter = ISO8601DateFormatter()
            formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
            if let date = formatter.date(from: raw) { return date }
            formatter.formatOptions = [.withInternetDateTime]
            guard let date = formatter.date(from: raw) else {
                throw DecodingError.dataCorrupted(.init(codingPath: container.codingPath, debugDescription: "Invalid API timestamp"))
            }
            return date
        }
        return try decoder.decode(Board.self, from: data)
    }
}
