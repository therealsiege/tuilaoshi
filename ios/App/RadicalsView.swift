import SwiftUI
import TuiLaoShiCore

/// A radical family, as the engine's Radicals() reports it.
struct RadicalFamily: Decodable, Hashable, Sendable {
    struct Example: Decodable, Hashable, Sendable {
        struct Part: Decodable, Hashable, Sendable {
            let part: String
            let meaning: String
            let position: String
        }
        let char: String
        let pinyin: String?
        let english: String?
        /// The mnemonic story, where the game has one.
        let story: String?
        let parts: [Part]?
        /// Its character page, to open in Look up.
        let page: String?
    }
    let radical: String
    let name: String
    let chinese: String
    let strokes: Int
    let examples: [Example]
}

extension Engine {
    func radicals() async throws -> [RadicalFamily] {
        try await decode([RadicalFamily].self) { h, e in h.core.radicals(e) }
    }
}

/// 部首 Radical families, as on the Mac: each radical, what it means, and
/// the characters built from it, each with its pinyin, meaning and the
/// mnemonic tying its parts together.
struct RadicalsView: View {
    @Environment(Engine.self) private var engine
    @State private var families: [RadicalFamily] = []
    @State private var error: String?

    var body: some View {
        List(families, id: \.radical) { f in
            NavigationLink { RadicalFamilyView(family: f) } label: {
                HStack(spacing: 14) {
                    Text(f.radical).font(.system(size: 34)).frame(width: 48)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(f.name.capitalized).font(.headline)
                        Text("\(f.chinese) · \(f.strokes) strokes").font(.caption).foregroundStyle(.secondary)
                    }
                    Spacer()
                    Text(f.examples.map(\.char).joined()).font(.title3).foregroundStyle(.secondary)
                }
            }
            .accessibilityIdentifier("radical.\(f.radical)")
        }
        .overlay {
            if let error { ContentUnavailableView("No radicals", systemImage: "square.grid.3x3", description: Text(error)) }
        }
        .navigationTitle("部首 Radicals")
        .task {
            do { families = try await engine.radicals() } catch { self.error = error.localizedDescription }
        }
    }
}

/// One radical and its family.
struct RadicalFamilyView: View {
    let family: RadicalFamily

    var body: some View {
        List {
            Section {
                HStack(alignment: .center, spacing: 18) {
                    Text(family.radical).font(.system(size: 72)).foregroundStyle(Theme.cinnabar)
                    VStack(alignment: .leading, spacing: 4) {
                        Text(family.name.capitalized).font(Theme.heading(24))
                        Text(family.chinese).font(.title3)
                        Text("Strokes: \(family.strokes)").font(.footnote).foregroundStyle(.secondary)
                    }
                }
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("radical.detail")
            }
            Section("Characters built from \(family.radical)") {
                ForEach(family.examples, id: \.char) { e in
                    if let page = e.page {
                        NavigationLink(value: PageRef(path: page)) { example(e) }
                    } else {
                        example(e)
                    }
                }
            }
        }
        .navigationTitle("\(family.radical) \(family.name)")
        .navigationBarTitleDisplayMode(.inline)
    }

    private func example(_ e: RadicalFamily.Example) -> some View {
        HStack(alignment: .top, spacing: 14) {
            Text(e.char).font(.system(size: 40))
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    if let p = e.pinyin { Pinyin.coloured(p).font(.headline) }
                    if let en = e.english { Text(en).font(.subheadline) }
                }
                if let parts = e.parts, !parts.isEmpty {
                    Text(parts.map { "\($0.part) \($0.meaning)" }.joined(separator: " + "))
                        .font(.caption).foregroundStyle(Theme.slate)
                }
                if let story = e.story { Text(story).font(.footnote).foregroundStyle(.secondary) }
            }
            Spacer(minLength: 0)
            Button { Speaker.chinese(e.char) } label: { Image(systemName: "speaker.wave.2") }
                .buttonStyle(.borderless)
                .accessibilityLabel("Say \(e.char)")
        }
        .accessibilityIdentifier("radical.example")
    }
}
