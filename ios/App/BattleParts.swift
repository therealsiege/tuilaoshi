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
                    Text(rank.uppercased()).font(.caption2.bold()).foregroundStyle(battle.boss ? Theme.cinnabar : Theme.soft)
                }
                if !typeSize.isAccessibilitySize { Spacer(minLength: 0) }
                Text(battle.stage.map { "第\($0.number)难 \($0.name)" } ?? title).font(.caption).foregroundStyle(Theme.soft)
            }
            if battle.baigu == nil {
                bars {
                    HPBar(label: battle.foe.name, hp: battle.foe.hp, maxHP: battle.foe.maxHP, tint: Theme.cinnabar, id: "battle.foe.hp", caption: battle.foe.english)
                    HPBar(label: battle.player.name, hp: battle.player.hp, maxHP: battle.player.maxHP, tint: Theme.jade, id: "battle.player.hp")
                }
            } else if let en = battle.foe.english {
                Text(en).font(.caption).foregroundStyle(Theme.soft)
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
                    .foregroundStyle(p == now ? .white : Theme.soft)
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
            ForEach(turn.hints ?? [], id: \.self) { Text($0).font(.caption).foregroundStyle(Theme.soft) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(10)
        .background((turn.correct ? Theme.jade : Theme.cinnabar).opacity(0.1), in: .rect(cornerRadius: 10))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("battle.last")
    }
}

/// How the battle ended, in the panel under the painting the foe has left:
/// what it paid, a stage cleared and who joins.
struct ResultLines: View {
    let result: Battle.Result
    let stage: Battle.Stage?
    let foe: String
    /// The last answer, shown after a defeat so its right answer is seen.
    let last: Battle.Turn?
    /// The White Bone Demon's tribulation closes with its own words.
    let baigu: Baigu?

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                Text(result.won ? "胜利！ Victory" : "败了 Defeat").font(Theme.heading(40)).fixedSize(horizontal: false, vertical: true)
                    .foregroundStyle(result.won ? Theme.ink : Theme.cinnabar)
                    .accessibilityIdentifier("battle.result")
                Text(result.won ? "\(foe) is beaten." : "\(foe) drives you back.").font(.headline)
            }
            if let w = baigu?.won {
                VStack(alignment: .leading, spacing: 4) {
                    Text(w)
                    if let en = baigu?.wonEnglish { Text(en).font(.caption).foregroundStyle(Theme.soft) }
                }
            }
            if result.tongqian > 0 || result.yuanbao > 0 {
                Text("+\(result.tongqian) 铜钱" + (result.yuanbao > 0 ? "  +\(result.yuanbao) 元宝" : "")).font(.title2.bold())
            }
            VStack(alignment: .leading, spacing: 2) {
                Text("Purse: \(result.purse.tongqian) 铜钱 · \(result.purse.yuanbao) 元宝")
                if result.xp > 0 || result.accuracy > 0 { // the White Bone Demon's disguises ask no words
                    Text("XP \(result.xp) · \(result.accuracy)% right · best combo \(result.maxCombo)").monospacedDigit()
                }
                if let b = result.bonded, !b.isEmpty { Text("Bond +1: " + b.joined(separator: " · ")) }
            }
            .font(.subheadline).foregroundStyle(Theme.soft)
            if let loot = result.loot, !loot.isEmpty {
                Text("Loot: " + loot.map { "\($0.name) \($0.english)" }.joined(separator: " · ")).font(.subheadline.weight(.semibold))
            }
            if let n = result.cleared, let s = stage, s.number == n {
                Label("第\(n)难 \(s.name) is cleared.", systemImage: "checkmark.seal").font(.headline)
            }
            ForEach(result.joined ?? [], id: \.name) { j in
                Label("\(j.name) \(j.english) joins the party!", systemImage: "person.badge.plus").font(.headline)
            }
            if !result.won, let last { TurnBanner(turn: last) }
            if result.fell == true {
                Text("Your companions carry you back to the last town, to wake with half your HP.").font(.subheadline)
            }
            if let e = result.error { Text(e).font(.footnote).foregroundStyle(Theme.cinnabar) }
        }
        .foregroundStyle(Theme.ink)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// The ways on from a battle's end. They stay at the bottom of the screen
/// while the lines scroll above them, so no text size pushes them off (#892).
struct ResultButtons: View {
    let result: Battle.Result
    let backTo: String
    let next: () -> Void
    let back: () -> Void

    var body: some View {
        VStack(spacing: 4) {
            if let n = result.next {
                Button { next() } label: { wide("On to \(n)", on: Theme.cinnabar) }
                    .accessibilityIdentifier("battle.next")
                Button { back() } label: {
                    Text("Leave the tribulation for now").font(.subheadline).foregroundStyle(Theme.ink).multilineTextAlignment(.center)
                        .frame(maxWidth: .infinity, minHeight: 44).contentShape(.rect)
                }
                .accessibilityIdentifier("battle.done")
            } else {
                Button { back() } label: { wide("Back to \(backTo)", on: Theme.cinnabar) }
                    .accessibilityIdentifier("battle.done")
            }
        }
        .buttonStyle(.plain)
        .dynamicTypeSize(...DynamicTypeSize.accessibility2) // two of them mustn't crowd out the lines
        .padding(.horizontal, 20).padding(.top, 8).padding(.bottom, 12)
        .background(Theme.mist)
    }

    private func wide(_ text: String, on colour: Color) -> some View {
        Text(text).font(.body.weight(.semibold)).foregroundStyle(.white).multilineTextAlignment(.center)
            .padding(.horizontal, 12).padding(.vertical, 8)
            .frame(maxWidth: .infinity, minHeight: 56)
            .background(colour, in: .rect(cornerRadius: 16))
            .contentShape(.rect(cornerRadius: 16))
    }
}
