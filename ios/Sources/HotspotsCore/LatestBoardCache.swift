import Foundation

public actor LatestBoardCache {
    private struct Record: Codable {
        let service: URL
        let board: Board
    }

    private let service: URL
    private let file: URL

    public init(service: URL, file: URL = URL.cachesDirectory.appendingPathComponent("relang-latest-v1.json")) {
        self.service = service
        self.file = file
    }

    func store(_ board: Board) {
        guard service.user == nil, service.password == nil, service.query == nil, service.fragment == nil else { return }
        let record = Record(service: service, board: board)
        // A cache write failure must not prevent displaying the live response.
        try? JSONEncoder().encode(record).write(to: file, options: .atomic)
    }

    func load(date: String?) -> Board? {
        guard let data = try? Data(contentsOf: file),
              let record = try? JSONDecoder().decode(Record.self, from: data),
              record.service == service else { return nil }
        let board = record.board
        guard !board.date.isEmpty, !board.snapshots.isEmpty,
              date == nil || date == board.date,
              board.snapshots.allSatisfy({ $0.date == board.date }) else { return nil }
        return board
    }
}
