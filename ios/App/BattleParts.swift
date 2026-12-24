import SpriteKit
import SwiftUI

/// The foe's painting, filling the top of the screen edge to edge and
/// fading into the mist the questions stand on.
struct BattlePainting: View {
    let scene: BattleScene
    let foe: Battle.Fighter

    /// How much of the screen the painting takes, from the top.
    private static let share: CGFloat = 0.68

    var body: some View {
        GeometryReader { geo in
            SpriteView(scene: scene, options: [.allowsTransparency])
                .frame(width: geo.size.width, height: geo.size.height * Self.share)
                .overlay(alignment: .bottom) { Theme.fade.frame(height: 90) }
        }
        .ignoresSafeArea() // the keyboard too: the painting holds still while typing
        .accessibilityElement(children: .ignore)
        .accessibilityAddTraits(.isImage)
        .accessibilityLabel("Portrait of \(foe.english ?? foe.name)")
        .accessibilityIdentifier("battle.portrait")
    }
}

/// Who is fought and how both sides stand. It heads the panel, not the
/// painting: most foes' faces are where a card over it would lie.
struct FightersHeader: View {
    let battle: Battle
    let title: String
    @Environment(\.dynamicTypeSize) private var typeSize

    var body: some View {
        let names = stacked(HStackLayout(alignment: .firstTextBaseline, spacing: 8))
        let bars = stacked(HStackLayout(alignment: .bottom, spacing: 16))
        VStack(alignment: .leading, spacing: 6) {
            names {
                Text(battle.foe.name).font(Theme.heading(26))
                if let rank = battle.foe.rank {
                    Text(rank.uppercased()).font(.caption2.bold()).foregroundStyle(battle.boss ? Theme.cinnabar : .secondary)
                }
                if !typeSize.isAccessibilitySize { Spacer(minLength: 0) }
                Text(battle.stage.map { "第\($0.number)难 \($0.name)" } ?? title).font(.caption).foregroundStyle(.secondary)
            }
            if battle.baigu == nil {
                bars {
                    HPBar(label: battle.foe.name, hp: battle.foe.hp, maxHP: battle.foe.maxHP, tint: Theme.cinnabar, id: "battle.foe.hp", caption: battle.foe.english)
                    HPBar(label: battle.player.name, hp: battle.player.hp, maxHP: battle.player.maxHP, tint: Theme.jade, id: "battle.player.hp")
                }
            } else if let en = battle.foe.english {
                Text(en).font(.caption).foregroundStyle(.secondary)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    /// Side by side, or one under another at accessibility sizes.
    private func stacked(_ row: HStackLayout) -> AnyLayout {
        typeSize.isAccessibilitySize ? AnyLayout(VStackLayout(alignment: .leading, spacing: 6)) : AnyLayout(row)
    }
}

/// The answers to pick, in rows of equal tiles.
struct AnswerRows: View {
    let answers: [String]
    let across: Int
    let pick: (Int) -> Void

    var body: some View {
        // Not a lazy grid: that leaves out the answers below the screen,
        // which VoiceOver and the tests then can't find.
        VStack(spacing: 10) {
            ForEach(Array(stride(from: 0, to: answers.count, by: across)), id: \.self) { first in
                HStack(spacing: 10) {
                    ForEach(first..<min(first + across, answers.count), id: \.self) { i in
                        Button(answers[i]) { pick(i) }
                            .buttonStyle(AnswerTile())
                            .accessibilityIdentifier("battle.choice.\(i)")
                    }
                }
                .fixedSize(horizontal: false, vertical: true)
            }
        }
    }
}

/// An answer to pick, as a tile that turns jade under the finger.
struct AnswerTile: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.body.weight(.medium)).multilineTextAlignment(.center)
            .padding(.horizontal, 10).padding(.vertical, 8)
            .frame(maxWidth: .infinity, minHeight: 68, maxHeight: .infinity)
            .foregroundStyle(configuration.isPressed ? .white : Theme.ink)
            .background(configuration.isPressed ? Theme.jade : Theme.tile, in: .rect(cornerRadius: 16))
            .contentShape(.rect(cornerRadius: 16))
    }
}

/// A boss's phases, the one under way marked.
struct PhaseStrip: View {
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
struct TurnBanner: View {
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
struct ResultSheet: View {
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
