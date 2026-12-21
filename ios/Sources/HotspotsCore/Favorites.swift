import Foundation

public struct Favorites {
    private let storage: UserDefaults
    private let key = "relang.favorites.v1"

    public init(storage: UserDefaults = .standard) {
        self.storage = storage
    }

    public func load() -> [Entry] {
        guard let data = storage.data(forKey: key) else { return [] }
        return (try? JSONDecoder().decode([Entry].self, from: data)) ?? []
    }

    public func toggle(_ entry: Entry) -> [Entry] {
        var entries = load()
        if let index = entries.firstIndex(where: { $0.id == entry.id }) {
            entries.remove(at: index)
        } else {
            entries.insert(entry, at: 0)
        }
        if let data = try? JSONEncoder().encode(entries) {
            storage.set(data, forKey: key)
        }
        return entries
    }
}
