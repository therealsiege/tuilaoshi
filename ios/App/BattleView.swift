import PencilKit
import SpriteKit
import SwiftUI
import UIKit

/// A road battle, by the Mac's rules, inside the foe's painting: it fills the
/// screen's top (BattlePainting) with the foe's card over it, and the panel
/// under it holds the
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
    @State private var scene = BattleScene(size: CGSize(width: 390, height: 560))
    @FocusState private var typing: Bool

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Theme.mist.ignoresSafeArea()
            if let battle {
                BattlePainting(scene: scene, foe: battle.foe)
                GeometryReader { geo in
                    ScrollView {
                        // At least the screen's height, so the panel rests at
                        // the bottom; taller, it scrolls up over the painting.
                        VStack(spacing: 0) {
                            top(battle)
                            Spacer(minLength: typing ? 40 : 170)
                            panel(battle)
                        }
                        .frame(minHeight: geo.size.height)
                    }
                    .scrollBounceBehavior(.basedOnSize)
                }
            } else {
                Group {
                    if let error {
                        ContentUnavailableView("The battle didn't start", systemImage: "flame", description: Text(error))
                    } else {
                        ProgressView("A foe approaches…")
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            }
            flee
        }
        .preferredColorScheme(.light) // the mist and the paintings are light
        .statusBarHidden()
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

    /// Over the painting: the foe's card, and the combo under the Flee button.
    private func top(_ b: Battle) -> some View {
        HStack(alignment: .top, spacing: 8) {
            FoeCard(battle: b, title: title, hp: b.baigu == nil)
            Spacer(minLength: 0)
            if b.combo > 1 {
                Text("连击 ×\(b.combo)")
                    .font(.headline.monospacedDigit()).foregroundStyle(.white)
                    .padding(.horizontal, 12).padding(.vertical, 6)
                    .background(Theme.ink, in: .rect(cornerRadius: 14))
                    .dynamicTypeSize(...DynamicTypeSize.accessibility1)
                    .padding(.top, 60)
                    .accessibilityIdentifier("battle.combo")
            }
        }
        .padding(.horizontal, 16).padding(.top, 8)
    }

    /// Always in reach, however far the panel is scrolled.
    private var flee: some View {
        Button { Task { await leave() } } label: {
            Text(battle?.result == nil && battle != nil ? "Flee" : "Close")
                .font(.subheadline.weight(.semibold)).foregroundStyle(Theme.ink)
                .padding(.horizontal, 14).frame(minWidth: 52, minHeight: 48)
                .background(Theme.mist.opacity(0.94), in: .rect(cornerRadius: 14))
                .contentShape(.rect(cornerRadius: 14))
        }
        .buttonStyle(.plain)
        .dynamicTypeSize(...DynamicTypeSize.accessibility1)
        .accessibilityIdentifier("battle.flee")
        .padding(.trailing, 16).padding(.top, 8)
    }

    /// The question and everything around it, on mist that fades into the
    /// painting above.
    private func panel(_ b: Battle) -> some View {
        VStack(spacing: 14) {
            if let bg = b.baigu {
                BaiguPanel(baigu: bg, choose: { i in Task { await move(.unmask(i)) } }, next: { Task { await move(.onward) } })
            } else {
                if let phases = b.phases { PhaseStrip(phases: phases, now: b.phase ?? "") }
                if let last = b.last { TurnBanner(turn: last) }
                if let q = b.question, b.result == nil { question(q) }
                HPBar(label: b.player.name, hp: b.player.hp, maxHP: b.player.maxHP, tint: Theme.jade, id: "battle.player.hp")
                party(b)
            }
            if let error { Text(error).font(.footnote).foregroundStyle(Theme.cinnabar) }
            progress(b)
        }
        .padding(.horizontal, 20).padding(.top, 8).padding(.bottom, 12)
        .frame(maxWidth: .infinity)
        .background {
            VStack(spacing: 0) {
                Theme.fade.frame(height: 48)
                Theme.mist
            }
            .padding(.top, -48)
        }
    }

    /// The tribulation in English, and which of its fights this is.
    @ViewBuilder private func progress(_ b: Battle) -> some View {
        if b.stage != nil || b.foes.count > 1 {
            VStack(spacing: 2) {
                if let s = b.stage { Text(s.english) }
                if b.foes.count > 1 {
                    Text("Fight \(b.fight) of \(b.foes.count): " + b.foes.enumerated().map { i, n in i + 1 < b.fight ? "✓\(n)" : i + 1 == b.fight ? "▶\(n)" : n }.joined(separator: " → "))
                        .accessibilityIdentifier("battle.foes")
                }
            }
            .font(.caption).foregroundStyle(.secondary).multilineTextAlignment(.center)
        }
    }

    @ViewBuilder private func question(_ q: Battle.Question) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            prompt(q)
            switch q.mode {
            case "choose":
                // Two by two; one under another at accessibility sizes.
                LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 10), count: typeSize.isAccessibilitySize ? 1 : 2), spacing: 10) {
                    ForEach(Array((q.choices ?? []).enumerated()), id: \.offset) { i, c in
                        Button(c) { Task { await move(.choose(i)) } }
                            .buttonStyle(AnswerTile())
                            .accessibilityIdentifier("battle.choice.\(i)")
                    }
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
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("battle.question")
    }

    /// The word asked about, large, with the question under it; a question
    /// about no one word is a line of its own.
    private func prompt(_ q: Battle.Question) -> some View {
        VStack(spacing: 2) {
            VStack(spacing: 2) {
                if let word = q.asked.word {
                    Text(word).font(Theme.heading(52)).minimumScaleFactor(0.5)
                    Text(q.asked.line).font(.subheadline).foregroundStyle(.secondary)
                } else {
                    Text(q.prompt).font(.title3.weight(.semibold))
                }
            }
            .multilineTextAlignment(.center)
            .accessibilityElement(children: .ignore)
            .accessibilityAddTraits(.isStaticText)
            .accessibilityLabel(q.prompt)
            .accessibilityIdentifier("battle.prompt")
            if (q.seconds ?? 0) > 0 {
                Label("\(secondsLeft)s", systemImage: "hourglass").font(.subheadline.monospacedDigit()).foregroundStyle(Theme.cinnabar)
            }
        }
        .frame(maxWidth: .infinity)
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
