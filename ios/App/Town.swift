import SwiftUI
import TuiLaoShiCore

/// A town on the road west, as the engine's Towns() lists it.
struct TownEntry: Decodable, Identifiable, Hashable, Sendable {
    let id: String
    let name: String
    let english: String
    let stage: Int
    let reached: Bool
}

/// A reached town, as the engine's Town() reports it.
struct TownState: Decodable, Equatable, Sendable {
    struct Quest: Decodable, Equatable, Identifiable, Sendable {
        let id: String
        let kind: String // read, write or hunt
        let title: String
        let giver: String
        let giverEnglish: String
        let pay: Int
        let status: String // open, done, tomorrow, hunting or collect
        let beaten: Int?
        let count: Int?
    }
    struct Prices: Decodable, Equatable, Sendable {
        let inn, food, foodBundle, sandals, offering, barter, haggle, alms, riddle, bounty: Int
    }
    let id: String
    let name: String
    let english: String
    let desc: String
    let descEnglish: String
    let quests: [Quest]
    let prices: Prices
    let tongqian: Int
    let yuanbao: Int
    let food: Int
    let feast: Bool
    let gate: Bool
    let seals: Int
    let allSeals: Int
    let stone: String // none, closed or open
    let idiom: String?
}

/// What a town rule said.
struct TownNote: Decodable, Sendable { let note: String? }

struct PurchaseAsk: Decodable, Sendable { let item: String; let count: Int; let asked: String; let choices: [String] }
struct PurchaseResult: Decodable, Sendable {
    let right: String; let correct: Bool; let said: String; let note: String
    let laugh: String?; let laughEnglish: String?
    /// False when the purse was short and nothing was sold.
    let sold: Bool?
}

struct QuestNotice: Decodable, Sendable {
    let id, kind, title, giver, giverEnglish, text, status: String
    let english, question, target, targetEnglish, closed: String?
    let choices: [String]?
    let pay: Int
    let beaten, count: Int?
}
struct QuestAnswer: Decodable, Sendable { let correct: Bool; let right: String; let english: String; let pay: Int }
struct WriteGrade: Decodable, Sendable { let score: Int; let feedback: String; let pay: Int }

struct AlmsScene: Decodable, Sendable { let note: String?; let text: String?; let choices: [String]? }
struct AlmsResult: Decodable, Sendable {
    let fitting: Bool; let right: Int; let english: String; let choicesEnglish: [String]
    let thanks: String?; let thanksEnglish: String?; let food: Int?
}

struct RiddleState: Decodable, Sendable {
    let note, riddle, answer, pinyin, english, explain: String?
    let feast, over, solved: Bool
    let triesLeft, pay: Int
}

struct GateState: Decodable, Sendable {
    let officer, officerEnglish, greeting, greetingEnglish: String
    let answered: [String]
    let number, of: Int
    let ask, english, sample: String?
    let missed, stamped: Bool
    let pay: Int?
}

struct Seal: Decodable, Identifiable, Sendable {
    let town, name, english: String
    let stage: Int
    let stamped, passed: Bool
    var id: String { town }
}

struct StoneState: Decodable, Sendable {
    let inscription, meaning, clue: String
    let pinyin, idiom, reward: String?
    let hinted, open: Bool
}

/// A line said in a talk with a townsperson.
struct TalkLine: Decodable, Hashable, Sendable { let them: Bool; let chinese: String; let english: String? }

struct HaggleState: Decodable, Sendable {
    let price, bundle, roundsLeft: Int
    let lines: [TalkLine]
    let bought: Bool
    let note: String?
}

struct ErrandState: Decodable, Sendable {
    struct Point: Decodable, Hashable, Sendable { let id, chinese, english: String; let done: Bool }
    let note: String?
    let name, role, roleEnglish, goal, goalEnglish: String?
    let points: [Point]?
    let turnsLeft, reward: Int?
    let lines: [TalkLine]?
    let finished, over: Bool?
    let unsaved: String? // what of the finished errand couldn't be saved
}

struct RumourState: Decodable, Sendable {
    struct Exchange: Decodable, Hashable, Sendable { let question, answer: String; let english: String? }
    struct Villager: Decodable, Sendable { let name, role, english: String; let talks: [Exchange] }
    struct Verdict: Decodable, Sendable {
        let right: Bool
        let accused, demon, lie, flaw, flawEnglish: String
        let foe, foeEnglish: String?
        let core: Bool
        let bounty: Int
        let unsaved: String? // what of the settled verdict couldn't be saved
    }
    let note, title, english, situation, situationEnglish: String?
    let facts, factsEnglish: [String]?
    let villagers: [Villager]?
    let questionsLeft: Int
    let verdict: Verdict?
}

/// The town calls, by the Mac's rules (internal/town). The ones Claude
/// plays a part in go through the game's server.
extension Engine {
    func towns() async throws -> [TownEntry] { try await decode([TownEntry].self) { h, e in h.core.towns(e) } }
    func town(_ id: String) async throws -> TownState { try await decode(TownState.self) { h, e in h.core.town(id, error: e) } }
    /// rest, offer or trade.
    func townDo(_ id: String, _ what: String) async throws -> String {
        try await decode(TownNote.self) { h, e in h.core.townDo(id, what: what, error: e) }.note ?? ""
    }
    func openPurchase(_ id: String, sandals: Bool) async throws -> PurchaseAsk {
        try await decode(PurchaseAsk.self) { h, e in h.core.openPurchase(id, sandals: sandals, error: e) }
    }
    func purchase(_ id: String, measure: String) async throws -> PurchaseResult {
        try await decode(PurchaseResult.self) { h, e in h.core.purchase(id, measure: measure, error: e) }
    }
    func openQuest(_ id: String, _ quest: String) async throws -> QuestNotice {
        try await decode(QuestNotice.self) { h, e in h.core.openQuest(id, questID: quest, error: e) }
    }
    func answerQuest(_ id: String, _ quest: String, choice: String) async throws -> QuestAnswer {
        try await decode(QuestAnswer.self) { h, e in h.core.answerQuest(id, questID: quest, choice: choice, error: e) }
    }
    func writeQuest(_ id: String, _ quest: String, text: String, via s: ClaudeSession) async throws -> WriteGrade {
        try await decode(WriteGrade.self) { h, e in h.core.writeQuest(s.server, token: s.token, id_: id, questID: quest, text: text, error: e) }
    }
    func huntQuest(_ id: String, _ quest: String) async throws -> String {
        try await decode(TownNote.self) { h, e in h.core.huntQuest(id, questID: quest, error: e) }.note ?? ""
    }
    func openAlms(_ id: String) async throws -> AlmsScene { try await decode(AlmsScene.self) { h, e in h.core.openAlms(id, error: e) } }
    func askAlms(_ id: String, _ n: Int) async throws -> AlmsResult { try await decode(AlmsResult.self) { h, e in h.core.askAlms(id, n: n, error: e) } }
    func openRiddle(_ id: String) async throws -> RiddleState { try await decode(RiddleState.self) { h, e in h.core.openRiddle(id, error: e) } }
    func guessRiddle(_ id: String, _ guess: String) async throws -> RiddleState {
        try await decode(RiddleState.self) { h, e in h.core.guessRiddle(id, guess: guess, error: e) }
    }
    func openGate(_ id: String) async throws -> GateState { try await decode(GateState.self) { h, e in h.core.openGate(id, error: e) } }
    func answerGate(_ id: String, _ answer: String) async throws -> GateState {
        try await decode(GateState.self) { h, e in h.core.answerGate(id, answer: answer, error: e) }
    }
    func passport() async throws -> [Seal] { try await decode([Seal].self) { h, e in h.core.passport(e) } }
    func stone(_ id: String, hint: Bool) async throws -> StoneState { try await decode(StoneState.self) { h, e in h.core.stone(id, hint: hint, error: e) } }
    func openStone(_ id: String, _ typed: String) async throws -> StoneState {
        try await decode(StoneState.self) { h, e in h.core.openStone(id, typed: typed, error: e) }
    }
    func startHaggle(_ id: String, via s: ClaudeSession) async throws -> HaggleState {
        try await decode(HaggleState.self) { h, e in h.core.startHaggle(s.server, token: s.token, id_: id, error: e) }
    }
    func haggleSay(_ id: String, _ said: String, via s: ClaudeSession) async throws -> HaggleState {
        try await decode(HaggleState.self) { h, e in h.core.haggleSay(s.server, token: s.token, id_: id, said: said, error: e) }
    }
    func haggleBuy(_ id: String) async throws -> HaggleState { try await decode(HaggleState.self) { h, e in h.core.haggleBuy(id, error: e) } }
    func startErrand(_ id: String, via s: ClaudeSession) async throws -> ErrandState {
        try await decode(ErrandState.self) { h, e in h.core.startErrand(s.server, token: s.token, id_: id, error: e) }
    }
    func errandSay(_ id: String, _ said: String, via s: ClaudeSession) async throws -> ErrandState {
        try await decode(ErrandState.self) { h, e in h.core.errandSay(s.server, token: s.token, id_: id, said: said, error: e) }
    }
    func openRumour(_ id: String, via s: ClaudeSession) async throws -> RumourState {
        try await decode(RumourState.self) { h, e in h.core.openRumour(s.server, token: s.token, id_: id, error: e) }
    }
    func askVillager(_ id: String, _ who: Int, _ question: String, via s: ClaudeSession) async throws -> RumourState {
        try await decode(RumourState.self) { h, e in h.core.askVillager(s.server, token: s.token, id_: id, who: who, question: question, error: e) }
    }
    func accuse(_ id: String, _ who: Int) async throws -> RumourState { try await decode(RumourState.self) { h, e in h.core.accuse(id, who: who, error: e) } }

    /// A line of Chinese split into words, glossed where the decks know them.
    func gloss(_ text: String) async throws -> [Reading.Token] {
        try await decode([Reading.Token].self) { h, e in h.core.gloss(text, error: e) }
    }
}

/// Glosses already fetched, by text, for the app's run.
@MainActor
final class GlossCache {
    static let shared = GlossCache()
    private var cache: [String: [Reading.Token]] = [:]

    func tokens(_ text: String, _ engine: Engine) async -> [Reading.Token]? {
        if let hit = cache[text] { return hit }
        guard let toks = try? await engine.gloss(text) else { return nil }
        cache[text] = toks
        return toks
    }
}

/// Chinese for an early learner: each word with its pinyin over it, while
/// the Show pinyin setting is on, and a tap on a word for its English.
struct ChineseText: View {
    let text: String
    var size: CGFloat = 20
    @Environment(Engine.self) private var engine
    @AppStorage(PinyinSetting.key) private var showPinyin = true
    @State private var tokens: [Reading.Token]?
    @State private var picked: Reading.Token?

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if showPinyin, let tokens {
                FlowLayout(spacing: size * 0.3, lineSpacing: 4) {
                    ForEach(Array(tokens.enumerated()), id: \.offset) { _, tok in
                        VStack(spacing: 0) {
                            Pinyin.coloured(tok.pinyin ?? " ").font(.system(size: size * 0.55))
                                .lineLimit(1).fixedSize()
                            Text(tok.text).font(.system(size: size))
                                .background(picked == tok ? Theme.ochre.opacity(0.3) : .clear, in: .rect(cornerRadius: 3))
                        }
                        .onTapGesture { if tok.english != nil { picked = picked == tok ? nil : tok } }
                    }
                }
            } else {
                Text(text).font(.system(size: size))
            }
            if let picked, let en = picked.english {
                Text("\(picked.text) \(picked.pinyin ?? ""): \(en)").font(.caption).foregroundStyle(.secondary)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(text)
        .task(id: text) { tokens = await GlossCache.shared.tokens(text, engine) }
    }
}

/// The Show pinyin setting, kept on this iPhone: pinyin over the Chinese
/// met in town, on by default for learners starting out.
enum PinyinSetting {
    static let key = "showPinyin"
}
