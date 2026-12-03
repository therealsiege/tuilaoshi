import SwiftUI

/// The achievements, as the engine's Achievements() lists them.
struct Achievements: Decodable, Equatable, Sendable {
    struct Item: Decodable, Equatable, Hashable, Sendable {
        let name: String
        let chinese: String
        let desc: String
        let earned: Bool
        let hidden: Bool?
    }
    struct Group: Decodable, Equatable, Sendable {
        let category: String
        let label: String
        let earned: Int
        let items: [Item]
    }
    let earned: Int
    let total: Int
    let groups: [Group]
}

extension Engine {
    /// Every achievement by category, earned first, secrets masked.
    func achievements() async throws -> Achievements { try await decode(Achievements.self) { h, e in h.core.achievements(e) } }

    /// The achievements earned since the last look, each given once.
    func newAchievements() async throws -> [Achievements.Item] {
        try await decode([Achievements.Item].self) { h, e in h.core.newAchievements(e) }
    }
}

/// Achievements just earned, shown at camp until dismissed.
struct NewAchievementsPanel: View {
    let items: [Achievements.Item]
    let dismiss: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Label("成就 Achievement earned", systemImage: "seal.fill").font(.headline).foregroundStyle(Theme.jade)
                Spacer()
                Button("Dismiss", action: dismiss).font(.subheadline).accessibilityIdentifier("achievements.dismiss")
            }
            ForEach(items, id: \.self) { a in
                VStack(alignment: .leading, spacing: 2) {
                    Text("\(a.chinese) · \(a.name)").font(.body.weight(.semibold))
                    Text(a.desc).font(.caption).foregroundStyle(.secondary)
                }
            }
        }
        .padding()
        .background(Theme.jade.opacity(0.12), in: .rect(cornerRadius: 12))
        .accessibilityIdentifier("achievements.new")
    }
}

/// 成就 The achievements, as on the Mac's journey screen: by category,
/// earned ones first, a hidden one shown as ??? until it is earned.
struct AchievementsScreen: View {
    @Environment(Engine.self) private var engine
    @State private var list: Achievements?
    @State private var error: String?

    var body: some View {
        List {
            if let list {
                Text("\(list.earned) of \(list.total) earned").font(.headline).accessibilityIdentifier("achievements.count")
                ForEach(list.groups, id: \.category) { g in
                    Section("\(g.label) · \(g.earned)/\(g.items.count)") {
                        ForEach(g.items, id: \.self) { a in row(a) }
                    }
                }
            } else if let error {
                Text(error).foregroundStyle(Theme.cinnabar)
            } else {
                ProgressView()
            }
        }
        .navigationTitle("成就 Achievements")
        .task {
            do { list = try await engine.achievements() } catch { self.error = error.localizedDescription }
        }
    }

    private func row(_ a: Achievements.Item) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Image(systemName: a.earned ? "checkmark.seal.fill" : a.hidden == true ? "questionmark.circle" : "circle")
                .foregroundStyle(a.earned ? Theme.jade : .secondary)
            VStack(alignment: .leading, spacing: 2) {
                Text("\(a.chinese) · \(a.name)").foregroundStyle(a.earned ? .primary : .secondary)
                Text(a.desc).font(.caption).foregroundStyle(.secondary)
            }
        }
    }
}
