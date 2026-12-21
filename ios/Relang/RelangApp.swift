import SwiftUI
import HotspotsCore

@main
struct RelangApp: App {
    @StateObject private var model = makeModel()

    @MainActor
    private static func makeModel() -> DashboardModel {
        guard let url = serviceURL else { return DashboardModel(api: nil) }
        return DashboardModel(api: HotspotsAPI(baseURL: url), cache: LatestBoardCache(service: url))
    }

    var body: some Scene {
        WindowGroup {
            DashboardView(model: model)
                .preferredColorScheme(.light)
        }
    }

    private static var serviceURL: URL? {
        let configured = Bundle.main.object(forInfoDictionaryKey: "HotspotsAPIURL") as? String
        #if DEBUG
        let development = ProcessInfo.processInfo.environment["HOTSPOTS_API_URL"]
        let value = development ?? configured.flatMap { $0.isEmpty ? nil : $0 } ?? "http://localhost:8080"
        #else
        let value = configured ?? ""
        #endif
        guard let url = URL(string: value), let host = url.host else { return nil }
        #if DEBUG
        if url.scheme == "http", ["localhost", "127.0.0.1", "::1"].contains(host) { return url }
        #endif
        return url.scheme == "https" ? url : nil
    }
}
