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
struct SparPartner: Decodable, Equatable, Hashable, Identifiable, Sendable {
    var id: String { name }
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

/// The tutor chat through the game's server, and who to spar with.
extension Engine {
    func chat(_ message: String, after history: [ChatTurn], via s: ClaudeSession) async throws -> ChatReply {
        try await call { try Self.chat($0, via: s, history: history, message: message) }
    }

    func sparPartners() async throws -> [SparPartner] {
        try await decode([SparPartner].self) { h, e in h.core.sparPartners(e) }
    }

    nonisolated static func chat(_ h: CoreHandle, via s: ClaudeSession, history: [ChatTurn], message: String) throws -> ChatReply {
        let turns = String(decoding: try JSONEncoder().encode(history), as: UTF8.self)
        var e: NSError?
        let json = h.core.chat(s.server, token: s.token, historyJSON: turns, message: message, error: &e)
        if let e { throw e }
        return try JSONDecoder().decode(ChatReply.self, from: Data(json.utf8))
    }
}
