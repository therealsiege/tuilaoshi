import Foundation
import TuiLaoShiCore

/// Where Claude is reached: the game's server, signed in with this
/// device's session. No API key is ever on the phone.
struct ClaudeSession: Sendable, Equatable {
    let server: String
    let token: String
}

/// The learner's leave to send what they write to Claude, given and taken
/// back in Settings. Until it is given no Claude call leaves the phone.
enum ClaudeConsent {
    nonisolated static let key = "claude.agreed"
    nonisolated static var given: Bool { UserDefaults.standard.bool(forKey: key) }
    /// Signed in, but Claude isn't turned on.
    nonisolated static var missing: Bool { !given && Account.storedToken() != nil }
    nonisolated static let ask = "Features with Claude, Anthropic's AI model, send what you write there, and the study words that go with it, to Anthropic through the game's server. The server keeps neither your words nor the reply. Nothing is sent while this is off."
    nonisolated static let turnOn = "turn on Claude in Settings, Account and sync, to let it read what you write."
}

/// What a diary entry came to, as the engine's WriteDiary() reports it.
struct DiaryGrade: Decodable, Equatable, Sendable {
    let date: String
    let day: Int
    let text: String
    let score: Int
    let feedback: String
    let kept: Bool
    let unsaved: String? // it passed, but couldn't be kept
}

/// The storyteller's shelf, as the engine's Storyteller() reports it.
struct StoryShelf: Decodable, Equatable, Sendable {
    struct Chapter: Decodable, Equatable, Hashable, Sendable {
        let id: String
        let number: Int
        let title: String
        let date: String
        /// How many questions came with it (none before they did).
        var questions: Int? = nil
    }
    let next: Int
    let canTell: Bool
    let done: Bool
    let chapters: [Chapter]
}

/// Claude's view of an answer that wasn't exact, as GradeAnswer() reports it.
struct ClaudeGrade: Decodable, Equatable, Sendable {
    let correct: Bool
    let score: Int
    let feedback: String
    /// The rating the grade suggests: 0 again, 1 hard, 2 good, 3 easy.
    let rating: Int
}

/// Why Claude couldn't help, in words for the learner.
enum ClaudeTrouble {
    /// Signed out: what signing in would bring.
    static func signedOut(_ what: String) -> String {
        if ClaudeConsent.missing { return "\(what): \(ClaudeConsent.turnOn)" }
        return Account.server.isEmpty
            ? "\(what) comes with the game's server, which isn't set up yet."
            : "\(what): sign in (Settings), and Claude reaches you through the game's server."
    }

    /// An error from a Claude call, explained: the server's daily cap, a
    /// sign-in the server no longer takes, an account not invited, no
    /// connection, or anything else.
    static func explain(_ error: any Error) -> String { explain(message: error.localizedDescription) }

    static func explain(message: String) -> String {
        if message.contains("Claude limit") || message.contains("daily Claude limit") {
            return "Today's Claude calls on the game's server are used up. They come back at midnight UTC."
        }
        if message.contains("sign in again") {
            return "The game's server didn't accept this iPhone's sign-in. Sign out and in again in Settings."
        }
        if message.contains("invited accounts") {
            return "Claude features are for invited accounts. This one isn't on the list yet, so nothing was spent."
        }
        if message.contains("can't reach the game's server") {
            return "You're offline, or the game's server can't be reached. Nothing was spent; try again once you're connected."
        }
        if message.contains("sign in (Settings) first") {
            if ClaudeConsent.missing { return "Claude is off: \(ClaudeConsent.turnOn)" }
            return "Sign in (Settings) first: Claude comes through the game's server."
        }
        return "Couldn't reach Claude: \(message)"
    }
}

extension Account {
    /// The server and session for Claude, or nil when signed out or when the
    /// learner hasn't turned Claude on.
    var claude: ClaudeSession? {
        guard !Self.server.isEmpty, claudeAgreed, let token else { return nil }
        return ClaudeSession(server: Self.server, token: token)
    }
}

/// The Claude calls, through the game's server. Each runs off the main
/// thread; the static forms take the engine's handle, for tests.
extension Engine {
    func writeDiary(_ text: String, via s: ClaudeSession) async throws -> DiaryGrade {
        try await call { try Self.writeDiary($0, via: s, text: text) }
    }

    func claudeGazette(via s: ClaudeSession) async throws -> Writing {
        try await call { try Self.claudeGazette($0, via: s) }
    }

    func storyteller() async throws -> StoryShelf {
        try await decode(StoryShelf.self) { h, e in h.core.storyteller(e) }
    }

    func tellChapter(via s: ClaudeSession) async throws -> StoryShelf.Chapter {
        try await call { try Self.tellChapter($0, via: s) }
    }

    func gradeAnswer(card: String, answer: String, mode: StudyMode, via s: ClaudeSession) async throws -> ClaudeGrade {
        try await call { try Self.gradeAnswer($0, via: s, card: card, answer: answer, mode: mode.rawValue) }
    }

    nonisolated static func writeDiary(_ h: CoreHandle, via s: ClaudeSession, text: String) throws -> DiaryGrade {
        var e: NSError?
        let json = h.core.writeDiary(s.server, token: s.token, text: text, error: &e)
        return try decoded(json, e)
    }

    nonisolated static func claudeGazette(_ h: CoreHandle, via s: ClaudeSession) throws -> Writing {
        var e: NSError?
        let json = h.core.claudeGazette(s.server, token: s.token, error: &e)
        return try decoded(json, e)
    }

    nonisolated static func tellChapter(_ h: CoreHandle, via s: ClaudeSession) throws -> StoryShelf.Chapter {
        var e: NSError?
        let json = h.core.tellChapter(s.server, token: s.token, error: &e)
        return try decoded(json, e)
    }

    nonisolated static func gradeAnswer(_ h: CoreHandle, via s: ClaudeSession, card: String, answer: String, mode: String) throws -> ClaudeGrade {
        var e: NSError?
        let json = h.core.gradeAnswer(s.server, token: s.token, cardID: card, answer: answer, mode: mode, error: &e)
        return try decoded(json, e)
    }

    nonisolated private static func decoded<T: Decodable>(_ json: String, _ error: NSError?) throws -> T {
        if let error { throw error }
        return try JSONDecoder().decode(T.self, from: Data(json.utf8))
    }
}
