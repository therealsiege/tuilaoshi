import SwiftUI
import UIKit

/// The journey log, as the engine's JourneyLog() reports it (mobile/journeylog.go).
struct JourneyLog: Decodable, Equatable, Sendable {
    struct Demon: Decodable, Equatable, Sendable, Identifiable, Hashable {
        let name: String
        let pinyin: String?
        let english: String
        let title: String
        let titlePinyin: String?
        let titleEnglish: String
        let origin: String
        let powers: String
        let weakness: String
        let chapter: String
        let portrait: String?
        let defeated: Bool
        var id: String { name }
    }
    struct Passage: Decodable, Equatable, Sendable {
        let tribulation: Int
        let unlocked: Bool
        let title: String?
        let chinese: String?
        let passage: String?
        let pinyin: String?
        let english: String?
    }
    let tribulation: Int
    let demons: [Demon]
    let defeated: Int
    let lore: [Passage]
    let unlocked: Int
}

extension Engine {
    func journeyLog() async throws -> JourneyLog { try await decode(JourneyLog.self) { h, e in h.core.journeyLog(e) } }
}

/// 西游记: the journey's log, as the Mac's journey screen keeps it: the
/// bestiary of the demons of the pilgrimage, each marked once vanquished,
/// and the story passages the tribulations met have unlocked.
struct JourneyLogView: View {
    @Environment(Engine.self) private var engine
    @State private var log: JourneyLog?
    @State private var tab = 0
    @State private var failed: String?

    var body: some View {
        List {
            Section {
                Picker("Log", selection: $tab) {
                    Text("妖怪图鉴 Bestiary").tag(0)
                    Text("西游故事 Lore").tag(1)
                }
                .pickerStyle(.segmented)
                .accessibilityIdentifier("log.tab")
                if let log {
                    Text(tab == 0 ? "\(log.defeated) of \(log.demons.count) demons vanquished · tribulation \(log.tribulation)"
                                  : "\(log.unlocked)/\(log.lore.count) passages unlocked")
                        .font(.footnote).foregroundStyle(.secondary)
                }
                if let failed { Text(failed).font(.footnote).foregroundStyle(Theme.cinnabar) }
            }
            if let log {
                if tab == 0 {
                    ForEach(log.demons) { d in
                        NavigationLink(value: d) { row(d) }.accessibilityIdentifier("log.demon.\(d.name)")
                    }
                } else {
                    ForEach(Array(log.lore.enumerated()), id: \.offset) { _, p in passage(p) }
                }
            } else if failed == nil {
                ProgressView()
            }
        }
        .navigationTitle("西游记 Journey log")
        .navigationBarTitleDisplayMode(.inline)
        .navigationDestination(for: JourneyLog.Demon.self) { DemonView(demon: $0) }
        .task {
            do { log = try await engine.journeyLog() } catch { failed = "Couldn't open the log: \(error.localizedDescription)" }
        }
    }

    private func row(_ d: JourneyLog.Demon) -> some View {
        HStack(spacing: 12) {
            Portrait(name: d.portrait, size: 52).saturation(d.defeated ? 1 : 0.15)
            Glossed(chinese: d.name, pinyin: d.pinyin, english: d.english)
            Spacer()
            if d.defeated {
                Image(systemName: "checkmark.seal.fill").foregroundStyle(Theme.jade).accessibilityLabel("Vanquished")
            }
        }
    }

    @ViewBuilder private func passage(_ p: JourneyLog.Passage) -> some View {
        if p.unlocked {
            VStack(alignment: .leading, spacing: 8) {
                HStack(alignment: .firstTextBaseline) {
                    Text(p.chinese ?? "").font(Theme.heading(20))
                    Text(p.title ?? "").font(.subheadline)
                    Spacer()
                    Button { Speaker.chinese(p.passage ?? "") } label: { Image(systemName: "speaker.wave.2") }
                        .buttonStyle(.borderless).accessibilityLabel("Read the passage aloud")
                }
                Text("Tribulation \(p.tribulation)").font(.caption).foregroundStyle(.secondary)
                ChineseText(text: p.passage ?? "", size: 19)
                Text(p.english ?? "").font(.callout).foregroundStyle(.secondary)
            }
            .padding(.vertical, 4)
        } else {
            Text("？？？ Reach tribulation \(p.tribulation) to unlock").foregroundStyle(.secondary)
        }
    }
}

/// A portrait from the asset catalogue, or a blank seal where there is none.
struct Portrait: View {
    let name: String?
    var size: CGFloat

    var body: some View {
        Group {
            if let name, let img = UIImage(named: name) {
                Image(uiImage: img).resizable().scaledToFill()
            } else {
                Image(systemName: "questionmark").foregroundStyle(.secondary)
            }
        }
        .frame(width: size, height: size)
        .clipShape(.rect(cornerRadius: size / 8))
    }
}

/// One demon of the bestiary: its portrait, title, origin, powers, and how
/// it was beaten.
struct DemonView: View {
    let demon: JourneyLog.Demon

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if let p = demon.portrait, let img = UIImage(named: p) {
                    Image(uiImage: img).resizable().scaledToFit().clipShape(.rect(cornerRadius: 16))
                        .saturation(demon.defeated ? 1 : 0.3)
                        .accessibilityLabel("Portrait of \(demon.english)")
                        .accessibilityIdentifier("demon.portrait")
                }
                HStack(alignment: .top) {
                    Glossed(chinese: demon.name, pinyin: demon.pinyin, english: demon.english, size: 30)
                    Spacer()
                    Label(demon.defeated ? "Vanquished" : "Not yet beaten", systemImage: demon.defeated ? "checkmark.seal.fill" : "seal")
                        .font(.footnote).foregroundStyle(demon.defeated ? Theme.jade : .secondary)
                }
                Glossed(chinese: demon.title, pinyin: demon.titlePinyin, english: demon.titleEnglish, size: 20)
                fact("来历 Origin", demon.origin)
                fact("神通 Powers", demon.powers)
                fact("弱点 Weakness", demon.weakness)
                fact("回目 Chapter", demon.chapter)
            }
            .padding()
        }
        .navigationTitle(demon.name)
        .navigationBarTitleDisplayMode(.inline)
    }

    private func fact(_ label: String, _ text: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(label).font(.caption.bold()).foregroundStyle(Theme.ochre)
            Text(text).font(.body)
        }
    }
}
