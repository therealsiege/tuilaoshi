import XCTest
@testable import TuiLaoShi

/// A study session saves each answer once, keeps what couldn't be saved,
/// and takes a late reply only for the card that asked.
@MainActor
final class StudySessionTests: XCTestCase {
    private struct Broken: Error {}

    /// A save that waits until it is let go.
    @MainActor private final class Hold {
        private var waiting: [CheckedContinuation<Void, Never>] = []
        private var open = false
        func wait() async {
            if open { return }
            await withCheckedContinuation { waiting.append($0) }
        }
        func release() {
            open = true
            waiting.forEach { $0.resume() }
            waiting = []
        }
    }

    private func card(_ id: String) -> Card {
        Card(id: id, chinese: "书", pinyin: "shū", english: "book", examples: nil, cloze: nil, sentence: nil, new: nil)
    }

    /// A session over cards a, b and c, its first shown, saving nowhere.
    private func session(_ ids: [String] = ["a", "b", "c"]) async -> StudySession {
        let s = StudySession(mode: .production, engine: Engine(), cards: ids.map { card($0) })
        s.saveReview = { _, _ in }
        s.saveSession = { _, _ in }
        s.moreWords = {}
        await s.load()
        s.revealed = true
        return s
    }

    /// Lets the tasks started so far run until the condition holds.
    private func until(_ what: String, _ holds: () -> Bool) async {
        for _ in 0..<1000 where !holds() { await Task.yield() }
        XCTAssertTrue(holds(), what)
    }

    func testASecondRatingDuringTheSaveIsDropped() async {
        let s = await session()
        let hold = Hold()
        var saved: [String] = []
        s.saveReview = { id, _ in saved.append(id); await hold.wait() }
        let first = Task { await s.rate(2) }
        await until("the first rating is being saved") { saved.count == 1 }
        let second = Task { await s.rate(2) }
        for _ in 0..<50 { await Task.yield() }
        hold.release()
        await first.value
        await second.value
        XCTAssertEqual(saved, ["a"])
        XCTAssertEqual(s.card?.id, "b", "the next card isn't skipped")
        XCTAssertEqual(s.answers.map(\.id), ["a"])
    }

    func testLeavingDuringASaveCountsThatAnswer() async {
        let s = await session()
        await s.rate(2)
        s.revealed = true
        let hold = Hold()
        var saving = false
        s.saveReview = { _, _ in saving = true; await hold.wait() }
        var sessions: [[String]] = []
        s.saveSession = { _, answers in sessions.append(answers.map(\.id)) }
        let last = Task { await s.rate(3) }
        await until("the rating is being saved") { saving }
        await s.finish() // the screen is left
        hold.release()
        await last.value
        XCTAssertEqual(sessions, [["a", "b"]])
    }

    func testARatingThatFailsToSaveKeepsItsCard() async {
        let s = await session()
        s.saveReview = { _, _ in throw Broken() }
        await s.rate(2)
        XCTAssertNil(s.error, "the session goes on")
        XCTAssertNotNil(s.saveNote)
        XCTAssertEqual(s.card?.id, "a")
        XCTAssertTrue(s.revealed)
        XCTAssertTrue(s.answers.isEmpty)

        s.saveReview = { _, _ in }
        await s.rate(2)
        XCTAssertNil(s.saveNote)
        XCTAssertEqual(s.card?.id, "b")
    }

    func testASessionThatFailsToSaveCanBeSavedAgainOnce() async {
        let s = await session(["a"])
        s.saveSession = { _, _ in throw Broken() }
        await s.rate(2)
        XCTAssertTrue(s.done)
        XCTAssertNotNil(s.saveNote)
        XCTAssertTrue(s.unsaved)

        await s.studyAhead()
        XCTAssertEqual(s.answers.map(\.id), ["a"], "answers not yet saved aren't cleared for new words")

        var sessions: [[String]] = []
        s.saveSession = { _, answers in sessions.append(answers.map(\.id)) }
        await s.finish()
        await s.finish()
        XCTAssertNil(s.saveNote)
        XCTAssertFalse(s.unsaved)
        XCTAssertEqual(sessions, [["a"]])
    }

    func testStudyingAheadIsTimedFromItsOwnStart() async {
        let s = await session(["a"])
        var starts: [Date] = []
        s.saveSession = { started, _ in starts.append(started) }
        await s.rate(2)
        let before = Date.now
        await s.studyAhead()
        s.revealed = true
        await s.rate(2)
        XCTAssertEqual(starts.count, 2)
        XCTAssertLessThan(starts[0], before)
        XCTAssertGreaterThanOrEqual(starts.last ?? .distantPast, before)
    }

    func testStudyingAheadTwiceAtOnceAddsTheWordsOnce() async {
        let s = await session(["a"])
        await s.rate(2)
        let hold = Hold()
        var added = 0
        s.moreWords = { added += 1; await hold.wait() }
        let first = Task { await s.studyAhead() }
        await until("the words are being added") { added == 1 }
        let second = Task { await s.studyAhead() }
        for _ in 0..<50 { await Task.yield() }
        hold.release()
        await first.value
        await second.value
        XCTAssertEqual(added, 1)
    }

    func testALateFailureFromClaudeStaysOffTheNextCard() async {
        let s = await session()
        s.typed = "本"
        let hold = Hold()
        var asked = false
        s.grade = { _, _, _ in asked = true; await hold.wait(); throw Broken() }
        let ask = Task { await s.askClaude(via: ClaudeSession(server: "", token: "")) }
        await until("Claude is asked") { asked }
        await s.rate(0)
        hold.release()
        await ask.value
        XCTAssertEqual(s.card?.id, "b")
        XCTAssertNil(s.claudeNote)
        XCTAssertFalse(s.askingClaude)
    }
}
