import Foundation
import TuiLaoShiCore

/// Camp's numbers, as the Go engine's Camp() reports them.
struct Camp: Decodable, Equatable {
    struct Stage: Decodable, Equatable {
        let number: Int
        let name: String
        let english: String
        let location: String
        let region: String
        let demon: String
        let demonEnglish: String
    }

    let due: Int
    /// Of those due, the new words still to learn today (the gentle start).
    let newLeft: Int?
    let streak: Int
    let tongqian: Int
    let yuanbao: Int
    let rank: String
    let rankEnglish: String
    let rankLevel: Int
    let level: Int
    let bosses: Int // defeated
    let learned: Int
    let mastered: Int
    let stage: Stage?
    let party: [String]
    let term: String
    let termEnglish: String
}

extension Camp {
    /// A boss defeated, a rank or a level gained since camp last read, as
    /// the Mac celebrates. A rank lost (a mastered word failed) is none.
    func risesFrom(_ was: Camp) -> Bool {
        bosses > was.bosses || rankLevel > was.rankLevel || level > was.level
    }
}

/// The learner's settings as the engine's Settings() reports them.
struct AppSettings: Codable, Equatable, Sendable {
    var speech: Bool
    var effects: Bool
    var toneColours: Bool
    var reviewChunk: Int
    var newWords: Int
    var difficulty: String
    var scheduler: String

    /// Makes sound, display and study follow these settings.
    @MainActor func apply() {
        // Test runs launch with -quiet, so they never sound on the Mac.
        let quiet = ProcessInfo.processInfo.arguments.contains("-quiet")
        SoundSettings.voices = speech && !quiet
        SoundSettings.cues = effects && !quiet
        SoundSettings.toneColours = toneColours
        StudySession.size = reviewChunk
    }
}

/// Camp's Today panel, as the engine's CampToday() reports it.
struct Today: Decodable, Equatable, Sendable {
    struct Bounty: Decodable, Equatable, Sendable { let text: String; let have: Int; let target: Int; let pay: Int; let done: Bool }
    struct Festival: Decodable, Equatable, Sendable { let name: String; let english: String; let on: Bool; let days: Int }
    struct Term: Decodable, Equatable, Sendable { let name: String; let english: String; let text: String; let starts: Bool; let weather: String }
    let reviewed: Int
    let correct: Int
    let dailyGoal: Int
    let bounties: [Bounty]
    let shields: Int
    let festival: Festival?
    let term: Term
    let missed: Int
    let demonWakes: Int
}

/// The Go engine's handle. Go guards its own state, so the handle may be
/// used from any thread.
final class CoreHandle: @unchecked Sendable {
    let core: MobileCore
    init(_ core: MobileCore) { self.core = core }
}

/// The Go engine with the bundled wiki and the app's own progress. All
/// calls into Go run off the main thread.
@MainActor @Observable
final class Engine {
    enum Status: Equatable {
        case opening
        case ready(Camp)
        case failed(String)
    }

    /// How progress last synced with the other devices.
    enum SyncState: Equatable {
        case never
        case off(String)  // sync isn't available, and why
        case synced(Date)
        case failed(String)
    }

    private(set) var status = Status.opening
    private(set) var sync = SyncState.never
    /// The course download (Content.swift).
    var content = ContentState.idle
    private(set) var handle: CoreHandle?

    init() {}

    /// An engine over a core already open, for unit tests: nothing is
    /// opened from the bundle, synced or downloaded.
    init(opened core: MobileCore) { handle = CoreHandle(core) }

    /// This device's name among the synced ones.
    nonisolated static let syncName = "iphone"

    /// Opens the wiki bundled in the app, keeping progress in Application Support.
    func open() async {
        guard let wiki = Bundle.main.url(forResource: "wiki", withExtension: nil) else {
            status = .failed("The app has no wiki in it.")
            return
        }
        let progress = URL.applicationSupportDirectory
        // UI tests start from a new pilgrim's progress.
        if ProcessInfo.processInfo.arguments.contains("-fresh-progress") {
            try? FileManager.default.removeItem(at: progress)
        }
        do {
            handle = try await Self.open(wiki: wiki, progress: progress)
            // UI tests that need a town or a later tribulation start the fresh
            // journey further on (-reach-stage 12, 20).
            let args = ProcessInfo.processInfo.arguments
            if args.contains("-fresh-progress"), let i = args.firstIndex(of: "-reach-stage"), i + 1 < args.count, let n = Int(args[i + 1]) {
                try await call { try $0.core.reachStage(n) }
            }
            // UI tests that need a grammar gate stand by the first lair.
            if args.contains("-fresh-progress"), args.contains("-at-lair") {
                try await call { try $0.core.standAtLair() }
            }
            // UI tests meet a soldier on every step onto wild ground.
            if args.contains("-force-encounter") { handle?.core.forceEncounters(true) }
            // UI tests fix which villager is the Fiery Eyes demon (-rumour-demon N, Debug only).
            if let d = Account.testArgument("-rumour-demon"), let n = Int(d) { handle?.core.setRumourDemon(n) }
            if args.contains("-boss-first") { handle?.core.bossFirst(true) }
            // UI tests hear and answer a chapter the storyteller told without Claude.
            if args.contains("-fresh-progress"), args.contains("-story-sample") {
                try await call { try $0.core.tellSampleChapter() }
            }
            _ = try? await settings()
            await syncNow()
            await refresh()
            await downloadContent()
        } catch {
            status = .failed("Couldn't open the journey: \(error.localizedDescription)")
        }
    }

    /// Reloads camp's numbers.
    func refresh() async {
        guard let handle else { return }
        do {
            let camp = try await Self.camp(handle)
            if case .ready(let was) = status, camp.risesFrom(was) { Cue.levelUp.play() }
            status = .ready(camp)
        } catch {
            status = .failed("Couldn't read camp: \(error.localizedDescription)")
        }
    }

    /// Merges the other devices' progress in and sends this one's out,
    /// through the game's own server once signed in. Until then progress
    /// stays on this iPhone.
    func syncNow() async {
        guard let handle else { return }
        let server = Account.server
        guard !server.isEmpty, let token = Account.storedToken() else {
            sync = .off(server.isEmpty
                ? "Sync comes with the game's server, which isn't set up yet. Progress is kept on this iPhone."
                : "Sign in (Settings) to sync with your other devices. Progress is kept on this iPhone.")
            return
        }
        do {
            try await Task.detached { try handle.core.sync(withServer: server, token: token, device: Self.syncName) }.value
            sync = .synced(.now)
            await refresh()
        } catch {
            sync = .failed("Couldn't sync: \(error.localizedDescription)")
        }
    }

    /// The learner's settings, shared with the Mac.
    func settings() async throws -> AppSettings {
        let s: AppSettings = try await call { h in
            var error: NSError?
            let json = h.core.settings(&error)
            if let error { throw error }
            return try JSONDecoder().decode(AppSettings.self, from: Data(json.utf8))
        }
        s.apply()
        return s
    }

    /// Saves the learner's settings and applies them at once.
    func saveSettings(_ s: AppSettings) async throws {
        let json = String(decoding: try JSONEncoder().encode(s), as: UTF8.self)
        try await call { h in try h.core.saveSettings(json) }
        s.apply()
    }

    /// Guanyin's latest letter, or nil before a week with reviews.
    func letter() async throws -> Writing? { try await decode(Writing?.self) { h, e in h.core.letter(e) } }

    /// This week's court gazette.
    func gazette() async throws -> Writing? { try await decode(Writing?.self) { h, e in h.core.gazette(e) } }

    /// The travel diary, newest first.
    func diary() async throws -> [DiaryEntry] { try await decode([DiaryEntry].self) { h, e in h.core.diary(e) } }

    /// The spider's web around a word ("" for the weakest).
    func spiderWeb(_ word: String) async throws -> SpiderWeb { try await decode(SpiderWeb.self) { h, e in h.core.spiderWeb(word, error: e) } }

    /// The cards a walk of the web from a word revives.
    func walkWeb(_ word: String) async throws -> [Card] { try await decode([Card].self) { h, e in h.core.walkWeb(word, error: e) } }

    /// The region the pilgrim walks, and where they stand.
    func road() async throws -> RoadMap { try await decode(RoadMap.self) { h, e in h.core.road(e) } }

    /// Walks one cell, by the Mac's rules, and says what came of it. Signed
    /// in, a grammar gate met ends with a sentence Claude grades.
    func step(dx: Int, dy: Int) async throws -> StepOutcome {
        try await decode(StepOutcome.self) { h, e in
            h.core.setGrading(!Self.session.token.isEmpty)
            return h.core.step(dx, dy: dy, error: e)
        }
    }

    /// The trail: the day, supplies, party and HP.
    func trail() async throws -> Trail { try await decode(Trail.self) { h, e in h.core.trail(e) } }

    /// Changes the pace, the rations, or rests a day; returns the trail.
    func trail(_ change: TrailChange) async throws -> Trail {
        try await decode(Trail.self) { h, e in
            switch change {
            case .pace: h.core.nextPace(e)
            case .rations: h.core.nextRations(e)
            case .rest: h.core.rest(e)
            }
        }
    }

    /// Meets the open event or crossing by a choice.
    func choose(_ i: Int) async throws -> RoadEvent { try await decode(RoadEvent.self) { h, e in h.core.choose(i, error: e) } }

    /// Answers the overheard demons.
    func answer(_ i: Int) async throws -> RoadPlot { try await decode(RoadPlot.self) { h, e in h.core.answer(i, error: e) } }

    /// Lays a gate's tile, by its position as shown, or takes the last back (nil).
    func lay(_ tile: Int?) async throws -> RoadGate {
        try await decode(RoadGate.self) { h, e in
            if let tile { h.core.layTile(tile, error: e) } else { h.core.undoTile(e) }
        }
    }

    /// Offers the gate's typed sentence for Claude to grade.
    func gateWrite(_ text: String) async throws -> RoadGate {
        try await decode(RoadGate.self) { h, e in
            let s = Self.session
            return h.core.gateWrite(s.server, token: s.token, text: text, error: e)
        }
    }

    /// Lays tiles for the typed round, when Claude can't grade it.
    func gateTilesInstead() async throws -> RoadGate { try await decode(RoadGate.self) { h, e in h.core.gateTilesInstead(e) } }

    /// Closes what the road brought (crossing once chosen) and says where the pilgrim stands.
    func walkOn() async throws -> StepOutcome { try await decode(StepOutcome.self) { h, e in h.core.walk(on: e) } }

    /// My progress.
    func progress() async throws -> ProgressReport { try await decode(ProgressReport.self) { h, e in h.core.progress(e) } }

    /// Calls a JSON-returning engine method off the main thread and decodes it.
    func decode<T: Decodable & Sendable>(_: T.Type, _ get: @Sendable @escaping (CoreHandle, NSErrorPointer) -> String) async throws -> T {
        try await call { h in
            var error: NSError?
            let json = get(h, &error)
            if let error { throw error }
            return try JSONDecoder().decode(T.self, from: Data(json.utf8))
        }
    }

    /// Camp's Today panel.
    func today() async throws -> Today {
        try await call { h in
            var error: NSError?
            let json = h.core.campToday(&error)
            if let error { throw error }
            return try JSONDecoder().decode(Today.self, from: Data(json.utf8))
        }
    }

    /// The readings and journey episodes reached so far.
    func readings() async throws -> [ReadingItem] {
        try await call { h in
            var error: NSError?
            let json = h.core.readings(&error)
            if let error { throw error }
            return try JSONDecoder().decode([ReadingItem].self, from: Data(json.utf8))
        }
    }

    /// One reading, split into glossed words.
    func reading(_ id: String) async throws -> Reading {
        try await call { h in
            var error: NSError?
            let json = h.core.reading(id, error: &error)
            if let error { throw error }
            return try JSONDecoder().decode(Reading.self, from: Data(json.utf8))
        }
    }

    /// Sends a word met in reading back for review; false when it isn't in the decks.
    func markUnknown(_ word: String) async throws -> Bool {
        try await call { h in
            var ok: ObjCBool = false
            try h.core.markUnknown(word, ret0_: &ok)
            return ok.boolValue
        }
    }

    /// Keeps a word with its sentence as a card; false when it already has one.
    func addSentenceCard(_ word: String, pinyin: String, english: String, line: String) async throws -> Bool {
        try await call { h in
            var ok: ObjCBool = false
            try h.core.addSentenceCard(word, pinyin: pinyin, english: english, line: line, ret0_: &ok)
            return ok.boolValue
        }
    }

    /// Runs work against the engine off the main thread.
    func call<T: Sendable>(_ work: @Sendable @escaping (CoreHandle) throws -> T) async throws -> T {
        guard let handle, !LoadHooks.fails(String(describing: T.self)) else { throw EngineError.notOpen }
        return try await Task.detached { try work(handle) }.value
    }

    /// Up to limit cards due now.
    func dueCards(limit: Int) async throws -> [Card] {
        guard let handle else { throw EngineError.notOpen }
        return try await Self.dueCards(handle, limit: limit)
    }

    /// Lets ten more new words join today's reviews.
    func studyAhead() async throws {
        try await call { try $0.core.studyAhead() }
        await refresh()
    }

    /// Saves an answer: rating 0 again, 1 hard, 2 good, 3 easy.
    func review(_ id: String, rating: Int) async throws {
        guard let handle else { throw EngineError.notOpen }
        try await Self.review(handle, id: id, rating: rating)
    }

    /// Records a finished study session for the streak and the day's stats.
    func finishSession(kind: String, started: Date, answers: [(id: String, correct: Bool, rating: Int)]) async throws {
        guard let handle else { throw EngineError.notOpen }
        let list = answers.map { ["id": $0.id, "correct": $0.correct, "rating": $0.rating] as [String: Any] }
        let json = String(decoding: try JSONSerialization.data(withJSONObject: list), as: UTF8.self)
        try await Self.finish(handle, kind: kind, started: Int64(started.timeIntervalSince1970), answers: json)
    }

    nonisolated static func dueCards(_ handle: CoreHandle, limit: Int) async throws -> [Card] {
        var error: NSError?
        let json = handle.core.dueCards(limit, error: &error)
        if let error { throw error }
        return try JSONDecoder().decode([Card].self, from: Data(json.utf8))
    }

    nonisolated static func review(_ handle: CoreHandle, id: String, rating: Int) async throws {
        var error: NSError?
        _ = handle.core.review(id, rating: rating, error: &error)
        if let error { throw error }
    }

    nonisolated static func finish(_ handle: CoreHandle, kind: String, started: Int64, answers: String) async throws {
        try handle.core.finishSession(kind, started: started, answersJSON: answers)
    }

    /// Writes the progress as readable files into the app's Documents
    /// folder, which the Files app shows, and returns the folder.
    func export() async throws -> URL {
        guard let handle else { throw EngineError.notOpen }
        let stamp = Date.now.formatted(.iso8601.year().month().day())
        let dir = URL.documentsDirectory.appending(path: "Export \(stamp)")
        try await Self.export(handle, to: dir)
        return dir
    }

    /// Merges every other device's exported progress under root into this
    /// one, then writes this device's to root/syncName. The server fetches
    /// and stores the folders; the merge is the engine's.
    nonisolated static func sync(_ handle: CoreHandle, root: URL) async throws {
        try FileManager.default.createDirectory(at: root, withIntermediateDirectories: true)
        try handle.core.sync(root.path, name: syncName)
    }

    nonisolated static func export(_ handle: CoreHandle, to dir: URL) async throws {
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        try handle.core.export(dir.path)
    }

    nonisolated private static func open(wiki: URL, progress: URL) async throws -> CoreHandle {
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        MobileSetTimeZone(TimeZone.current.identifier, nil) // Go on iOS can't see the device's zone; UTC if this fails
        guard let core = MobileOpen(wiki.path, progress.path, &error) else {
            throw error ?? CocoaError(.fileReadUnknown)
        }
        return CoreHandle(core)
    }

    nonisolated static func camp(_ handle: CoreHandle) async throws -> Camp {
        var error: NSError?
        let json = handle.core.camp(&error)
        if let error { throw error }
        return try JSONDecoder().decode(Camp.self, from: Data(json.utf8))
    }
}

/// Why an engine call couldn't be made, in the learner's words.
enum EngineError: LocalizedError {
    /// The journey isn't open (it failed to open, or is still opening).
    case notOpen

    var errorDescription: String? {
        switch self {
        case .notOpen: "The journey isn't open yet. Go back to camp, and if it says why, that comes first."
        }
    }
}
