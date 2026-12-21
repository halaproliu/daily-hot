import SwiftUI
import HotspotsCore

enum RelColor {
    static let canvas = Color(red: 0.969, green: 0.969, blue: 0.988)
    static let ink = Color(red: 0.114, green: 0.098, blue: 0.180)
    static let soft = Color(red: 0.388, green: 0.365, blue: 0.482)
    static let accent = Color(red: 0.384, green: 0.227, blue: 0.859)
    static let lavender = Color(red: 0.944, green: 0.920, blue: 0.998)
    static let line = Color(red: 0.917, green: 0.907, blue: 0.941)
    static let green = Color(red: 0.112, green: 0.420, blue: 0.284)
    static let red = Color(red: 0.707, green: 0.264, blue: 0.347)
}

struct WhitePanel: ViewModifier {
    func body(content: Content) -> some View {
        content.background(.white, in: RoundedRectangle(cornerRadius: 14))
            .overlay { RoundedRectangle(cornerRadius: 14).strokeBorder(RelColor.line) }
    }
}

struct WaveMark: View {
    var body: some View {
        Canvas { context, size in
            context.scaleBy(x: size.width / 24, y: size.height / 24)
            let stroke = StrokeStyle(lineWidth: 1.75, lineCap: .round)
            var wave = Path()
            wave.move(to: CGPoint(x: 2, y: 13))
            wave.addCurve(to: CGPoint(x: 9, y: 6), control1: CGPoint(x: 5.6, y: 13), control2: CGPoint(x: 5.4, y: 6))
            wave.addCurve(to: CGPoint(x: 16, y: 18), control1: CGPoint(x: 12.6, y: 6), control2: CGPoint(x: 12.4, y: 18))
            wave.addCurve(to: CGPoint(x: 22, y: 11), control1: CGPoint(x: 19.6, y: 18), control2: CGPoint(x: 19.4, y: 11))
            context.stroke(wave, with: .color(.white), style: stroke)
            var accents = Path()
            accents.move(to: CGPoint(x: 2, y: 18))
            accents.addCurve(to: CGPoint(x: 6.5, y: 14), control1: CGPoint(x: 4.1, y: 18), control2: CGPoint(x: 5.5, y: 16))
            accents.move(to: CGPoint(x: 17.5, y: 11))
            accents.addCurve(to: CGPoint(x: 22, y: 7), control1: CGPoint(x: 18.5, y: 9), control2: CGPoint(x: 19.9, y: 7))
            context.stroke(accents, with: .color(.white.opacity(0.48)), style: stroke)
        }
    }
}

struct Hero: View {
    let board: Board

    private var latest: Date? { board.snapshots.map(\.updatedAt).max() }

    var body: some View {
        VStack(alignment: .leading, spacing: 5) {
            HStack(spacing: 6) {
                Circle().fill(Color(red: 0.78, green: 0.67, blue: 0.99)).frame(width: 6, height: 6)
                Text("\(board.date.replacingOccurrences(of: "-", with: ".")) · \(BeijingDate.weekday(board.date))")
                    .font(.caption2.weight(.semibold))
                    .accessibilityIdentifier("hero-date")
            }
            .foregroundStyle(.white.opacity(0.86))
            Text(board.title()).font(.system(.largeTitle, design: .default, weight: .bold))
                .accessibilityIdentifier("hero-title")
            Text("六大平台的热榜与搜索趋势，一处速览。")
                .font(.caption).foregroundStyle(.white.opacity(0.85))
            HStack(spacing: 11) {
                stat(String(format: "%02d", board.snapshots.count), "平台")
                line
                stat(String(format: "%02d", board.snapshots.reduce(0) { $0 + $1.topics.count }), "热点条目")
                line
                stat(latest.map(BeijingDate.time) ?? "—", "榜单更新时间")
            }
            .padding(.top, 7)
        }
        .frame(maxWidth: .infinity, minHeight: 166, alignment: .leading)
        .padding(.horizontal, 16)
        .padding(.vertical, 5)
        .foregroundStyle(.white)
        .background {
            ZStack {
                LinearGradient(colors: [Color(red: 0.15, green: 0.09, blue: 0.28),
                                        Color(red: 0.31, green: 0.19, blue: 0.60)],
                               startPoint: .topLeading, endPoint: .bottomTrailing)
                HeroChart().accessibilityHidden(true)
            }
            .clipShape(RoundedRectangle(cornerRadius: 15))
        }
    }

    private var line: some View {
        Rectangle().fill(.white.opacity(0.25)).frame(width: 1, height: 34)
    }

    private func stat(_ value: String, _ label: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(value).font(.system(.title3, design: .default, weight: .bold)).monospacedDigit()
            Text(label).font(.caption2).foregroundStyle(.white.opacity(0.82))
        }
    }
}

private struct HeroChart: View {
    private let heights: [CGFloat] = [0.16, 0.22, 0.18, 0.31, 0.26, 0.39, 0.31, 0.46, 0.38, 0.54, 0.47, 0.64, 0.52, 0.73]

    var body: some View {
        Canvas { context, size in
            let width = size.width
            let height = size.height
            var right = context
            right.clip(to: Path(CGRect(x: width * 0.57, y: 0, width: width * 0.43, height: height)))
            for index in 0..<4 {
                let inset = CGFloat(index) * 18
                let bounds = CGRect(x: width * 0.61 + inset, y: -height * 0.35 + inset,
                                    width: width * 0.66 - inset * 2, height: height * 1.5 - inset * 2)
                if bounds.width > 0 && bounds.height > 0 {
                    right.stroke(Path(ellipseIn: bounds), with: .color(.white.opacity(0.15)), lineWidth: 1)
                }
            }
            let pitch = (width * 0.40) / CGFloat(heights.count)
            for (index, fraction) in heights.enumerated() {
                let x = width * 0.58 + CGFloat(index) * pitch
                let top = height * (1 - fraction)
                let bar = CGRect(x: x, y: top, width: max(1, pitch - 3), height: height - top)
                right.fill(Path(roundedRect: bar, cornerRadius: 2),
                           with: .linearGradient(Gradient(colors: [.white.opacity(0.34), .white.opacity(0.03)]),
                                                 startPoint: CGPoint(x: x, y: top), endPoint: CGPoint(x: x, y: height)))
            }
            right.fill(Path(ellipseIn: CGRect(x: width * 0.88, y: height * 0.25, width: 5, height: 5)),
                       with: .color(Color(red: 0.83, green: 0.72, blue: 1)))
        }
    }
}

struct UpdateStatus: View {
    let snapshots: [Snapshot]
    let cached: Bool
    var body: some View {
        if let latest = snapshots.map(\.updatedAt).max() {
            HStack(spacing: 4) {
                if !cached {
                    Circle().fill(RelColor.green).frame(width: 5, height: 5)
                    Text("\(BeijingDate.time(latest)) 已更新")
                }
                if snapshots.contains(where: \.sample) {
                    if !cached { Text("·") }
                    Text(snapshots.allSatisfy(\.sample) ? "示例数据" : "含示例数据")
                        .accessibilityIdentifier("sample-status")
                }
            }
            .font(.caption2)
            .foregroundStyle(RelColor.soft)
        }
    }
}

struct RowColumns: View {
    let metric: String
    var body: some View {
        HStack(spacing: 7) {
            Text("排名").frame(width: 27, alignment: .leading)
            Text("话题").frame(maxWidth: .infinity, alignment: .leading)
            Text(metric).frame(width: 56, alignment: .trailing)
            Text("升降").frame(width: 28)
        }
        .font(.caption2)
        .foregroundStyle(RelColor.soft)
        .padding(.vertical, 8)
        .accessibilityHidden(true)
    }
}

struct TopicList: View {
    let entries: [Entry]
    var metric: String? = nil
    var history = false
    let open: (Entry) -> Void

    var body: some View {
        LazyVStack(spacing: 0) {
            RowColumns(metric: metric ?? "平台指标")
            ForEach(entries) { entry in
                Divider()
                Button { open(entry) } label: {
                    TopicRow(entry: entry, showPlatform: metric == nil, showSample: history && entry.sample)
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier((history ? "history-\(entry.date)-" : "") + "topic-\(entry.platform.id)-\(entry.topic.id)")
            }
        }
        .padding(.horizontal, 11)
        .modifier(WhitePanel())
    }
}

private struct TopicRow: View {
    let entry: Entry
    let showPlatform: Bool
    let showSample: Bool

    var body: some View {
        HStack(spacing: 7) {
            Text(String(format: "%02d", entry.topic.rank))
                .font(.caption.weight(.semibold).monospacedDigit())
                .foregroundStyle(entry.topic.rank <= 3 ? RelColor.accent : RelColor.soft)
                .frame(width: 27, alignment: .leading)
            VStack(alignment: .leading, spacing: 4) {
                Text(entry.topic.title).font(.subheadline.weight(.semibold)).lineLimit(2)
                if showPlatform {
                    HStack(spacing: 5) {
                        Circle().fill(badgeColor).frame(width: 5, height: 5)
                        Text("\(entry.platform.name) · \(entry.platform.metric)")
                            .font(.caption2).foregroundStyle(RelColor.soft).lineLimit(1)
                        if showSample {
                            Text("示例").font(.caption2).foregroundStyle(RelColor.accent)
                        }
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            Text(entry.topic.value)
                .font(.caption.weight(.medium).monospacedDigit())
                .foregroundStyle(RelColor.soft)
                .lineLimit(1).minimumScaleFactor(0.65)
                .frame(width: 56, alignment: .trailing)
            Movement(change: entry.topic.change).frame(width: 28)
        }
        .frame(minHeight: 52)
        .contentShape(Rectangle())
        .foregroundStyle(RelColor.ink)
    }

    private var badgeColor: Color {
        switch entry.platform.id {
        case "google": return .blue
        case "xiaohongshu": return RelColor.red
        case "weibo": return .orange
        case "reels": return .purple
        default: return RelColor.ink
        }
    }
}

struct Movement: View {
    let change: Int
    var body: some View {
        Text(change == 0 ? "—" : "\(change > 0 ? "↑" : "↓")\(change.magnitude)")
            .font(.caption2.weight(.semibold).monospacedDigit())
            .lineLimit(1)
            .minimumScaleFactor(0.8)
            .foregroundStyle(tint)
            .padding(.horizontal, 4)
            .padding(.vertical, 3)
            .background(tint.opacity(0.10), in: RoundedRectangle(cornerRadius: 5))
            .accessibilityLabel(change == 0 ? "名次持平" : "名次\(change > 0 ? "上升" : "下降")\(change.magnitude)")
    }

    private var tint: Color { change == 0 ? RelColor.soft : change > 0 ? RelColor.green : RelColor.red }
}

struct EmptyPanel<Action: View>: View {
    let icon: String
    let title: String
    let message: String?
    let action: Action

    init(icon: String, title: String, message: String?, @ViewBuilder action: () -> Action) {
        self.icon = icon
        self.title = title
        self.message = message
        self.action = action()
    }

    var body: some View {
        VStack(spacing: 8) {
            Image(systemName: icon).font(.title2).foregroundStyle(RelColor.accent)
            Text(title).font(.subheadline.bold()).multilineTextAlignment(.center)
            if let message { Text(message).font(.caption).foregroundStyle(RelColor.soft) }
            action
        }
        .foregroundStyle(RelColor.ink)
        .padding(18)
        .frame(maxWidth: .infinity, minHeight: 138)
        .modifier(WhitePanel())
        .tint(RelColor.accent)
    }
}

extension EmptyPanel where Action == EmptyView {
    init(icon: String, title: String, message: String?) {
        self.init(icon: icon, title: title, message: message) { EmptyView() }
    }
}

struct TopicDetail: View {
    let entry: Entry
    @ObservedObject var model: DashboardModel
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 15) {
                HStack {
                    Image(systemName: platformIcon)
                        .foregroundStyle(RelColor.accent)
                        .frame(width: 36, height: 36)
                        .background(RelColor.lavender, in: RoundedRectangle(cornerRadius: 10))
                    Text(entry.platform.name).font(.subheadline.weight(.semibold))
                    Spacer()
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark").font(.caption.bold())
                            .frame(width: 34, height: 34)
                            .background(RelColor.lavender, in: RoundedRectangle(cornerRadius: 9))
                    }
                    .accessibilityLabel("关闭详情")
                    .accessibilityIdentifier("close-detail")
                }
                Text("\(BeijingDate.label(entry.date)) · \(BeijingDate.time(entry.updatedAt)) 更新")
                    .font(.caption).foregroundStyle(RelColor.soft)
                Text(entry.topic.title).font(.title2.bold()).accessibilityIdentifier("detail-title")
                HStack(spacing: 13) {
                    detailStat("榜单排名") { Text("#\(entry.topic.rank)").font(.headline) }
                    Divider()
                    detailStat(entry.platform.metric) { Text(entry.topic.value).font(.headline) }
                    Divider()
                    detailStat("名次变化") { Movement(change: entry.topic.change) }
                }
                .padding(12)
                .fixedSize(horizontal: false, vertical: true)
                .background(RelColor.canvas, in: RoundedRectangle(cornerRadius: 11))
                Button {
                    model.toggleSave(entry)
                } label: {
                    Label(model.isSaved(entry) ? "已收藏" : "收藏话题",
                          systemImage: model.isSaved(entry) ? "bookmark.fill" : "bookmark")
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(.white)
                        .frame(maxWidth: .infinity, minHeight: 32)
                }
                .buttonStyle(.borderedProminent)
                .accessibilityIdentifier("toggle-favorite")
                if entry.sample {
                    Text("示例数据 · \(entry.date)")
                        .font(.caption)
                        .foregroundStyle(RelColor.soft)
                        .frame(maxWidth: .infinity)
                }
            }
            .foregroundStyle(RelColor.ink)
            .padding(20)
        }
        .tint(RelColor.accent)
        .padding(.top, 5)
    }

    private var platformIcon: String {
        switch entry.platform.id {
        case "douyin", "tiktok": return "music.note"
        case "xiaohongshu": return "book.closed"
        case "weibo": return "bubble.left"
        case "reels": return "film"
        default: return "chart.line.uptrend.xyaxis"
        }
    }

    private func detailStat<Content: View>(_ label: String, @ViewBuilder content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 5) {
            Text(label).font(.caption2).foregroundStyle(RelColor.soft)
            content()
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
