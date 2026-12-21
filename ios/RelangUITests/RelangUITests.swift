import Network
import XCTest

final class RelangUITests: XCTestCase {
    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    private var serviceURL: String {
        ProcessInfo.processInfo.environment["RELANG_IOS_E2E_URL"] ?? "http://localhost:8080"
    }

    private func launch(using url: String? = nil) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchEnvironment["HOTSPOTS_API_URL"] = url ?? serviceURL
        app.launch()
        return app
    }

    private func openArchive(in app: XCUIApplication) {
        app.buttons["tab-history"].tap()
        let archived = app.buttons["history-2026-12-19"]
        XCTAssertTrue(archived.waitForExistence(timeout: 15))
        archived.tap()
        let date = app.staticTexts["hero-date"]
        let loaded = NSPredicate(format: "exists == true AND label BEGINSWITH %@", "2026.12.19")
        let ready = XCTNSPredicateExpectation(predicate: loaded, object: date)
        XCTAssertEqual(XCTWaiter.wait(for: [ready], timeout: 20), .completed)
    }

    private func capture(_ name: String, in app: XCUIApplication) {
        let image = XCTAttachment(screenshot: app.screenshot())
        image.name = name
        image.lifetime = .keepAlways
        add(image)
    }

    func testReadsGoMySQLAndOpensHistoricalPlatform() {
        let app = launch()
        let date = app.staticTexts["hero-date"]
        XCTAssertTrue(date.waitForExistence(timeout: 30))
        let latest = date.label
        XCTAssertTrue(app.buttons["platform-google"].exists)
        capture("Latest", in: app)

        openArchive(in: app)
        capture("Archive", in: app)
        let douyin = app.buttons["platform-douyin"]
        XCTAssertTrue(douyin.waitForExistence(timeout: 15))
        douyin.tap()
        XCTAssertTrue(app.buttons["topic-douyin-0"].waitForExistence(timeout: 15))
        XCUIDevice.shared.press(.home)
        app.activate()
        XCTAssertTrue(date.label.hasPrefix("2026.12.19"))
        XCTAssertTrue(douyin.isSelected)
        XCTAssertTrue(app.staticTexts["sample-status"].exists)
        app.buttons["topic-douyin-0"].tap()
        XCTAssertTrue(app.staticTexts["detail-title"].waitForExistence(timeout: 15))
        XCTAssertEqual(app.staticTexts["detail-title"].label, "冬日里的第一场雪")
        XCTAssertTrue(app.staticTexts["#1"].exists)
        XCTAssertTrue(app.staticTexts["912.6万"].exists)
        capture("Detail", in: app)
        app.buttons["close-detail"].tap()
        app.buttons["tab-today"].tap()
        let returned = XCTNSPredicateExpectation(
            predicate: NSPredicate(format: "exists == true AND label == %@", latest), object: date
        )
        XCTAssertEqual(XCTWaiter.wait(for: [returned], timeout: 20), .completed)
        XCTAssertTrue(app.buttons["platform-all"].isSelected)
    }

    func testSearchAndFavoriteSurvivesRelaunch() {
        let app = launch()
        XCTAssertTrue(app.staticTexts["hero-title"].waitForExistence(timeout: 30))
        openArchive(in: app)
        app.buttons["search-toggle"].tap()
        let search = app.textFields["topic-search"]
        XCTAssertTrue(search.waitForExistence(timeout: 15))
        search.tap()
        search.typeText("December photo")
        let row = app.buttons["topic-reels-0"]
        XCTAssertTrue(app.staticTexts["搜索结果"].waitForExistence(timeout: 15))
        XCTAssertTrue(row.waitForExistence(timeout: 15))
        XCTAssertFalse(app.buttons["topic-douyin-0"].exists)
        row.tap()
        let favorite = app.buttons["toggle-favorite"]
        XCTAssertTrue(favorite.waitForExistence(timeout: 15))
        let alreadySaved = favorite.label.contains("已收藏")
        if !alreadySaved { favorite.tap() }
        XCTAssertTrue(favorite.label.contains("已收藏"))
        app.terminate()
        app.launch()
        XCTAssertTrue(app.buttons["tab-saved"].waitForExistence(timeout: 30))
        app.buttons["tab-saved"].tap()
        XCTAssertTrue(app.buttons["topic-reels-0"].waitForExistence(timeout: 15))
        app.buttons["topic-reels-0"].tap()
        let persistedFavorite = app.buttons["toggle-favorite"]
        XCTAssertTrue(persistedFavorite.waitForExistence(timeout: 15))
        XCTAssertTrue(persistedFavorite.label.contains("已收藏"))
        if !alreadySaved {
            XCTAssertEqual(app.staticTexts["detail-title"].label, "December photo dump")
            persistedFavorite.tap()
            XCTAssertTrue(persistedFavorite.label.contains("收藏话题"))
        }
    }

    private func searchHistory(in app: XCUIApplication) {
        XCTAssertTrue(app.staticTexts["hero-title"].waitForExistence(timeout: 30))
        app.buttons["tab-history"].tap()
        app.buttons["search-toggle"].tap()
        let field = app.textFields["topic-search"]
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.tap()
        field.typeText("December photo\n")
        XCTAssertTrue(app.buttons["tab-history"].isSelected)
        XCTAssertTrue(app.staticTexts["history-match-count"].waitForExistence(timeout: 25))
    }

    func testHistorySearchOpensEachDaysTopicAndBoard() {
        let app = launch()
        searchHistory(in: app)
        let newer = app.buttons["history-2026-12-19-topic-reels-0"]
        let older = app.buttons["history-2026-12-18-topic-reels-0"]
        XCTAssertTrue(newer.waitForExistence(timeout: 10))
        XCTAssertTrue(older.waitForExistence(timeout: 10))
        XCTAssertLessThan(newer.frame.minY, older.frame.minY)
        XCTAssertTrue(older.label.contains("示例"))
        capture("HistorySearch", in: app)
        older.tap()
        XCTAssertTrue(app.staticTexts["detail-title"].waitForExistence(timeout: 15))
        XCTAssertEqual(app.staticTexts["detail-title"].label, "December photo dump")
        XCTAssertTrue(app.staticTexts["845万"].exists)
        let favorite = app.buttons["toggle-favorite"]
        if !favorite.label.contains("已收藏") {
            favorite.tap()
            XCTAssertTrue(favorite.label.contains("已收藏"))
            favorite.tap()
        }
        app.buttons["close-detail"].tap()
        app.buttons["open-board-2026-12-18"].tap()
        let date = app.staticTexts["hero-date"]
        XCTAssertTrue(date.waitForExistence(timeout: 15))
        XCTAssertTrue(date.label.hasPrefix("2026.12.18"))
        XCTAssertTrue(app.buttons["tab-today"].isSelected)
        XCTAssertFalse(app.textFields["topic-search"].exists)
    }

    func testHistorySearchRetriesMissingDateWithoutLosingOtherMatches() throws {
        let app = try launchWithTransientFailure(failingDate: "2026-12-19")
        searchHistory(in: app)
        let notice = app.staticTexts["history-unavailable"]
        XCTAssertTrue(notice.waitForExistence(timeout: 10))
        XCTAssertTrue(notice.label.contains("2026-12-19"))
        let missing = app.buttons["history-2026-12-19-topic-reels-0"]
        let existing = app.buttons["history-2026-12-18-topic-reels-0"]
        XCTAssertFalse(missing.exists)
        XCTAssertTrue(existing.exists)
        app.buttons["retry-history"].tap()
        XCTAssertTrue(missing.waitForExistence(timeout: 20))
        XCTAssertTrue(existing.exists)
        XCTAssertFalse(notice.exists)
        app.buttons["search-toggle"].tap()
        XCTAssertTrue(app.buttons["history-2026-12-19"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["tab-history"].isSelected)
    }

    private func launchWithTransientFailure(date: String? = nil, failingDate: String? = nil) throws -> XCUIApplication {
        var endpoint = try XCTUnwrap(URL(string: serviceURL)).appendingPathComponent("api/snapshots")
        if let date { endpoint.append(queryItems: [URLQueryItem(name: "date", value: date)]) }
        let server = try RefreshServer(endpoint: endpoint, failingDate: failingDate)
        addTeardownBlock { server.listener.cancel() }
        let ready = expectation(description: "Local refresh test server is ready")
        server.listener.stateUpdateHandler = { state in
            if case .ready = state { ready.fulfill() }
        }
        server.listener.start(queue: server.queue)
        wait(for: [ready], timeout: 15)
        let port = try XCTUnwrap(server.listener.port)
        return launch(using: "http://localhost:\(port.rawValue)")
    }

    private func waitForRecovery(in app: XCUIApplication) {
        let recovered = XCTNSPredicateExpectation(
            predicate: NSPredicate(format: "exists == false"), object: app.buttons["retry-board"]
        )
        XCTAssertEqual(XCTWaiter.wait(for: [recovered], timeout: 20), .completed)
        XCTAssertFalse(app.staticTexts["cached-board"].exists)
        XCTAssertTrue(app.staticTexts["hero-title"].exists)
    }

    func testForegroundRefreshRecoversAndKeepsPlatform() throws {
        let app = try launchWithTransientFailure()
        let google = app.buttons["platform-google"]
        XCTAssertTrue(google.waitForExistence(timeout: 30))
        google.tap()
        XCTAssertFalse(app.staticTexts["cached-board"].exists)

        XCUIDevice.shared.press(.home)
        app.activate()
        XCTAssertTrue(app.staticTexts["cached-board"].waitForExistence(timeout: 20))
        XCTAssertTrue(google.isSelected)

        XCUIDevice.shared.press(.home)
        app.activate()
        waitForRecovery(in: app)
        XCTAssertTrue(google.isSelected)
    }

    func testPullToRefreshAndRetryRestoresFilteredBoard() throws {
        let app = try launchWithTransientFailure()
        let google = app.buttons["platform-google"]
        XCTAssertTrue(google.waitForExistence(timeout: 30))
        google.tap()
        XCTAssertTrue(google.isSelected)

        let start = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.26))
        let end = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.81))
        start.press(forDuration: 0.1, thenDragTo: end)
        let retry = app.buttons["retry-board"]
        XCTAssertTrue(retry.waitForExistence(timeout: 20))
        XCTAssertTrue(app.staticTexts["cached-board"].exists)
        XCTAssertTrue(google.isSelected)
        retry.tap()
        waitForRecovery(in: app)
        XCTAssertTrue(google.isSelected)
    }

    func testUnavailableServiceAfterRelaunchKeepsLastBoardReadable() throws {
        let app = try launchWithTransientFailure(date: "2026-12-19")
        let topic = app.buttons["topic-douyin-0"]
        XCTAssertTrue(topic.waitForExistence(timeout: 30))
        app.terminate()
        app.launch()

        let notice = app.staticTexts["cached-board"]
        XCTAssertTrue(notice.waitForExistence(timeout: 30))
        XCTAssertTrue(notice.label.contains("2026-12-19"))
        XCTAssertTrue(app.staticTexts["sample-status"].exists)
        XCTAssertTrue(topic.exists)
        capture("Cached", in: app)
        app.buttons["search-toggle"].tap()
        let search = app.textFields["topic-search"]
        XCTAssertTrue(search.waitForExistence(timeout: 15))
        search.tap()
        search.typeText("December photo")
        let match = app.buttons["topic-reels-0"]
        XCTAssertTrue(match.waitForExistence(timeout: 15))
        XCTAssertFalse(topic.exists)
        match.tap()
        XCTAssertTrue(app.staticTexts["detail-title"].waitForExistence(timeout: 15))
        XCTAssertEqual(app.staticTexts["detail-title"].label, "December photo dump")
        app.buttons["close-detail"].tap()
        app.buttons["search-toggle"].tap()
        app.buttons["retry-board"].tap()
        waitForRecovery(in: app)
        XCTAssertTrue(topic.exists)
    }
}

// Fail one request, then forward the original date to the real Go API.
private final class RefreshServer {
    let listener: NWListener
    let queue = DispatchQueue(label: "relang.tests.refresh")
    private var requests = 0
    private var didFail = false

    init(endpoint: URL, failingDate: String?) throws {
        let parameters = NWParameters.tcp
        parameters.requiredLocalEndpoint = .hostPort(host: "127.0.0.1", port: .any)
        listener = try NWListener(using: parameters)
        listener.newConnectionHandler = { [weak self] connection in
            guard let self else { return }
            connection.start(queue: self.queue)
            connection.receive(minimumIncompleteLength: 1, maximumLength: 4096) { data, _, _, _ in
                guard let data, !data.isEmpty else {
                    connection.cancel()
                    return
                }
                self.requests += 1
                let parts = String(decoding: data, as: UTF8.self).split(separator: " ", maxSplits: 2)
                let target = parts.count > 1 ? URLComponents(string: String(parts[1])) : nil
                let date = target?.queryItems?.first { $0.name == "date" }
                var destination = endpoint
                if let date, endpoint.query == nil { destination.append(queryItems: [date]) }
                let fail = failingDate.map { !self.didFail && date?.value == $0 } ?? (self.requests == 2)
                if fail { self.didFail = true }
                print("Refresh test request \(self.requests) \(date?.value ?? "latest")")
                let status = fail
                    ? "503 Service Unavailable"
                    : "302 Found\r\nLocation: \(destination.absoluteString)"
                let response = "HTTP/1.1 \(status)\r\nConnection: close\r\nContent-Length: 0\r\n\r\n"
                connection.send(content: Data(response.utf8), completion: .contentProcessed { _ in
                    connection.cancel()
                })
            }
        }
    }
}
