import SwiftUI
import UIKit

/// The White Bone Demon's three disguises, as the engine reports them
/// (mobile/baigu.go).
struct Baigu: Decodable, Equatable, Sendable {
    struct Disguise: Decodable, Equatable, Sendable { let name: String; let english: String; let skill: String; let seen: Bool? }
    struct Choice: Decodable, Equatable, Sendable { let chinese: String; let english: String; let right: Bool?; let picked: Bool? }

    let disguises: [Disguise]
    let now: Int
    let phase: String // ask, right, wrong or won
    let skill: String // reading, listening or writing
    let text: String
    let tokens: [Reading.Token]
    let english: String?
    let question: String
    let questionEnglish: String
    let choices: [Choice]
    let early: Bool?
    let angry: String?
    let angryEnglish: String?
    let morale: Int?
    let won: String?
    let wonEnglish: String?
    let misses: Int

    var answered: Bool { phase != "ask" }
}

/// 三打白骨精: the White Bone Demon's tribulation, by the Mac's rules. She
/// comes three times, and each disguise is seen through by a skill: reading
/// what the village girl says of her basket, listening to the old woman's
/// story (read instead when voices are off), and saying what gives the old
/// man away, chosen from three sentences as on a Mac without a Claude key.
/// A wrong unmasking angers the master and tells that disguise again.
/// Early learners see the passage's pinyin and the choices' English from
/// the start; others tap 拼音 for the pinyin.
struct BaiguPanel: View {
    let baigu: Baigu
    let choose: (Int) -> Void
    let next: () -> Void
    @State private var pinyin: Bool?
    @State private var spokenFor = ""

    private var disguise: Baigu.Disguise { baigu.disguises[baigu.now] }
    private var hidden: Bool { baigu.skill == "listening" && SoundSettings.voices && !baigu.answered }
    private var showPinyin: Bool { pinyin ?? (baigu.early == true) }

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            strip
            if baigu.phase == "won" {
                won
            } else {
                passage
                VStack(alignment: .leading, spacing: 2) {
                    Text(baigu.question).font(.title3.weight(.semibold)).accessibilityIdentifier("baigu.question")
                    Text(baigu.questionEnglish).font(.subheadline).foregroundStyle(.secondary)
                }
                choices
                verdict
            }
        }
        .padding(12)
        .background(Theme.slate.opacity(0.08), in: .rect(cornerRadius: 14))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("baigu")
        .onAppear(perform: speak)
        .onChange(of: baigu.text) { speak() }
    }

    /// The old woman tells her story aloud, once a round.
    private func speak() {
        guard hidden, spokenFor != baigu.text else { return }
        spokenFor = baigu.text
        Speaker.chinese(baigu.text)
    }

    /// The three disguises, the one faced marked, and the skill it tests.
    private var strip: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("三打白骨精 The White Bone Demon, three times").font(Theme.heading(18))
            HStack(spacing: 6) {
                ForEach(Array(baigu.disguises.enumerated()), id: \.offset) { i, d in
                    let now = i == baigu.now && baigu.phase != "won"
                    Text((d.seen == true ? "✓ " : "") + d.name)
                        .font(.caption.bold())
                        .padding(.horizontal, 8).padding(.vertical, 4)
                        .foregroundStyle(now ? .white : .secondary)
                        .background(now ? Theme.cinnabar : Theme.slate.opacity(0.15), in: .capsule)
                }
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("baigu.disguises")
            if baigu.phase != "won" {
                Text("\(disguise.name) \(disguise.english) · \(skillLine)").font(.caption).foregroundStyle(.secondary)
                    .accessibilityIdentifier("baigu.disguise")
            }
        }
    }

    private var skillLine: String {
        switch baigu.skill {
        case "reading": "read what she says"
        case "listening": "listen to her story"
        default: "say what gives him away"
        }
    }

    @ViewBuilder private var passage: some View {
        if hidden {
            HStack {
                Text("\(disguise.name) tells her story aloud. Listen: her words show once you answer.")
                    .font(.subheadline).foregroundStyle(.secondary)
                Spacer()
                Button { Speaker.chinese(baigu.text) } label: { Label("Again", systemImage: "speaker.wave.2") }
                    .buttonStyle(.bordered)
                    .accessibilityIdentifier("baigu.hear")
            }
        } else {
            VStack(alignment: .leading, spacing: 6) {
                if baigu.skill == "listening", !baigu.answered {
                    Text("No voice to hear her by: read her story instead.").font(.caption).foregroundStyle(.secondary)
                }
                HStack {
                    Spacer()
                    Toggle("拼音", isOn: Binding(get: { showPinyin }, set: { pinyin = $0 }))
                        .toggleStyle(.button).font(.caption)
                        .accessibilityIdentifier("baigu.pinyin")
                }
                FlowLayout(spacing: 2, lineSpacing: 6) {
                    ForEach(Array(baigu.tokens.enumerated()), id: \.offset) { _, tok in
                        VStack(spacing: 0) {
                            if showPinyin {
                                Group {
                                    if let p = tok.pinyin { Pinyin.coloured(p) } else { Text(" ") }
                                }
                                .font(.caption2)
                            }
                            Text(tok.text).font(.system(size: 22))
                        }
                    }
                }
                .accessibilityElement(children: .ignore)
                .accessibilityLabel(baigu.text)
                .accessibilityIdentifier("baigu.passage")
                if let en = baigu.english { Text(en).font(.callout).foregroundStyle(.secondary) }
            }
        }
    }

    private var choices: some View {
        ForEach(Array(baigu.choices.enumerated()), id: \.offset) { i, c in
            Button { choose(i) } label: {
                VStack(spacing: 2) {
                    Text(c.chinese).font(.title3)
                    if !c.english.isEmpty { Text(c.english).font(.caption).foregroundStyle(.secondary) }
                }
                .frame(maxWidth: .infinity, minHeight: 36)
            }
            .buttonStyle(.bordered)
            .tint(c.right == true ? Theme.jade : c.picked == true ? Theme.cinnabar : Theme.slate)
            .disabled(baigu.answered)
            .accessibilityIdentifier("baigu.choice.\(i)")
        }
    }

    @ViewBuilder private var verdict: some View {
        if baigu.answered {
            VStack(alignment: .leading, spacing: 6) {
                if baigu.phase == "right" {
                    Text("对！ Wukong sees through \(disguise.name) \(disguise.english)!").font(.headline).foregroundStyle(Theme.jade)
                } else {
                    if let a = baigu.angry { Text(a).font(.body) }
                    if let a = baigu.angryEnglish { Text(a).font(.caption).foregroundStyle(.secondary) }
                    Text("The party's morale −\(baigu.morale ?? 0). \(disguise.name) comes again.").font(.subheadline).foregroundStyle(Theme.cinnabar)
                }
                Button(action: next) {
                    Text(baigu.phase == "wrong" ? "Face her again" : baigu.now == baigu.disguises.count - 1 ? "Strike the last time" : "On to her next disguise")
                        .frame(maxWidth: .infinity, minHeight: 36)
                }
                .buttonStyle(.borderedProminent).tint(baigu.phase == "wrong" ? Theme.slate : Theme.cinnabar)
                .accessibilityIdentifier("baigu.next")
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("baigu.verdict")
        }
    }

    private var won: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("胜利！ Victory").font(Theme.heading(24)).foregroundStyle(Theme.jade)
            if let w = baigu.won { Text(w) }
            if let w = baigu.wonEnglish { Text(w).font(.caption).foregroundStyle(.secondary) }
        }
    }
}

/// The fights at camp, as the engine's CampFights() reports them.
struct CampFights: Decodable, Equatable, Sendable {
    struct Foe: Decodable, Equatable, Sendable {
        let name: String
        let english: String
        let portrait: String?
        let awake: Bool
        let says: String
        let first: Bool?
    }
    let inner: Foe
    let nightmare: Foe?
}

extension Engine {
    /// What can be fought at camp: the Inner Demon and a nightmare.
    func campFights() async throws -> CampFights {
        try await decode(CampFights.self) { h, e in h.core.campFights(e) }
    }
}

/// Camp's fights: the week's Inner Demon, once awake, and a beaten boss
/// back in a nightmare. Each is fought full screen, as on the road.
struct CampFightsPanel: View {
    @Environment(Engine.self) private var engine
    @State private var fights: CampFights?
    @State private var failed: String?
    @State private var fighting: BattleStart?
    @State private var opened = false

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            if let fights {
                VStack(alignment: .leading, spacing: 10) {
                    Text("营中之战 Fights at camp").font(Theme.heading(20))
                    foe("心魔", fights.inner, start: .innerDemon, id: "camp.inner")
                    if let n = fights.nightmare { foe("梦魇", n, start: .nightmare, id: "camp.nightmare") }
                }
            }
            if let failed { LoadNote(what: "Fights at camp", message: failed) { await load() } }
        }
        .task(id: engine.status) {
            await load()
            // UI tests open the tribulation straight from camp.
            if case .ready = engine.status, !opened, ProcessInfo.processInfo.arguments.contains("-open-tribulation") {
                opened = true
                fighting = .stage
            }
        }
        .fullScreenCover(item: $fighting) { start in
            BattleView(start: start) {
                fighting = nil
                await engine.refresh()
                await load()
            }
            .environment(engine)
        }
    }

    /// A failed refresh keeps the panel as it was, and says why.
    private func load() async {
        guard case .ready = engine.status else { return }
        do {
            fights = try await engine.campFights()
            failed = nil
        } catch {
            failed = error.localizedDescription
        }
    }

    private func foe(_ label: String, _ f: CampFights.Foe, start: BattleStart, id: String) -> some View {
        Button { fighting = start } label: {
            HStack(spacing: 12) {
                if let p = f.portrait, let img = UIImage(named: p) {
                    Image(uiImage: img).resizable().scaledToFill().frame(width: 48, height: 48).clipShape(.rect(cornerRadius: 8))
                }
                VStack(alignment: .leading, spacing: 2) {
                    Text("\(label) \(f.name) \(f.english)").font(.headline)
                    Text(f.says + (f.first == true ? " Its first win pays an ingot." : "")).font(.caption).foregroundStyle(.secondary)
                }
                Spacer(minLength: 0)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(12)
            .background(.background.secondary, in: .rect(cornerRadius: 12))
        }
        .buttonStyle(.plain)
        .disabled(!f.awake)
        .accessibilityIdentifier(id)
    }
}
