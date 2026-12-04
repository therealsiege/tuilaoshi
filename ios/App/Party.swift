import Foundation
import TuiLaoShiCore

/// The party and its bonds, as the engine's Party() reports them (mobile/party.go).
struct Party: Decodable, Equatable, Sendable {
    struct Scene: Decodable, Hashable, Sendable {
        let title: String?
        let english: String?
        let open: Bool
        let opensAt: String?
    }

    struct Member: Decodable, Hashable, Identifiable, Sendable {
        let name: String
        let english: String
        let joined: Bool
        let stage: Int
        let ability: String
        let abilityDesc: String
        let rank: String
        let rankEnglish: String
        let points: Int
        let next: String?
        let toNext: Int?
        let upgrade: String
        let upgradeAt: String
        let upgraded: Bool?
        let scenes: [Scene]
        let talks: Bool
        let duels: Bool
        let refusal: String?

        var id: String { name }
    }

    let members: [Member]
    let talkCap: Int
}

/// A bond scene opened, its lines split into glossed words.
struct BondScene: Decodable, Sendable {
    let title: String
    let englishTitle: String
    let lines: [Reading.Line]
    let english: String
}

/// A conversation with a companion, as the engine's StartTalk()/TalkSay() report it.
struct PartyTalk: Decodable, Equatable, Sendable {
    struct Word: Decodable, Equatable, Hashable, Sendable { let chinese: String; let pinyin: String; let english: String }
    struct Line: Decodable, Equatable, Sendable { let you: Bool?; let text: String; let tokens: [Reading.Token] }
    let with: String
    let english: String
    let words: [Word]
    let lines: [Line]
    let note: String?
    let gained: Int
    let cap: Int
}

/// An idiom-chain duel, as the engine's StartDuel()/DuelPlay() report it.
struct IdiomDuel: Decodable, Equatable, Sendable {
    struct Idiom: Decodable, Equatable, Sendable { let text: String; let pinyin: String; let meaning: String }
    let with: String
    let english: String
    let chain: [String]
    let last: Idiom?
    let lives: Int
    let maxLives: Int
    let links: Int
    let toWin: Int
    let hint: Idiom?
    let won: Bool?
    let over: Bool?
    let pay: Int
    let note: String?
}

/// A round of the character forge, as the engine's StartForge()/ForgePick() report it.
struct Forge: Decodable, Equatable, Sendable {
    struct Material: Decodable, Equatable, Sendable { let name: String; let english: String }
    let state: String // forging, struck or empty
    let n: Int
    let of: Int
    let pinyin: String?
    let english: String?
    let slots: Int
    let picked: [String]
    let tray: [String]
    let chinese: String?
    let parts: [String]?
    let right: Bool?
    let earned: Material?
    let radical: String?
    let note: String?
}

/// The party, the duel and the forge, by the Mac's rules. Claude comes
/// through the game's server with this iPhone's session, never a key on
/// the phone; signed out, the engine says so plainly.
extension Engine {
    /// The server and this device's session token ("" when signed out, or
    /// when the learner hasn't turned Claude on).
    nonisolated static var session: (server: String, token: String) { (Account.server, ClaudeConsent.given ? Account.storedToken() ?? "" : "") }

    func party() async throws -> Party { try await decode(Party.self) { h, e in h.core.party(e) } }

    func bondScene(_ name: String, _ n: Int) async throws -> BondScene {
        try await decode(BondScene.self) { h, e in h.core.bondScene(name, n: n, error: e) }
    }

    func startTalk(_ name: String) async throws -> PartyTalk {
        try await decode(PartyTalk.self) { h, e in
            let s = Self.session
            return h.core.startTalk(s.server, token: s.token, name: name, error: e)
        }
    }

    func talkSay(_ text: String) async throws -> PartyTalk {
        try await decode(PartyTalk.self) { h, e in
            let s = Self.session
            return h.core.talkSay(s.server, token: s.token, text: text, error: e)
        }
    }

    func endTalk() async { try? await call { h in h.core.endTalk() } }

    func startDuel(_ name: String) async throws -> IdiomDuel {
        try await decode(IdiomDuel.self) { h, e in
            let s = Self.session
            return h.core.startDuel(s.server, token: s.token, name: name, error: e)
        }
    }

    /// Plays the idiom typed, or asks for a hint (nil).
    func duel(play typed: String?) async throws -> IdiomDuel {
        try await decode(IdiomDuel.self) { h, e in
            let s = Self.session
            if let typed { return h.core.duelPlay(s.server, token: s.token, typed: typed, error: e) }
            return h.core.duelHint(s.server, token: s.token, error: e)
        }
    }

    func endDuel() async throws { try await call { h in try h.core.endDuel() } }

    func startForge() async throws -> Forge {
        // UI tests, with no server to ask for parts, forge a few known characters.
        let sample = ProcessInfo.processInfo.arguments.contains("-forge-sample")
        return try await decode(Forge.self) { h, e in
            if sample { h.core.forgeSample(true) }
            let s = Self.session
            return h.core.startForge(s.server, token: s.token, error: e)
        }
    }

    enum ForgeMove: Sendable { case pick(Int), undo, strike, next }

    func forge(_ move: ForgeMove) async throws -> Forge {
        try await decode(Forge.self) { h, e in
            switch move {
            case .pick(let i): return h.core.forgePick(i, error: e)
            case .undo: return h.core.forgeUndo(e)
            case .strike: return h.core.forgeStrike(e)
            case .next:
                let s = Self.session
                return h.core.forgeNext(s.server, token: s.token, error: e)
            }
        }
    }

    func endForge() async throws { try await call { h in try h.core.endForge() } }

    /// Early learners (level 10 and under) see pinyin and English from the start.
    var early: Bool {
        if case .ready(let camp) = status { return camp.level <= 10 }
        return true
    }
}
