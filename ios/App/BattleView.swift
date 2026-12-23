import PencilKit
import SpriteKit
import SwiftUI
import UIKit

/// A road battle, by the Mac's rules: the foe (BattleScene) and its HP, the
/// pilgrim's, the question answered by how well the word is known (picked
/// from four while learning, its pinyin typed once known, the character
/// written against a boss: typed for now, handwriting comes later), the
/// party's abilities and the combo. A boss shows its two phases, its words
/// and then a sentence laid in tiles as the finishing blow. The end opens
/// a sheet that goes on to a stage's next foe or back to the road.
struct BattleView: View {
    let start: BattleStart
    /// Called once the battle has started.
    var began: () -> Void = {}
    /// Back to the road, which reloads, and camp.
    let done: () async -> Void
    @Environment(Engine.self) private var engine
    @Environment(\.dynamicTypeSize) private var typeSize
    @State private var battle: Battle?
    @State private var typed = ""
    @State private var drawing = PKDrawing() // a boss's character, written by hand
    @State private var typeInstead = false
    @State private var reading = false
    @State private var strike: Task<Void, Never>? // the reading under way, dropped on leaving
    @State private var error: String?
    @State private var turns = 0 // answers given, for the haptics
    @State private var busy = false
    @State private var leaving = false
    @State private var unsaved: String?
    @State private var clip: URL?
    @State private var shownEntrance = false
    @State private var secondsLeft = 0
    @State private var scene = BattleScene(size: CGSize(width: 360, height: 200))
    @FocusState private var typing: Bool

    var body: some View {
        NavigationStack {
            Group {
                if let battle {
                    ScrollView {
                        VStack(spacing: 14) {
                            header(battle)
                            if let bg = battle.baigu {
                                foe(battle, hp: false)
                                BaiguPanel(baigu: bg, choose: { i in Task { await move(.unmask(i)) } }, next: { Task { await move(.onward) } })
                            } else {
                                foe(battle)
                                if let phases = battle.phases { PhaseStrip(phases: phases, now: battle.phase ?? "") }
                                HPBar(label: battle.player.name, hp: battle.player.hp, maxHP: battle.player.maxHP, tint: Theme.jade, id: "battle.player.hp")
                                if let last = battle.last { TurnBanner(turn: last) }
                                if let q = battle.question, battle.result == nil { question(q, battle) }
                                party(battle)
                            }
                            if let error { Text(error).font(.footnote).foregroundStyle(Theme.cinnabar) }
                        }
                        .padding()
                    }
                } else if let error {
                    ContentUnavailableView("The battle didn't start", systemImage: "flame", description: Text(error))
                } else {
                    ProgressView("A foe approaches…")
                }
            }
            .navigationTitle(title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(battle?.result == nil && battle != nil ? "Flee" : "Close") { Task { await leave() } }
                        .accessibilityIdentifier("battle.flee")
                }
            }
        }
        .task { await begin() }
        .sheet(item: Binding(get: { battle?.result.map { ResultItem(result: $0) } }, set: { _ in })) { item in
            ResultSheet(result: item.result, stage: battle?.stage, foe: battle?.foe.name ?? "",
                        backTo: start.atCamp ? "camp" : start.inTown ? "town" : "the road", next: { Task { await move(.nextFoe) } }, back: { Task { await leave() } })
                .interactiveDismissDisabled()
        }
        .fullScreenCover(item: Binding(get: { clip.map { Clip(url: $0) } }, set: { if $0 == nil { clip = nil } })) { c in
            CutScenePlayer(url: c.url) { clip = nil }
        }
        .alert("The battle wasn't saved", isPresented: Binding(get: { unsaved != nil }, set: { if !$0 { unsaved = nil } })) {
            Button("Try again") { Task { await leave() } }
            // The engine keeps the answers, and saves them when the next battle starts.
            Button("Leave", role: .cancel) { Task { await done() } }
        } message: {
            Text(unsaved ?? "")
        }
        .sensoryFeedback(trigger: turns) { _, _ in
            guard let right = battle?.baigu.map({ $0.phase == "right" }) ?? battle?.last?.correct else { return nil }
            return right ? .impact(weight: .light, intensity: 0.6) : .impact(flexibility: .soft, intensity: 0.5)
        }
        .sensoryFeedback(trigger: battle?.result?.won) { _, won in won == true ? .success : nil }
        .onReceive(Timer.publish(every: 1, on: .main, in: .common).autoconnect()) { _ in tick() }
    }

    private var title: String {
        switch start {
        case .stage: "渡劫 Tribulation"
        case .encounter: "遭遇 Encounter"
        case .unmasked: "火眼金睛 Unmasked"
        case .innerDemon: "心魔 The Inner Demon"
        case .nightmare: "梦魇 Nightmare"
        }
    }

    // MARK: Moves

    private func begin() async {
        do {
            let b = try await engine.startBattle(start)
            began()
            show(b)
        } catch {
            self.error = error.localizedDescription
        }
    }

    private func move(_ m: BattleMove) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            let before = battle?.last
            let b = try await engine.battle(m)
            error = nil
            if case .unmask = m, let bg = b.baigu {
                turns += 1
                (bg.phase == "right" ? Cue.right : Cue.wrong).play()
                scene.strike(correct: bg.phase == "right", damage: nil)
            } else if m.answers || (m.lays && (b.last != before || b.result != nil)), let last = b.last {
                turns += 1
                (last.correct ? Cue.right : Cue.wrong).play()
                scene.strike(correct: last.correct, damage: last.damage)
            }
            if let r = b.result, battle?.result == nil {
                (r.won ? Cue.victory : Cue.defeat).play()
                scene.end(won: r.won)
            } else if b.baigu?.phase == "won", battle?.baigu?.phase != "won" {
                Cue.victory.play() // the White Bone Demon seen through
                scene.end(won: true)
            }
            show(b)
        } catch {
            self.error = error.localizedDescription
        }
    }

    /// Shows the battle, readying the answer box and the timer, and a
    /// boss's cut scenes before and after.
    private func show(_ b: Battle) {
        let fresh = b.asksAnew(after: battle)
        battle = b
        if fresh {
            typed = ""
            drawing = PKDrawing()
            secondsLeft = b.question?.seconds ?? 0
            scene.burn(secondsLeft > 0 ? 1 : nil)
        }
        scene.show(b.foe, key: "\(b.fight) \(b.foe.name)", boss: b.boss)
        if b.boss, !shownEntrance {
            shownEntrance = true
            clip = CutScene.url(b.foe.name, "entrance")
        }
        if b.boss, b.result?.won == true, let url = CutScene.url(b.foe.name, "defeat") { clip = url }
        typing = ["pinyin", "write"].contains(b.question?.mode ?? "") && b.result == nil
    }

    /// Counts down a burning foe's question; time out is a miss.
    private func tick() {
        guard secondsLeft > 0, battle?.result == nil, !busy, !leaving, unsaved == nil else { return }
        secondsLeft -= 1
        scene.burn(Double(secondsLeft) / Double(max(1, battle?.question?.seconds ?? 1)))
        if secondsLeft == 0 { Task { await move(.timeOut) } }
    }

    private func leave() async {
        guard !leaving else { return }
        leaving = true
        defer { leaving = false }
        strike?.cancel()
        do {
            try await engine.leaveBattle()
        } catch {
            unsaved = error.localizedDescription
            return
        }
        await done()
    }

    /// Reads the drawn character on the device and strikes with what was
    /// read. Nothing else moves, the timer included, while it's read, and
    /// the reading only counts for the question it was written for.
    private func strikeWritten() async {
        guard !busy, let image = Handwriting.image(of: drawing) else { return }
        let asked = battle?.question
        busy = true
        reading = true
        let readings = await Handwriting.read(image)
        reading = false
        busy = false
        guard !Task.isCancelled, battle?.question == asked else { return }
        if readings.isEmpty {
            error = "That couldn't be read. Write it again, larger, or type it."
            return
        }
        drawing = PKDrawing()
        await move(.write(readings))
    }

    private func submit() {
        let text = typed.trimmingCharacters(in: .whitespaces)
        guard !text.isEmpty else { return }
        Task { await move(.answer(text)) }
    }

    // MARK: Parts

    private func header(_ b: Battle) -> some View {
        VStack(spacing: 4) {
            if let s = b.stage {
                Text("第\(s.number)难 \(s.name)").font(Theme.heading(20))
                Text(s.english).font(.caption).foregroundStyle(.secondary)
            }
            if b.foes.count > 1 {
                Text("Fight \(b.fight) of \(b.foes.count): " + b.foes.enumerated().map { i, n in i + 1 < b.fight ? "✓\(n)" : i + 1 == b.fight ? "▶\(n)" : n }.joined(separator: " → "))
                    .font(.caption).foregroundStyle(.secondary).multilineTextAlignment(.center)
                    .accessibilityIdentifier("battle.foes")
            }
        }
    }

    private func foe(_ b: Battle, hp: Bool = true) -> some View {
        VStack(spacing: 8) {
            ZStack(alignment: .topTrailing) {
                SpriteView(scene: scene, options: [.allowsTransparency])
                    .frame(height: 250)
                    .frame(maxWidth: .infinity)
                    .accessibilityElement(children: .ignore)
                    .accessibilityAddTraits(.isImage)
                    .accessibilityLabel("Portrait of \(b.foe.english ?? b.foe.name)")
                    .accessibilityIdentifier("battle.portrait")
                if b.combo > 1 {
                    Text("连击 ×\(b.combo)")
                        .font(.headline.monospacedDigit()).foregroundStyle(.white)
                        .padding(.horizontal, 10).padding(.vertical, 4)
                        .background(Theme.ochre, in: .capsule)
                        .offset(y: -8)
                        .accessibilityIdentifier("battle.combo")
                }
            }
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                Text(b.foe.name).font(Theme.heading(24))
                if let en = b.foe.english { Text(en).font(.subheadline).foregroundStyle(.secondary) }
                if let rank = b.foe.rank { Text(rank.uppercased()).font(.caption2.bold()).foregroundStyle(b.boss ? Theme.cinnabar : .secondary) }
            }
            if hp { HPBar(label: b.foe.name, hp: b.foe.hp, maxHP: b.foe.maxHP, tint: Theme.cinnabar, id: "battle.foe.hp") }
        }
    }

    @ViewBuilder private func question(_ q: Battle.Question, _ b: Battle) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top) {
                Text(q.prompt).font(.title3.weight(.semibold)).accessibilityIdentifier("battle.prompt")
                Spacer(minLength: 0)
                if (q.seconds ?? 0) > 0 {
                    Label("\(secondsLeft)s", systemImage: "hourglass").font(.subheadline.monospacedDigit()).foregroundStyle(Theme.cinnabar)
                }
            }
            switch q.mode {
            case "choose":
                ForEach(Array((q.choices ?? []).enumerated()), id: \.offset) { i, c in
                    Button { Task { await move(.choose(i)) } } label: {
                        Text(c).font(.title3).frame(maxWidth: .infinity, minHeight: 36)
                    }
                    .buttonStyle(.bordered).tint(Theme.slate)
                    .accessibilityIdentifier("battle.choice.\(i)")
                }
            case "tiles":
                Text(q.built?.isEmpty == false ? q.built! : "…").font(.title2)
                    .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading).padding(.horizontal, 10)
                    .background(Theme.ochre.opacity(0.12), in: .rect(cornerRadius: 10))
                    .accessibilityIdentifier("battle.built")
                FlowLayout(spacing: 8, lineSpacing: 8) {
                    ForEach(Array((q.tiles ?? []).enumerated()), id: \.offset) { i, t in
                        Button { Task { await move(.lay(i)) } } label: { Text(t.word).font(.title3) }
                            .buttonStyle(.bordered).tint(t.laid == true ? Theme.slate : Theme.ochre)
                            .disabled(t.laid == true)
                            .accessibilityIdentifier("battle.tile.\(i)")
                    }
                }
                Button("Undo") { Task { await move(.undo) } }.disabled(q.built?.isEmpty ?? true)
            case "write" where !typeInstead:
                HandwritingPad(drawing: $drawing)
                    .frame(height: 220)
                    .clipShape(.rect(cornerRadius: 12))
                    .overlay(RoundedRectangle(cornerRadius: 12).stroke(Theme.slate.opacity(0.4)))
                // Stacked at accessibility sizes, where in one row all three
                // broke mid-word ("Clea / r", "Str / ike"; #894).
                let large = typeSize.isAccessibilitySize
                (large ? AnyLayout(VStackLayout(alignment: .leading, spacing: 10)) : AnyLayout(HStackLayout())) {
                    Button("Clear") { drawing = PKDrawing() }.disabled(drawing.strokes.isEmpty || reading)
                        .accessibilityIdentifier("battle.clear")
                    Button("Type instead") { typeInstead = true }.disabled(reading)
                        .accessibilityIdentifier("battle.typeInstead")
                    if !large { Spacer() }
                    Button { strike = Task { await strikeWritten() } } label: {
                        if reading { ProgressView() } else { Text("Strike").frame(maxWidth: large ? .infinity : nil) }
                    }
                    .buttonStyle(.borderedProminent).tint(Theme.cinnabar)
                    .disabled(drawing.strokes.isEmpty || reading)
                    .accessibilityIdentifier("battle.strikeWritten")
                }
                Text("Write the character in the square.").font(.caption).foregroundStyle(.secondary)
            default:
                HStack {
                    TextField(q.mode == "pinyin" ? "pinyin, e.g. ni3 hao3" : "汉字", text: $typed)
                        .textFieldStyle(.roundedBorder).font(.title3)
                        .keyboardType(q.mode == "pinyin" ? .asciiCapable : .default)
                        .textInputAutocapitalization(.never).autocorrectionDisabled()
                        .focused($typing)
                        .onSubmit(submit)
                        .accessibilityIdentifier("battle.answer")
                    Button("Strike", action: submit).buttonStyle(.borderedProminent).tint(Theme.cinnabar)
                        .disabled(typed.trimmingCharacters(in: .whitespaces).isEmpty)
                        .accessibilityIdentifier("battle.submit")
                }
                if q.mode == "write" {
                    Button("Write it instead") { typeInstead = false }.font(.caption)
                }
            }
        }
        .padding(12)
        .background(Theme.slate.opacity(0.08), in: .rect(cornerRadius: 14))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("battle.question")
    }

    @ViewBuilder private func party(_ b: Battle) -> some View {
        if !b.party.isEmpty {
            VStack(alignment: .leading, spacing: 6) {
                Text("The party").font(.caption.bold()).foregroundStyle(.secondary)
                FlowLayout(spacing: 8, lineSpacing: 8) {
                    ForEach(b.party, id: \.name) { m in
                        Button { Task { await move(.ability(m.effect)) } } label: {
                            VStack(spacing: 1) {
                                Text("\(m.name) · \(m.ability)").font(.subheadline)
                                Text(m.ill == true ? "ill" : m.uses.map { "\($0) left" } ?? (m.active == true ? "tap" : "ready")).font(.caption2)
                            }
                        }
                        .buttonStyle(.bordered)
                        .tint(m.ready == true ? Theme.jade : Theme.slate)
                        .disabled(m.active != true || m.ready != true)
                        .accessibilityLabel("\(m.name) \(m.english): \(m.says)")
                        .accessibilityIdentifier("battle.ability.\(m.effect)")
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }
}

private struct ResultItem: Identifiable { let result: Battle.Result; var id: Int { result.xp &* 31 &+ result.tongqian } }
private struct Clip: Identifiable { let url: URL; var id: URL { url } }

/// A boss's phases, the one under way marked.
private struct PhaseStrip: View {
    let phases: [String]
    let now: String

    var body: some View {
        HStack(spacing: 8) {
            ForEach(Array(phases.enumerated()), id: \.offset) { i, p in
                Text("\(i + 1) " + (p == "grammar" ? "语法 Grammar" : "词汇 Vocabulary"))
                    .font(.caption.bold())
                    .padding(.horizontal, 10).padding(.vertical, 4)
                    .foregroundStyle(p == now ? .white : .secondary)
                    .background(p == now ? Theme.cinnabar : Theme.slate.opacity(0.15), in: .capsule)
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("battle.phase")
    }
}

/// What came of the last answer.
private struct TurnBanner: View {
    let turn: Battle.Turn

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            if let e = turn.event, !e.isEmpty { Text(e).font(.subheadline).foregroundStyle(Theme.jade) }
            if let d = turn.damage, d > 0 {
                Text(turn.correct ? "对！ You strike for \(d)." : "不对. The foe hits back: −\(d) HP.").font(.headline)
                    .foregroundStyle(turn.correct ? Theme.jade : Theme.cinnabar)
                if !turn.correct, let right = turn.right {
                    Text("The answer: \(right)" + [turn.chinese, turn.pinyin, turn.english].compactMap { $0 }.filter { !$0.isEmpty && $0 != right }.map { " · \($0)" }.joined())
                        .font(.subheadline)
                }
            }
            ForEach(turn.hints ?? [], id: \.self) { Text($0).font(.caption).foregroundStyle(.secondary) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(10)
        .background((turn.correct ? Theme.jade : Theme.cinnabar).opacity(0.1), in: .rect(cornerRadius: 10))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("battle.last")
    }
}

/// How the battle ended: what it paid, a stage cleared and who joins, and
/// on to the stage's next foe or back to the road.
private struct ResultSheet: View {
    let result: Battle.Result
    let stage: Battle.Stage?
    let foe: String
    let backTo: String
    let next: () -> Void
    let back: () -> Void

    var body: some View {
        VStack(spacing: 12) {
            ScrollView { lines.frame(maxWidth: .infinity, alignment: .leading) }
                .scrollBounceBehavior(.basedOnSize)
            buttons
        }
        .padding(24)
        .presentationDetents([.medium, .large])
    }

    /// Scrolls at large text sizes: the sheet can't be swiped away, so the
    /// lines must never squeeze the buttons off it (#892).
    private var lines: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(result.won ? "胜利！ Victory" : "败了 Defeat").font(Theme.heading(30))
                .foregroundStyle(result.won ? Theme.jade : Theme.cinnabar)
                .accessibilityIdentifier("battle.result")
            Text(result.won ? "\(foe) is beaten." : "\(foe) drives you back.").font(.headline)
            if result.xp > 0 || result.accuracy > 0 { // the White Bone Demon's disguises ask no words
                Text("XP \(result.xp) · \(result.accuracy)% right · best combo \(result.maxCombo)").font(.subheadline.monospacedDigit())
            }
            if result.tongqian > 0 || result.yuanbao > 0 {
                Text("+\(result.tongqian) 铜钱" + (result.yuanbao > 0 ? "  +\(result.yuanbao) 元宝" : "")).font(.title3.bold()).foregroundStyle(Theme.ochre)
            }
            Text("Purse: \(result.purse.tongqian) 铜钱 · \(result.purse.yuanbao) 元宝").font(.caption).foregroundStyle(.secondary)
            if let b = result.bonded, !b.isEmpty { Text("Bond +1: " + b.joined(separator: " · ")).font(.subheadline) }
            if let loot = result.loot, !loot.isEmpty {
                Text("Loot: " + loot.map { "\($0.name) \($0.english)" }.joined(separator: " · ")).font(.subheadline).foregroundStyle(Theme.jade)
            }
            if let n = result.cleared, let s = stage, s.number == n {
                Label("第\(n)难 \(s.name) is cleared.", systemImage: "checkmark.seal").foregroundStyle(Theme.jade)
            }
            ForEach(result.joined ?? [], id: \.name) { j in
                Label("\(j.name) \(j.english) joins the party!", systemImage: "person.badge.plus").foregroundStyle(Theme.ochre)
            }
            if result.fell == true {
                Text("Your companions carry you back to the last town, to wake with half your HP.").font(.subheadline)
            }
            if let e = result.error { Text(e).font(.footnote).foregroundStyle(Theme.cinnabar) }
        }
    }

    @ViewBuilder private var buttons: some View {
        if let n = result.next {
            Button { next() } label: { Text("On to \(n)").frame(maxWidth: .infinity, minHeight: 36) }
                .buttonStyle(.borderedProminent).tint(Theme.cinnabar)
                .accessibilityIdentifier("battle.next")
            Button("Leave the tribulation for now", action: back).frame(maxWidth: .infinity)
                .accessibilityIdentifier("battle.done")
        } else {
            Button { back() } label: { Text("Back to \(backTo)").frame(maxWidth: .infinity, minHeight: 36) }
                .buttonStyle(.borderedProminent).tint(Theme.jade)
                .accessibilityIdentifier("battle.done")
        }
    }
}
