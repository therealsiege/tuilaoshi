import SwiftUI

/// A due card, as the Go engine's DueCards() reports it.
struct Card: Decodable, Identifiable, Hashable, Sendable {
    let id: String
    let chinese: String
    let pinyin: String
    let english: String
    let examples: [String]?
    let cloze: String?
    let sentence: String?
    /// A new word, first met today: its pinyin shows from the start.
    let new: Bool?
    /// character, vocabulary or grammar: a grammar card's Chinese is a
    /// pattern (Subject + 把 + Object + ...), not a word to type or hear.
    var kind: String? = nil

    var isGrammar: Bool { kind == "grammar" }
}

/// How a session asks about each card.
enum StudyMode: String, CaseIterable, Identifiable, Hashable {
    case review, recognition, production, listening, sentence, random

    var id: Self { self }

    var title: String {
        switch self {
        case .review: "复习 Review"
        case .recognition: "认读 Recognition"
        case .production: "写作 Production"
        case .listening: "听力 Listening"
        case .sentence: "造句 Sentence"
        case .random: "随机 Random Mix"
        }
    }

    var subtitle: String {
        switch self {
        case .review: "See the card, recall it, rate yourself"
        case .recognition: "See Chinese, recall the meaning"
        case .production: "See English, type the Chinese"
        case .listening: "Hear Chinese, recall what was said"
        case .sentence: "Fill the missing word in a sentence"
        case .random: "A mix of the four, a different one for each card"
        }
    }

    /// The mode a card is asked in: its own, or for the Random Mix one of
    /// the four picked by the card, so it stays put while the card is on
    /// screen. Sentence only for a card with a sentence to fill.
    func asking(_ card: Card) -> StudyMode {
        guard self == .random else { return self }
        if card.isGrammar { return .recognition }
        let modes: [StudyMode] = card.cloze == nil ? [.recognition, .production, .listening] : [.recognition, .production, .listening, .sentence]
        let n = card.id.unicodeScalars.reduce(0) { ($0 &* 31 &+ Int($1.value)) & 0xFFFF }
        return modes[n % modes.count]
    }

    /// The session kind the engine records: reviews or drills.
    var kind: String { self == .review ? "review" : "drill" }
}

/// One study session: the due cards, one at a time. Each answer is saved
/// as it is given, so leaving early keeps every answer so far; the session
/// itself is written when it ends or is left.
@MainActor @Observable
final class StudySession {
    let mode: StudyMode
    private(set) var cards: [Card] = []
    private(set) var index = 0
    private(set) var answers: [(id: String, correct: Bool, rating: Int)] = []
    private(set) var loading = true
    private(set) var error: String?
    /// Why the last rating or session wasn't saved; both can be tried again.
    private(set) var saveNote: String?
    /// A rating, the session or the next new words are being saved.
    private(set) var saving = false
    var revealed = false
    var typed = ""
    /// Claude's view of a typed answer that wasn't exact, once asked.
    private(set) var claudeGrade: ClaudeGrade?
    private(set) var askingClaude = false
    private(set) var claudeNote: String?

    private let engine: Engine
    /// The engine's calls, which a test can stand in for.
    @ObservationIgnored var saveReview: @MainActor (String, Int) async throws -> Void
    @ObservationIgnored var saveSession: @MainActor (Date, [(id: String, correct: Bool, rating: Int)]) async throws -> Void
    @ObservationIgnored var moreWords: @MainActor () async throws -> Void
    @ObservationIgnored var grade: @MainActor (Card, String, ClaudeSession) async throws -> ClaudeGrade

    private var started = Date.now
    private var finished = false
    private var left = false // the screen was left during a save

    /// Cards per session, so a big backlog comes in sittings (the
    /// learner's "words a sitting" setting).
    static var size = 20

    private let preset: [Card]?

    /// A session over the due cards, or over the given cards (a walk of
    /// the spider's web).
    init(mode: StudyMode, engine: Engine, cards: [Card]? = nil) {
        self.mode = mode
        self.engine = engine
        self.preset = cards
        saveReview = { try await engine.review($0, rating: $1) }
        saveSession = { try await engine.finishSession(kind: mode.kind, started: $0, answers: $1) }
        moreWords = { try await engine.studyAhead() }
        grade = { try await engine.gradeAnswer(card: $0.id, answer: $1, mode: mode.asking($0), via: $2) }
    }

    var card: Card? { index < cards.count ? cards[index] : nil }
    /// Answers whose session hasn't been written.
    var unsaved: Bool { !finished && !answers.isEmpty }
    var done: Bool { !loading && card == nil }

    /// For production: the typed answer is exactly the word.
    var typedRight: Bool {
        guard let card else { return false }
        let answer = Self.trimAnswer(typed)
        return !answer.isEmpty && answer == Self.trimAnswer(card.chinese)
    }

    /// A typed answer without the spaces and punctuation around it, which
    /// input methods often add (书。 「书」), as the engine's TrimAnswer does.
    nonisolated static func trimAnswer(_ s: String) -> String {
        s.trimmingCharacters(in: .whitespacesAndNewlines.union(.punctuationCharacters).union(.symbols))
    }

    /// Asks Claude about a typed answer that wasn't exact, as the Mac's
    /// drill does; its suggested rating is the learner's to take or not.
    func askClaude(via claude: ClaudeSession) async {
        guard let card, !askingClaude else { return }
        askingClaude = true
        claudeNote = nil
        defer { askingClaude = false }
        do {
            let answer = typed.trimmingCharacters(in: .whitespaces)
            let grade = try await self.grade(card, answer, claude)
            if self.card?.id == card.id { claudeGrade = grade }
        } catch {
            if self.card?.id == card.id { claudeNote = ClaudeTrouble.explain(error) }
        }
    }

    func load() async {
        if let preset {
            cards = preset
            loading = false
            return
        }
        do {
            let all = try await engine.dueCards(limit: Self.size * 3)
            // Sentence mode needs an example sentence holding the word, and
            // the typed modes a word: a grammar card's pattern stays out.
            let typed = mode == .production || mode == .listening || mode == .sentence
            let usable = all.filter { (mode != .sentence || $0.cloze != nil) && !(typed && $0.isGrammar) }
            cards = Array(usable.prefix(Self.size))
        } catch {
            self.error = "Couldn't load cards: \(error.localizedDescription)"
        }
        loading = false
    }

    /// Brings ten more new words into today and starts on them. The answers
    /// so far count as their own session, saved first.
    func studyAhead() async {
        guard !saving else { return }
        await finish()
        guard !unsaved else { return } // not saved: keep them
        saving = true
        defer { saving = false }
        do {
            try await moreWords()
        } catch {
            saveNote = "Couldn't add new words: \(error.localizedDescription)"
            return
        }
        saveNote = nil
        cards = []
        index = 0
        answers = []
        started = .now
        finished = false
        left = false
        revealed = false
        loading = true
        await load()
    }

    /// Records a rating (0 again, 1 hard, 2 good, 3 easy) and moves on. A
    /// second tap while it's being saved is dropped; a rating that can't be
    /// saved leaves its card up to be rated again.
    func rate(_ rating: Int) async {
        guard let card, revealed, !saving else { return }
        saving = true
        do {
            try await saveReview(card.id, rating)
            (rating > 0 ? Cue.right : Cue.wrong).play()
            answers.append((card.id, rating > 0, rating))
            index += 1
            revealed = false
            typed = ""
            claudeGrade = nil
            claudeNote = nil
            saveNote = nil
        } catch {
            saveNote = "Couldn't save that answer: \(error.localizedDescription)"
        }
        saving = false
        if self.card == nil || left { await finish() } // self.card: the local card is the one just rated
    }

    /// Writes the session, once, for the streak and the day's stats. Left
    /// during a rating's save, it waits for that answer; a session that
    /// can't be saved is kept, to save again.
    func finish() async {
        if saving {
            left = true
            return
        }
        left = false
        guard unsaved else { return }
        saving = true
        defer { saving = false }
        do {
            try await saveSession(started, answers)
            finished = true
            saveNote = nil
        } catch {
            saveNote = "Couldn't save this session: \(error.localizedDescription)"
            return
        }
        await engine.refresh()
    }
}

/// Picks how to study, then runs a session.
struct StudyView: View {
    @Environment(Engine.self) private var engine

    var body: some View {
        List(StudyMode.allCases) { mode in
            NavigationLink(value: mode) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(mode.title).font(.headline)
                    Text(mode.subtitle).font(.subheadline).foregroundStyle(.secondary)
                }
            }
            .accessibilityIdentifier("mode.\(mode.rawValue)")
        }
        .navigationTitle("复习 Study")
        .navigationDestination(for: StudyMode.self) { SessionView(session: StudySession(mode: $0, engine: engine)) }
    }
}
