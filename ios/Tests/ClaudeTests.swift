import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The Claude features, called from Swift the way the app calls them, with
/// the game's server stubbed on localhost.
final class ClaudeTests: XCTestCase {
    func testAChatMessageThatFailedComesBackWithWhatWasTypedSince() {
        XCTAssertEqual(ChatView.giveBack("你好", to: " \n"), "你好")
        XCTAssertEqual(ChatView.giveBack("你好", to: "还有"), "你好\n还有")
    }

    func testADiaryDateALittleAheadIsTodaysEntry() {
        let now = Date.now
        func day(_ n: Int) -> String { DiaryView.today(Calendar.current.date(byAdding: .day, value: n, to: now)!) }
        XCTAssertFalse(DiaryView.written(last: nil, now: now))
        XCTAssertFalse(DiaryView.written(last: day(-1), now: now))
        XCTAssertTrue(DiaryView.written(last: day(0), now: now))
        XCTAssertTrue(DiaryView.written(last: day(1), now: now), "written when the engine kept UTC days")
        XCTAssertFalse(DiaryView.written(last: day(30), now: now), "a wrong clock closes nothing")
    }

    private func openCore() throws -> (MobileCore, CoreHandle) {
        let bundle = Bundle(for: ClaudeTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        MobileSetTimeZone(TimeZone.current.identifier, nil) // as Engine does
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        return (core, CoreHandle(core))
    }

    func testADiaryEntryIsGradedThroughTheServerAndKept() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "SCORE: 2\nFEEDBACK: 很好，很自然。")
        let grade = try Engine.writeDiary(h, via: ClaudeSession(server: server.url, token: "tok"), text: "今天我们走了很远。我很累，可是很高兴。")
        XCTAssertTrue(grade.kept)
        XCTAssertEqual(grade.score, 2)
        XCTAssertEqual(grade.feedback, "很好，很自然。")
        XCTAssertTrue(server.bodies.first?.contains("第1天") ?? false, "graded with the Mac's task")
        XCTAssertFalse(server.bodies.first?.contains("\"model\"") ?? true, "the server picks the model")

        var error: NSError?
        let json = core.diary(&error)
        XCTAssertNil(error)
        let entries = try JSONDecoder().decode([DiaryEntry].self, from: Data(json.utf8))
        XCTAssertEqual(entries.map(\.score), [2])
        XCTAssertEqual(entries.first?.date, DiaryView.today())
    }

    func testOverTheCapTheGazetteFallsBackToTheClerkAndSaysWhy() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "", status: 429)
        let issue = try Engine.claudeGazette(h, via: ClaudeSession(server: server.url, token: "tok"))
        XCTAssertEqual(issue.byHand, true)
        XCTAssertFalse(issue.text.isEmpty)
        let missed = try XCTUnwrap(issue.missed)
        XCTAssertTrue(ClaudeTrouble.explain(message: missed).contains("used up"), missed)
        XCTAssertTrue(WritingView.byHandNote(missed: missed).contains("used up"))
    }

    func testClaudeWritesTheGazetteWhenItCan() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "TEXT: 本报讯：一行继续西行。\nENGLISH: Our report: the party went on west.")
        let issue = try Engine.claudeGazette(h, via: ClaudeSession(server: server.url, token: "tok"))
        XCTAssertEqual(issue.text, "本报讯：一行继续西行。")
        XCTAssertNotEqual(issue.byHand, true)
        XCTAssertNil(issue.missed)
    }

    func testTheStorytellerTellsAChapterToRead() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "TITLE: 石猴出世\nTEXT: 花果山上有一块石头。石头里出来一只猴子。\nENGLISH: A monkey is born.\nQ: 猴子从哪里来？ | 石头 | 水 | 天")
        let ch = try Engine.tellChapter(h, via: ClaudeSession(server: server.url, token: "tok"))
        XCTAssertEqual(ch.id, "story:1")
        var error: NSError?
        let shelf = try JSONDecoder().decode(StoryShelf.self, from: Data(core.storyteller(&error).utf8))
        XCTAssertEqual(shelf.chapters.map(\.number), [1])
        XCTAssertFalse(shelf.canTell, "one chapter a day")
        let reading = try JSONDecoder().decode(Reading.self, from: Data(core.reading(ch.id, error: &error).utf8))
        XCTAssertNil(error)
        XCTAssertEqual(reading.title, "说书人 第1回 石猴出世")
        XCTAssertEqual(reading.lines.count, 3)
    }

    func testClaudeGradesAnAnswerThatIsntExact() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "CORRECT: true\nSCORE: 5\nFEEDBACK: 对！")
        let grade = try Engine.gradeAnswer(h, via: ClaudeSession(server: server.url, token: "tok"), card: "characters/shu1.md", answer: "書", mode: "production")
        XCTAssertTrue(grade.correct)
        XCTAssertEqual(grade.rating, 3)
        XCTAssertTrue(server.bodies.first?.contains("書") ?? false)
    }

    func testTheTutorAnswersWithPinyinOverItsChinese() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "很好！我们读书吧。\nBook is 书 (shū).")
        let r = try Engine.chat(h, via: ClaudeSession(server: server.url, token: "tok"),
                                history: [ChatTurn(role: "user", content: "你好"), ChatTurn(role: "assistant", content: "你好！")],
                                message: "我想读书")
        XCTAssertEqual(r.spoken, "很好！我们读书吧。")
        XCTAssertEqual(r.lines.count, 2)
        let shu = r.lines[0].tokens.first { $0.text == "书" }
        XCTAssertEqual(shu?.pinyin, "shū")
        XCTAssertEqual(r.lines[0].tokens.first?.pinyin, "hěn", "a common character is read too")
        let body = try XCTUnwrap(server.bodies.first)
        XCTAssertTrue(body.contains("Mandarin Chinese tutor"), "the Mac's tutor prompt")
        XCTAssertTrue(body.contains("我想读书"))
    }

    func testSparringOpensAndJudgesAnIdiom() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let server = try StubServer(reply: "VALID: yes\nNOTE: Go on.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: 发扬光大 | fā yáng guāng dà | to carry forward")
        let s = ClaudeSession(server: server.url, token: "tok")
        let d = try Engine.sparStart(h, via: s, companion: "孙悟空")
        XCTAssertEqual(d.last.text, "发扬光大")
        XCTAssertEqual(d.lives, Duel.lives)
        XCTAssertThrowsError(try Engine.sparPlay(h, via: s, duel: d.json, idiom: "意气"))
        XCTAssertEqual(server.bodies.count, 1, "a two-character idiom isn't sent")
        let next = try Engine.sparPlay(h, via: s, duel: d.json, idiom: "意气风发")
        XCTAssertEqual(next.links, 1)
        XCTAssertEqual(next.chain.count, 3)
    }

    func testForbiddenAndOfflineSpendNothingAndSayWhy() throws {
        let (core, h) = try openCore()
        defer { try? core.close() }
        let forbidden = try StubServer(reply: "", status: 403)
        XCTAssertThrowsError(try Engine.chat(h, via: ClaudeSession(server: forbidden.url, token: "tok"), history: [], message: "你好")) {
            XCTAssertTrue(ClaudeTrouble.explain($0).contains("invited accounts"), $0.localizedDescription)
        }
        XCTAssertThrowsError(try Engine.chat(h, via: ClaudeSession(server: "http://127.0.0.1:1", token: "tok"), history: [], message: "你好")) {
            XCTAssertTrue(ClaudeTrouble.explain($0).contains("offline"), $0.localizedDescription)
        }
        let stub = try StubServer(reply: "x")
        XCTAssertThrowsError(try Engine.chat(h, via: ClaudeSession(server: stub.url, token: ""), history: [], message: "你好"))
        XCTAssertThrowsError(try Engine.chat(h, via: ClaudeSession(server: stub.url, token: "tok"), history: [], message: "  "))
        XCTAssertTrue(stub.bodies.isEmpty, "signed out or empty, nothing reaches the server")
    }

    func testTroubleIsExplained() {
        XCTAssertTrue(ClaudeTrouble.explain(message: "today's Claude limit on the game's server is reached (x)").contains("midnight UTC"))
        XCTAssertTrue(ClaudeTrouble.explain(message: "the game's server didn't accept this device's sign-in; sign in again").contains("Settings"))
        XCTAssertTrue(ClaudeTrouble.explain(message: "boom").hasPrefix("Couldn't reach Claude"))
    }
}
