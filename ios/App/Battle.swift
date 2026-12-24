import AVKit
import SwiftUI

/// A battle, as the engine's battle calls report it (mobile/battle.go): on
/// the road, or the Inner Demon or a nightmare at camp.
struct Battle: Decodable, Equatable, Sendable {
    struct Fighter: Decodable, Equatable, Sendable {
        let name: String
        let english: String?
        let rank: String? // minion, elite, captain, demon or boss
        let portrait: String?
        let hp: Int
        let maxHP: Int
    }
    struct Stage: Decodable, Equatable, Sendable { let number: Int; let name: String; let english: String; let boss: Bool? }
    struct Member: Decodable, Equatable, Sendable {
        let name: String
        let english: String
        let ability: String
        let effect: String
        let says: String
        let active: Bool? // used with a tap; the others work by themselves
        let ready: Bool?
        let uses: Int?
        let ill: Bool?
    }
    struct Question: Decodable, Equatable, Sendable {
        let number: Int // grows with each question, even a word asked twice running
        let prompt: String
        let mode: String // choose, pinyin, write or tiles
        let category: String
        let choices: [String]?
        let tiles: [RoadGate.Tile]?
        let built: String?
        let seconds: Int?

        /// The prompt's one word, to show large, and the question about it;
        /// no word where the prompt isn't about one (its whole text is the line).
        var asked: (word: String?, line: String) {
            // As internal/rpg words them (question.go, modes.go).
            for (before, after, line) in [("What does ", " mean?", "What does it mean?"),
                                          ("What is the pinyin for ", "?", "What is its pinyin?"),
                                          ("Type the pinyin for ", ", with tone numbers (ni3 hao3)", "Type its pinyin, with tone numbers (ni3 hao3)")]
            where prompt.hasPrefix(before) && prompt.hasSuffix(after) && prompt.count > before.count + after.count {
                return (String(prompt.dropFirst(before.count).dropLast(after.count)), line)
            }
            return (nil, prompt)
        }
    }
    struct Turn: Decodable, Equatable, Sendable {
        let correct: Bool
        let damage: Int?
        let answer: String?
        let right: String?
        let event: String?
        let chinese: String?
        let pinyin: String?
        let english: String?
        let hints: [String]?
    }
    struct Purse: Decodable, Equatable, Sendable { let tongqian: Int; let yuanbao: Int }
    struct Result: Decodable, Equatable, Sendable {
        let won: Bool
        let xp: Int
        let accuracy: Int
        let maxCombo: Int
        let tongqian: Int
        let yuanbao: Int
        let purse: Purse
        let bonded: [String]?
        let loot: [StepOutcome.Name]?
        let cleared: Int?
        let joined: [StepOutcome.Name]?
        let next: String?  // the stage's next foe
        let fell: Bool?    // carried back to the last town
        let error: String?
    }

    let kind: String // encounter, stage, baigu, inner or nightmare
    let stage: Stage?
    let foe: Fighter
    let player: Fighter
    let fight: Int
    let foes: [String]
    let party: [Member]
    let abilities: [String]
    let question: Question?
    let combo: Int
    let maxCombo: Int
    let phase: String?    // a boss's: vocabulary or grammar
    let phases: [String]?
    let last: Turn?
    let result: Result?
    let baigu: Baigu? // the White Bone Demon's disguises, in place of questions

    /// Whether this fight is against a boss.
    var boss: Bool { foe.rank == "boss" }

    /// Whether this asks another question than the one before it did.
    func asksAnew(after before: Battle?) -> Bool {
        before?.question?.number != question?.number
    }
}

/// What a battle is started by: a soldier met, the open tribulation, a
/// demon unmasked in a town (by the town's id), or a fight at camp.
enum BattleStart: Identifiable, Equatable, Sendable {
    case encounter(String)
    case unmasked(String)
    case stage
    case innerDemon
    case nightmare

    var id: String {
        switch self {
        case .encounter(let name): "encounter-\(name)"
        case .unmasked(let town): "unmasked-\(town)"
        case .stage: "stage"
        case .innerDemon: "inner"
        case .nightmare: "nightmare"
        }
    }

    /// Whether it is fought at camp, and returns there.
    var atCamp: Bool { self == .innerDemon || self == .nightmare }

    /// Whether it is fought in a town, and returns there.
    var inTown: Bool { if case .unmasked = self { true } else { false } }
}

/// A move in a battle.
enum BattleMove: Sendable {
    case choose(Int), answer(String), lay(Int), undo, timeOut, ability(String), nextFoe, state
    case write([String]) // a character written by hand: what the recogniser read, likeliest first
    case unmask(Int), onward // the White Bone Demon's disguises

    /// Whether the move answers the question outright.
    var answers: Bool {
        switch self {
        case .choose, .answer, .timeOut, .write: true
        default: false
        }
    }

    /// Whether it lays a tile, which answers once the last is laid.
    var lays: Bool { if case .lay = self { true } else { false } }
}

extension Engine {
    /// Starts a road battle.
    func startBattle(_ start: BattleStart) async throws -> Battle {
        try await decode(Battle.self) { h, e in
            switch start {
            case .encounter(let name): h.core.startEncounter(name, error: e)
            case .unmasked(let town): h.core.fightUnmasked(town, error: e)
            case .stage: h.core.startStage(e)
            case .innerDemon: h.core.startInnerDemon(e)
            case .nightmare: h.core.startNightmare(e)
            }
        }
    }

    /// Makes a move in the battle and returns it.
    func battle(_ move: BattleMove) async throws -> Battle {
        try await decode(Battle.self) { h, e in
            switch move {
            case .choose(let i): h.core.battleChoose(i, error: e)
            case .answer(let text): h.core.battleAnswer(text, error: e)
            case .write(let readings):
                h.core.battleWrite(String(decoding: (try? JSONEncoder().encode(readings)) ?? Data("[]".utf8), as: UTF8.self), error: e)
            case .lay(let p): h.core.battleLay(p, error: e)
            case .undo: h.core.battleUndo(e)
            case .timeOut: h.core.battleTimeOut(e)
            case .ability(let name): h.core.useAbility(name, error: e)
            case .nextFoe: h.core.nextFoe(e)
            case .state: h.core.battleState(e)
            case .unmask(let i): h.core.baiguChoose(i, error: e)
            case .onward: h.core.baiguNext(e)
            }
        }
    }

    /// Closes the battle; fled mid-fight, the wounds and answers so far are kept.
    func leaveBattle() async throws {
        try await call { h in try h.core.leaveBattle() }
    }
}

/// A boss's cut scene, when a clip named `<boss>-entrance` or
/// `<boss>-defeat` is in the app's CutScenes folder. None are bundled
/// yet, so battles skip them.
enum CutScene {
    static func url(_ boss: String, _ moment: String) -> URL? {
        for ext in ["mp4", "m4v", "mov"] {
            if let url = Bundle.main.url(forResource: "\(boss)-\(moment)", withExtension: ext, subdirectory: "CutScenes") {
                return url
            }
        }
        return nil
    }
}

/// A clip played full screen, closed when it ends or is tapped away.
struct CutScenePlayer: View {
    let url: URL
    let done: () -> Void
    @State private var player: AVPlayer?

    var body: some View {
        VideoPlayer(player: player)
            .ignoresSafeArea()
            .background(.black)
            .overlay(alignment: .topTrailing) {
                Button("Skip", action: done).padding().buttonStyle(.borderedProminent).tint(.black.opacity(0.5))
            }
            .onAppear {
                let p = AVPlayer(url: url)
                player = p
                p.play()
            }
            .onReceive(NotificationCenter.default.publisher(for: AVPlayerItem.didPlayToEndTimeNotification)) { _ in done() }
            .onDisappear { player?.pause() }
    }
}

/// A fighter's HP as a bar with its numbers.
struct HPBar: View {
    let label: String
    let hp: Int
    let maxHP: Int
    let tint: Color
    let id: String
    var caption: String? // shown in the label's place

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack {
                Text(caption ?? label).font(.caption.bold())
                Spacer()
                Text("\(hp) / \(maxHP)").font(.caption.monospacedDigit()).foregroundStyle(Theme.soft)
            }
            GeometryReader { geo in
                ZStack(alignment: .leading) {
                    Capsule().fill(tint.opacity(0.15))
                    Capsule().fill(tint).frame(width: geo.size.width * CGFloat(max(0, hp)) / CGFloat(max(1, maxHP)))
                }
            }
            .frame(height: 10)
            .animation(.easeOut(duration: 0.3), value: hp)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(label): \(hp) of \(maxHP) HP")
        .accessibilityValue("\(hp)")
        .accessibilityIdentifier(id)
    }
}
