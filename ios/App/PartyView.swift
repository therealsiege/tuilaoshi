import SwiftUI

/// Camp's rows to the party's bonds and the character forge.
struct PartyDoors: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            row("师徒情谊 Bonds", "Talk with the disciples, duel in idioms, read the scenes bonds open",
                symbol: "person.3", id: "door.party") { PartyView() }
            row("字炉 Character forge", "Build the characters you're learning from their parts",
                symbol: "flame", id: "door.forge") { ForgeView() }
        }
    }

    private func row(_ title: String, _ subtitle: String, symbol: String, id: String,
                     @ViewBuilder to: @escaping () -> some View) -> some View {
        NavigationLink(destination: to) {
            Label {
                VStack(alignment: .leading) {
                    Text(title).font(.headline)
                    Text(subtitle).font(.subheadline).foregroundStyle(.secondary)
                }
            } icon: {
                Image(systemName: symbol).foregroundStyle(Theme.ochre)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding()
            .background(.background.secondary, in: .rect(cornerRadius: 12))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(id)
    }
}

/// 师徒 The party and its bonds, by the Mac's rules: each disciple's bond
/// rank and what raises it, the assist upgraded at 信任, and the scenes
/// each rank opens. Bonds grow by talking in Chinese and by idiom duels,
/// both with Claude through the game's server.
struct PartyView: View {
    @Environment(Engine.self) private var engine
    @State private var party: Party?
    @State private var error: String?

    var body: some View {
        List {
            if let party {
                Section {
                    ForEach(party.members) { m in
                        NavigationLink { MemberView(name: m.name) } label: { row(m) }
                            .accessibilityIdentifier("party.\(m.name)")
                    }
                } footer: {
                    Text("Bonds grow by talking in Chinese (up to \(party.talkCap) points a day), by idiom duels, and when a companion's assist helps you win with fresh words.")
                }
            } else if let error {
                Text(error).foregroundStyle(Theme.cinnabar)
            } else {
                ProgressView()
            }
        }
        .navigationTitle("师徒 Party & Bonds")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        do { party = try await engine.party() } catch { self.error = error.localizedDescription }
    }

    private func row(_ m: Party.Member) -> some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text(m.name).font(.title3)
                Text(m.english).font(.caption).foregroundStyle(.secondary)
            }
            Spacer()
            if m.joined {
                VStack(alignment: .trailing, spacing: 2) {
                    Text(m.rank).font(.headline).foregroundStyle(Theme.jade)
                    Text("\(m.rankEnglish) · \(m.points) pts").font(.caption).foregroundStyle(.secondary)
                }
            } else {
                Text("joins at 第\(m.stage)难").font(.caption).foregroundStyle(.secondary)
            }
        }
    }
}

/// One disciple's bond: rank and progress, the assist and its upgrade, the
/// scenes, and the doors to talk and duel.
private struct MemberView: View {
    let name: String
    @Environment(Engine.self) private var engine
    @State private var member: Party.Member?
    @State private var reading: SceneRef?
    @State private var talking = false
    @State private var duelling = false
    @State private var error: String?

    struct SceneRef: Identifiable { let n: Int; var id: Int { n } }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let m = member { detail(m) } else if let error { Text(error).foregroundStyle(Theme.cinnabar) }
            }
            .padding()
        }
        .navigationTitle(name)
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
        .sheet(item: $reading) { ref in
            NavigationStack { BondSceneView(name: name, n: ref.n) }.environment(engine)
        }
        .fullScreenCover(isPresented: $talking, onDismiss: { Task { await load() } }) {
            NavigationStack { BondTalkView(name: name) }.environment(engine)
        }
        .fullScreenCover(isPresented: $duelling, onDismiss: { Task { await load() } }) {
            NavigationStack { IdiomDuelView(name: name) }.environment(engine)
        }
    }

    private func load() async {
        do { member = try await engine.party().members.first { $0.name == name } } catch { self.error = error.localizedDescription }
    }

    @ViewBuilder private func detail(_ m: Party.Member) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("\(m.name) \(m.english)").font(Theme.heading(26))
            Text("\(m.ability): \(m.abilityDesc)").font(.subheadline).foregroundStyle(.secondary)
        }
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text("Bond").font(.caption.bold()).foregroundStyle(Theme.ochre)
                Text(m.rank).font(.title2).foregroundStyle(Theme.jade).accessibilityIdentifier("member.rank")
                Text("\(m.rankEnglish) · \(m.points) points").font(.subheadline)
            }
            if let next = m.next, let more = m.toNext {
                ProgressView(value: Double(m.points), total: Double(m.points + more)).tint(Theme.jade)
                Text("\(more) more to \(next)").font(.caption).foregroundStyle(.secondary)
            }
            Text(m.upgraded == true ? "Upgraded assist: \(m.upgrade)" : "At \(m.upgradeAt): \(m.upgrade)")
                .font(.footnote).foregroundStyle(m.upgraded == true ? Theme.jade : .secondary)
        }
        if !m.joined {
            Text("\(m.name) joins the pilgrimage at tribulation \(m.stage).").font(.footnote).foregroundStyle(.secondary)
        }
        HStack {
            Button { talking = true } label: { Label("谈心 Talk", systemImage: "bubble.left.and.bubble.right") }
                .disabled(!m.talks)
                .accessibilityIdentifier("member.talk")
            Button { duelling = true } label: { Label("成语接龙 Duel", systemImage: "link") }
                .disabled(!m.duels)
                .accessibilityIdentifier("member.duel")
        }
        .buttonStyle(.borderedProminent)
        .tint(Theme.cinnabar)
        if let why = m.refusal { Text(why).font(.caption).foregroundStyle(.secondary) }
        VStack(alignment: .leading, spacing: 8) {
            Text("情节 Scenes").font(Theme.heading(20))
            ForEach(Array(m.scenes.enumerated()), id: \.offset) { i, s in
                Button { reading = SceneRef(n: i) } label: {
                    HStack {
                        Text("\(i + 1)").font(.headline.monospacedDigit()).foregroundStyle(Theme.ochre)
                        VStack(alignment: .leading) {
                            Text(s.open ? s.title ?? "" : "？？？").font(.body)
                            Text(s.open ? s.english ?? "" : "Opens at \(s.opensAt ?? "a later rank")").font(.caption).foregroundStyle(.secondary)
                        }
                        Spacer()
                        Image(systemName: s.open ? "book" : "lock").foregroundStyle(.secondary)
                    }
                    .padding(10)
                    .background(.background.secondary, in: .rect(cornerRadius: 10))
                }
                .buttonStyle(.plain)
                .disabled(!s.open)
                .accessibilityIdentifier("member.scene.\(i)")
            }
        }
    }
}

/// A bond scene, read word by word: pinyin over the characters (shown from
/// the start for early learners), a tap glosses a word, and the English.
private struct BondSceneView: View {
    let name: String
    let n: Int
    @Environment(Engine.self) private var engine
    @Environment(\.dismiss) private var dismiss
    @State private var scene: BondScene?
    @State private var pinyin: Bool?
    @State private var english: Bool?
    @State private var error: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if let scene {
                    Text(scene.englishTitle).font(.subheadline).foregroundStyle(.secondary)
                    ForEach(Array(scene.lines.enumerated()), id: \.offset) { _, l in
                        BondGlossedLine(tokens: l.tokens, pinyin: pinyin ?? engine.early)
                    }
                    if english ?? engine.early { Text(scene.english).font(.callout).foregroundStyle(.secondary) }
                } else if let error {
                    Text(error).foregroundStyle(Theme.cinnabar)
                } else {
                    ProgressView()
                }
            }
            .padding()
        }
        .navigationTitle(scene?.title ?? "")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarLeading) { Button("Close") { dismiss() } }
            ToolbarItemGroup(placement: .topBarTrailing) {
                Toggle("拼音", isOn: Binding(get: { pinyin ?? engine.early }, set: { pinyin = $0 })).toggleStyle(.button)
                Toggle("English", isOn: Binding(get: { english ?? engine.early }, set: { english = $0 })).toggleStyle(.button)
            }
        }
        .task {
            do { scene = try await engine.bondScene(name, n) } catch { self.error = error.localizedDescription }
        }
    }
}

/// A line of glossed words, pinyin over each character group; a tap on a
/// word shows its pinyin and English under the line.
struct BondGlossedLine: View {
    let tokens: [Reading.Token]
    var pinyin = true
    var size: CGFloat = 22
    @State private var tapped: Reading.Token?

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            FlowLayout(spacing: 2, lineSpacing: 6) {
                ForEach(Array(tokens.enumerated()), id: \.offset) { _, tok in
                    VStack(spacing: 0) {
                        if pinyin {
                            Group { if let p = tok.pinyin { Pinyin.coloured(p) } else { Text(" ") } }.font(.caption2)
                        }
                        Text(tok.text).font(.system(size: size))
                            .background(tapped == tok ? Theme.ochre.opacity(0.35) : .clear, in: .rect(cornerRadius: 4))
                    }
                    .onTapGesture { if tok.english != nil { tapped = tapped == tok ? nil : tok } }
                }
            }
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(tokens.map(\.text).joined())
            if let t = tapped, let en = t.english {
                (Text(t.text + "  ") + Pinyin.coloured(t.pinyin ?? "") + Text("  " + en)).font(.footnote)
            }
        }
    }
}
