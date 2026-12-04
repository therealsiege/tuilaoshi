import Foundation
import TuiLaoShiCore

/// A turn of the tutor chat, as sent back to the engine's Chat().
struct ChatTurn: Codable, Equatable, Sendable {
    let role: String
    let content: String
}

/// The tutor's answer, as Chat() reports it: the reply, its Chinese for
/// the voice, and its lines split into glossed words.
struct ChatReply: Decodable, Sendable {
    let reply: String
    let spoken: String
    let lines: [Reading.Line]
}

/// A companion to spar with, as SparPartners() lists them.
struct SparPartner: Decodable, Equatable, Hashable, Sendable {
    let name: String
    let english: String
    let joined: Bool
    /// Why they can't duel yet.
    let why: String?
}

/// An idiom, read and glossed by the referee.
struct Idiom: Codable, Equatable, Sendable {
    let text: String
    let pinyin: String
    let meaning: String
}

/// An idiom-chain duel, as SparStart() and SparPlay() report it. The
/// engine's own JSON is kept to pass back for the next move.
struct Duel: Decodable, Equatable, Sendable {
    let with: String
    let chain: [String]
    let last: Idiom
    let lives: Int
    let links: Int
    let hint: Idiom?
    let won: Bool
    let over: Bool
    let note: String
    /// Why the duel's ending couldn't be saved; SparEnd tries again.
    var saveError: String?
    var json = ""

    enum CodingKeys: String, CodingKey { case with, chain, last, lives, links, hint, won, over, note, saveError }

    /// The engine's rules (internal/camp/duel.go): three lives, six links win.
    static let lives = 3
    static let links = 6
    static let winPay = 20

    static func decoded(_ json: String) throws -> Duel {
        var d = try JSONDecoder().decode(Duel.self, from: Data(json.utf8))
        d.json = json
        return d
    }
}

/// The tutor chat and sparring, through the game's server.
extension Engine {
    func chat(_ message: String, after history: [ChatTurn], via s: ClaudeSession) async throws -> ChatReply {
        try await call { try Self.chat($0, via: s, history: history, message: message) }
    }

    func sparPartners() async throws -> [SparPartner] {
        try await decode([SparPartner].self) { h, e in h.core.sparPartners(e) }
    }

    func sparStart(with companion: String, via s: ClaudeSession) async throws -> Duel {
        try await call { try Self.sparStart($0, via: s, companion: companion) }
    }

    func sparPlay(_ idiom: String, in duel: Duel, via s: ClaudeSession) async throws -> Duel {
        try await call { try Self.sparPlay($0, via: s, duel: duel.json, idiom: idiom) }
    }

    func sparHint(in duel: Duel, via s: ClaudeSession) async throws -> Duel {
        try await call { h in
            var e: NSError?
            let json = h.core.sparHint(s.server, token: s.token, duelJSON: duel.json, error: &e)
            if let e { throw e }
            return try Duel.decoded(json)
        }
    }

    /// Saves a duel left before it was over, or one whose ending couldn't be saved.
    func sparEnd(_ duel: Duel) async throws {
        try await call { try $0.core.sparEnd(duel.json) }
    }

    nonisolated static func chat(_ h: CoreHandle, via s: ClaudeSession, history: [ChatTurn], message: String) throws -> ChatReply {
        let turns = String(decoding: try JSONEncoder().encode(history), as: UTF8.self)
        var e: NSError?
        let json = h.core.chat(s.server, token: s.token, historyJSON: turns, message: message, error: &e)
        if let e { throw e }
        return try JSONDecoder().decode(ChatReply.self, from: Data(json.utf8))
    }

    nonisolated static func sparStart(_ h: CoreHandle, via s: ClaudeSession, companion: String) throws -> Duel {
        var e: NSError?
        let json = h.core.sparStart(s.server, token: s.token, companion: companion, error: &e)
        if let e { throw e }
        return try Duel.decoded(json)
    }

    nonisolated static func sparPlay(_ h: CoreHandle, via s: ClaudeSession, duel: String, idiom: String) throws -> Duel {
        var e: NSError?
        let json = h.core.sparPlay(s.server, token: s.token, duelJSON: duel, idiom: idiom, error: &e)
        if let e { throw e }
        return try Duel.decoded(json)
    }
}
