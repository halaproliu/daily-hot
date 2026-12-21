import SwiftUI
import HotspotsCore

private enum Tab: String, CaseIterable {
    case today, history, saved

    var title: String {
        switch self {
        case .today: return "今日"
        case .history: return "历史"
        case .saved: return "收藏"
        }
    }

    var icon: String {
        switch self {
        case .today: return "square.grid.2x2"
        case .history: return "clock"
        case .saved: return "bookmark"
        }
    }
}

struct DashboardView: View {
    @ObservedObject var model: DashboardModel
    @Environment(\.scenePhase) private var scenePhase
    @State private var tab = Tab.today
    @State private var searchOpen = false
    @State private var detail: Entry?
    @FocusState private var searchFocused: Bool

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 13) {
                switch tab {
                case .today: today
                case .history: history
                case .saved: saved
                }
            }
            .padding(15)
            .frame(maxWidth: 620)
            .frame(maxWidth: .infinity, alignment: .center)
        }
        .id(tab)
        .refreshable {
            if tab == .today { await model.refresh() }
        }
        .background(RelColor.canvas)
        .scrollDismissesKeyboard(.interactively)
        .safeAreaInset(edge: .top, spacing: 0) { header }
        .safeAreaInset(edge: .bottom, spacing: 0) { navigation }
        .sheet(item: $detail) { entry in
            TopicDetail(entry: entry, model: model)
                .presentationDetents([.height(310), .large])
                .presentationDragIndicator(.visible)
        }
        .task(id: scenePhase == .active) {
            if scenePhase == .active { await model.refreshWhileActive() }
        }
    }

    private var header: some View {
        VStack(spacing: 9) {
            HStack(spacing: 8) {
                HStack(spacing: 7) {
                    WaveMark()
                        .padding(5)
                        .frame(width: 34, height: 34)
                        .background(RelColor.accent, in: RoundedRectangle(cornerRadius: 11))
                    Text("热浪").font(.headline)
                    Text("/ RELANG").font(.system(size: 9, weight: .bold, design: .monospaced))
                        .foregroundStyle(RelColor.soft)
                }
                .accessibilityElement(children: .combine)
                Spacer(minLength: 4)
                Button {
                    searchOpen.toggle()
                    searchFocused = searchOpen
                    if !searchOpen { model.query = "" }
                } label: {
                    Image(systemName: searchOpen ? "xmark" : "magnifyingglass")
                        .font(.system(size: 16, weight: .medium))
                        .foregroundStyle(RelColor.accent)
                        .frame(width: 36, height: 36)
                        .background(RelColor.lavender, in: RoundedRectangle(cornerRadius: 10))
                }
                .accessibilityLabel(searchOpen ? "关闭搜索" : "搜索热点")
                .accessibilityIdentifier("search-toggle")
                dateMenu
            }
            if searchOpen {
                HStack(spacing: 8) {
                    Image(systemName: "magnifyingglass").foregroundStyle(RelColor.soft)
                    TextField(tab == .history ? "搜索历史话题或平台" : "搜索热点…", text: $model.query)
                        .focused($searchFocused)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .submitLabel(.search)
                        .accessibilityIdentifier("topic-search")
                }
                .padding(10)
                .background(RelColor.canvas, in: RoundedRectangle(cornerRadius: 10))
            }
        }
        .foregroundStyle(RelColor.ink)
        .padding(.horizontal, 15)
        .padding(.vertical, 8)
        .frame(maxWidth: 620)
        .frame(maxWidth: .infinity)
        .background(.white)
        .overlay(alignment: .bottom) { Rectangle().fill(RelColor.line).frame(height: 1) }
    }

    private var dateMenu: some View {
        Menu {
            ForEach(model.dates, id: \.self) { date in
                Button(BeijingDate.label(date, includeWeekday: true)) { selectDate(date) }
            }
        } label: {
            HStack(spacing: 5) {
                Image(systemName: "calendar").foregroundStyle(RelColor.soft)
                Text(model.displayedDate.flatMap { $0.isEmpty ? nil : BeijingDate.label($0) } ?? "榜单日期")
                    .fontWeight(.semibold)
                Image(systemName: "chevron.down").font(.system(size: 9))
            }
            .font(.footnote)
            .padding(.horizontal, 9)
            .frame(height: 36)
            .overlay { RoundedRectangle(cornerRadius: 9).strokeBorder(RelColor.line) }
        }
        .disabled(model.dates.isEmpty)
        .accessibilityLabel("选择榜单日期")
        .accessibilityValue(model.displayedDate ?? "")
        .accessibilityIdentifier("board-date")
    }

    private var navigation: some View {
        HStack(spacing: 5) {
            ForEach(Tab.allCases, id: \.self) { item in
                Button {
                    if item == .today {
                        selectDate(nil)
                    } else {
                        tab = item
                        closeSearch()
                    }
                } label: {
                    VStack(spacing: 4) {
                        Image(systemName: item.icon).font(.system(size: 17, weight: .medium))
                        Text(item.title).font(.caption.weight(.semibold))
                    }
                    .frame(maxWidth: .infinity)
                    .frame(minHeight: 45)
                    .foregroundStyle(item == tab ? RelColor.accent : RelColor.soft)
                    .background(item == tab ? RelColor.lavender : .clear, in: RoundedRectangle(cornerRadius: 11))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("tab-\(item.rawValue)")
                .accessibilityAddTraits(item == tab ? .isSelected : [])
            }
        }
        .padding(.horizontal, 12)
        .padding(.top, 6)
        .padding(.bottom, 3)
        .frame(maxWidth: 620)
        .frame(maxWidth: .infinity)
        .background(.white)
        .overlay(alignment: .top) { Rectangle().fill(RelColor.line).frame(height: 1) }
    }

    private var retryButton: some View {
        Button("重试") { Task { await model.refresh() } }
            .disabled(model.isLoading)
            .accessibilityIdentifier("retry-board")
    }

    private func cacheNotice(date: String) -> some View {
        HStack(spacing: 8) {
            Image(systemName: "clock.arrow.circlepath")
            Text("刷新失败，显示 \(date) 的缓存")
                .accessibilityIdentifier("cached-board")
            Spacer(minLength: 0)
            retryButton.fontWeight(.semibold)
        }
        .font(.footnote)
        .foregroundStyle(RelColor.accent)
        .padding(.horizontal, 12)
        .frame(minHeight: 44)
        .background(RelColor.lavender, in: RoundedRectangle(cornerRadius: 11))
    }

    @ViewBuilder private var today: some View {
        if let message = model.error, model.board == nil {
            EmptyPanel(icon: "wifi.exclamationmark", title: message, message: nil) {
                retryButton.buttonStyle(.borderedProminent)
            }
        } else if let board = model.board {
            if model.error != nil { cacheNotice(date: board.date) }
            if model.query.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
                if !board.date.isEmpty { Hero(board: board) }
                platformPicker(board.platforms)
                let snapshots = board.snapshots.filter { model.platform == nil || $0.platform == model.platform?.id }
                HStack {
                    Text(model.platform.map { "\($0.name)榜单" } ?? "平台速览").font(.title3.bold())
                    Spacer(minLength: 5)
                    UpdateStatus(snapshots: snapshots, cached: model.error != nil)
                }
                rows(board.entries(platformID: model.platform?.id, overview: model.platform == nil),
                     emptyTitle: model.platform == nil ? "暂无榜单" : "该平台暂无榜单",
                     metric: model.platform?.metric)
            } else {
                Text("搜索结果").font(.title2.bold())
                rows(Entry.search(board.entries(), query: model.query), emptyTitle: "没有匹配的话题")
            }
        } else {
            ProgressView("正在加载榜单…").frame(maxWidth: .infinity).padding(.top, 36)
        }
    }

    private func platformPicker(_ platforms: [Platform]) -> some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 6) {
                platformChip("全部", platform: nil)
                ForEach(platforms) { platform in
                    platformChip(platform.short ?? platform.name, platform: platform)
                }
            }
        }
    }

    private func platformChip(_ title: String, platform: Platform?) -> some View {
        let active = model.platform?.id == platform?.id
        return Button {
            model.platform = platform
        } label: {
            Text(title)
                .font(.caption2.weight(.semibold))
                .padding(.horizontal, 7)
                .frame(minHeight: 36)
                .foregroundStyle(active ? .white : RelColor.soft)
                .background(active ? RelColor.accent : .white, in: RoundedRectangle(cornerRadius: 9))
                .overlay { RoundedRectangle(cornerRadius: 9).strokeBorder(active ? .clear : RelColor.line) }
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("platform-\(platform?.id ?? "all")")
        .accessibilityAddTraits(active ? .isSelected : [])
    }

    private var history: some View {
        VStack(alignment: .leading, spacing: 12) {
            let dates = model.dates
            if !model.query.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty && !dates.isEmpty {
                HistoryResultsView(search: model.makeHistorySearch(), query: model.query,
                                   openDate: selectDate, openTopic: { detail = $0 })
            } else if dates.isEmpty {
                EmptyPanel(icon: "calendar", title: "暂无历史榜单", message: nil)
            } else {
                Text("历史榜单").font(.title2.bold())
                VStack(spacing: 0) {
                    ForEach(dates, id: \.self) { date in
                        Button { selectDate(date) } label: {
                            HStack(spacing: 11) {
                                Image(systemName: "calendar").foregroundStyle(RelColor.accent)
                                    .frame(width: 36, height: 36)
                                    .background(RelColor.lavender, in: RoundedRectangle(cornerRadius: 9))
                                VStack(alignment: .leading, spacing: 3) {
                                    Text(BeijingDate.label(date, includeWeekday: true)).font(.subheadline.weight(.semibold))
                                    Text(date).font(.caption).foregroundStyle(RelColor.soft)
                                }
                                Spacer()
                                Image(systemName: "chevron.right").font(.caption).foregroundStyle(RelColor.soft)
                            }
                            .padding(12)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("history-\(date)")
                        if date != dates.last { Divider().padding(.leading, 12) }
                    }
                }
                .modifier(WhitePanel())
            }
        }
    }

    private var saved: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("我的收藏").font(.title2.bold())
            rows(Entry.search(model.saved, query: model.query),
                 emptyTitle: model.query.isEmpty ? "还没有收藏" : "没有匹配的话题")
        }
    }

    @ViewBuilder private func rows(_ entries: [Entry], emptyTitle: String, metric: String? = nil) -> some View {
        if entries.isEmpty {
            EmptyPanel(icon: tab == .saved ? "bookmark" : "list.bullet", title: emptyTitle,
                       message: tab == .saved && model.query.isEmpty ? "打开任一热点即可收藏。" : nil)
        } else {
            TopicList(entries: entries, metric: metric) { detail = $0 }
        }
    }

    private func selectDate(_ date: String?) {
        tab = .today
        closeSearch()
        Task { await model.selectDate(date) }
    }

    private func closeSearch() {
        searchOpen = false
        searchFocused = false
        model.query = ""
    }
}

private struct HistoryResultsView: View {
    @StateObject var search: HistorySearch
    let query: String
    let openDate: (String) -> Void
    let openTopic: (Entry) -> Void

    private struct PageRequest: Equatable {
        let index: Int
        let id = UUID()
    }

    @State private var page = PageRequest(index: 0)

    var body: some View {
        let groups = search.matches(for: query)
        let count = groups.reduce(0) { $0 + $1.entries.count }
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("历史搜索").font(.title2.bold())
                Spacer()
                if search.isLoading {
                    ProgressView().controlSize(.small).accessibilityLabel("正在查询历史榜单")
                } else {
                    Text("本页 \(groups.count) 天 · \(count) 条匹配")
                        .font(.caption).foregroundStyle(RelColor.soft)
                        .accessibilityIdentifier("history-match-count")
                }
            }
            if search.pageCount > 1 { pagination }
            if !search.unavailableDates.isEmpty { unavailableNotice }
            if !search.isLoading && groups.isEmpty && search.unavailableDates.count < search.pageDates.count {
                EmptyPanel(icon: "magnifyingglass", title: "本页已读取的榜单中没有匹配话题",
                           message: "试试其他关键词或平台名称。")
            }
            ForEach(groups) { group in
                VStack(spacing: 8) {
                    Button { openDate(group.date) } label: {
                        HStack(spacing: 6) {
                            Image(systemName: "calendar").foregroundStyle(RelColor.accent)
                            Text(group.date).fontWeight(.semibold).monospacedDigit()
                            Text(BeijingDate.weekday(group.date)).foregroundStyle(RelColor.soft)
                            Spacer()
                            Text("当天榜单").foregroundStyle(RelColor.accent)
                            Image(systemName: "chevron.right").font(.caption2).foregroundStyle(RelColor.accent)
                        }
                        .font(.footnote)
                        .frame(minHeight: 34)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("open-board-\(group.date)")
                    TopicList(entries: group.entries, history: true, open: openTopic)
                }
            }
        }
        .task(id: page) { await search.loadPage(page.index) }
    }

    private var pagination: some View {
        HStack {
            Button("较新") { page = PageRequest(index: search.pageIndex - 1) }
                .disabled(search.pageIndex == 0)
            Spacer()
            Text("第 \(search.pageIndex + 1) / \(search.pageCount) 页")
                .foregroundStyle(RelColor.soft).monospacedDigit()
            Spacer()
            Button("更早") { page = PageRequest(index: search.pageIndex + 1) }
                .disabled(search.pageIndex + 1 >= search.pageCount)
        }
        .font(.subheadline)
        .buttonStyle(.bordered)
        .tint(RelColor.accent)
    }

    private var unavailableNotice: some View {
        HStack(spacing: 10) {
            Image(systemName: "exclamationmark.circle")
            Text("未能读取 " + search.unavailableDates.joined(separator: "、"))
                .accessibilityIdentifier("history-unavailable")
            Spacer(minLength: 0)
            Button("重试") { page = PageRequest(index: search.pageIndex) }
                .fontWeight(.semibold)
                .fixedSize()
                .accessibilityIdentifier("retry-history")
        }
        .font(.footnote)
        .foregroundStyle(RelColor.accent)
        .padding(12)
        .background(RelColor.lavender, in: RoundedRectangle(cornerRadius: 11))
    }
}
