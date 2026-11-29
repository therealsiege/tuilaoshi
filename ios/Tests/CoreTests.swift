import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The Go engine, called from Swift in the iOS simulator: open a wiki,
/// list due cards, record a review, and see the progress kept.
final class CoreTests: XCTestCase {
    func testTheEngineReviewsACardOnIOS() throws {
        let bundle = Bundle(for: CoreTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)

        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        defer { try? core.close() }

        var due = 0
        try core.dueCount(&due)
        XCTAssertEqual(due, 1)

        let list = core.dueCards(10, error: &error)
        XCTAssertNil(error)
        struct Card: Decodable { let id: String; let chinese: String }
        let cards = try JSONDecoder().decode([Card].self, from: Data(list.utf8))
        XCTAssertEqual(cards.first?.chinese, "书")

        _ = core.review(cards[0].id, rating: 2, error: &error)
        XCTAssertNil(error)
        try core.dueCount(&due)
        XCTAssertEqual(due, 0)
        XCTAssertTrue(FileManager.default.fileExists(atPath: progress.appendingPathComponent("progress.db").path))
    }
}

/// The gentle start, from Swift: new words come at the day's allowance,
/// and studying ahead brings more.
final class GentleStartTests: XCTestCase {
    func testNewWordsComeAtTheDailyAllowance() throws {
        let bundle = Bundle(for: GentleStartTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        defer { try? core.close() }

        // No new words a day: the fixture's one card, never reviewed, waits.
        var settings = try JSONDecoder().decode(AppSettings.self, from: Data(core.settings(&error).utf8))
        XCTAssertEqual(settings.newWords, 10, "ten new words a day by default")
        settings.newWords = 0
        try core.saveSettings(String(decoding: try JSONEncoder().encode(settings), as: UTF8.self))
        var due = -1
        try core.dueCount(&due)
        XCTAssertEqual(due, 0)

        try core.studyAhead()
        try core.dueCount(&due)
        XCTAssertEqual(due, 1)
        let cards = try JSONDecoder().decode([Card].self, from: Data(core.dueCards(1, error: &error).utf8))
        XCTAssertEqual(cards.first?.new, true)
        XCTAssertEqual(cards.first?.pinyin, "shū")
    }
}

/// The journey's content, embedded in the Go engine, loads on iOS.
final class ContentTests: XCTestCase {
    func testTheEmbeddedContentLoads() throws {
        var error: NSError?
        let today = MobileToday(&error)
        XCTAssertNil(error)
        struct Today: Decodable { let term: String; let tribulations: Int }
        let t = try JSONDecoder().decode(Today.self, from: Data(today.utf8))
        XCTAssertEqual(t.tribulations, 81)
        XCTAssertFalse(t.term.isEmpty)
    }
}

/// Camp's numbers come back from Go in the shape the app reads.
final class CampTests: XCTestCase {
    func testCampDecodesForANewPilgrim() async throws {
        let bundle = Bundle(for: CampTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        defer { try? core.close() }

        let camp = try await Engine.camp(CoreHandle(core))
        XCTAssertEqual(camp.due, 1)
        XCTAssertEqual(camp.party, ["唐僧"])
        XCTAssertEqual(camp.stage?.number, 1)
        XCTAssertFalse(camp.term.isEmpty)
    }
}

/// A town comes back from Go in the shape the app reads, and its notice
/// board pays a right answer once, by the Mac's rules.
final class TownTests: XCTestCase {
    func testATownOpensOnceTheRoadReachesItAndPaysARightAnswer() throws {
        let bundle = Bundle(for: TownTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        defer { try? core.close() }
        func decoded<T: Decodable>(_: T.Type, _ json: String) throws -> T {
            XCTAssertNil(error)
            return try JSONDecoder().decode(T.self, from: Data(json.utf8))
        }

        var towns = try decoded([TownEntry].self, core.towns(&error))
        XCTAssertEqual(towns.first?.id, "changan")
        XCTAssertEqual(towns.first?.reached, false, "a new pilgrim hasn't reached Chang'an")
        try core.reachStage(12)
        towns = try decoded([TownEntry].self, core.towns(&error))
        XCTAssertEqual(towns.first?.reached, true)

        let town = try decoded(TownState.self, core.town("changan", error: &error))
        XCTAssertEqual(town.name, "长安")
        XCTAssertEqual(town.tongqian, 0)
        XCTAssertEqual(town.stone, "closed")
        let baker = try XCTUnwrap(town.quests.first { $0.id == "changan-baker" })
        XCTAssertEqual(baker.kind, "read")

        let notice = try decoded(QuestNotice.self, core.openQuest("changan", questID: baker.id, error: &error))
        XCTAssertEqual(notice.choices?.count, 4)
        XCTAssertNil(notice.english, "a reading request's English comes with the answer")
        let answer = try decoded(QuestAnswer.self, core.answerQuest("changan", questID: baker.id, choice: "三十个铜钱", error: &error))
        XCTAssertTrue(answer.correct)
        XCTAssertEqual(answer.pay, 20)
        XCTAssertEqual(try decoded(TownState.self, core.town("changan", error: &error)).tongqian, 20)

        let buy = try decoded(PurchaseAsk.self, core.openPurchase("changan", sandals: false, error: &error))
        XCTAssertTrue(buy.choices.contains("包"))
        XCTAssertTrue(buy.asked.contains("___"))
    }
}

/// Sync and export, called from Swift the way the app calls them.
final class SyncTests: XCTestCase {
    func testThePhoneWritesItsProgressToTheSharedFolderAndExports() async throws {
        let bundle = Bundle(for: SyncTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let temp = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let progress = temp.appending(path: "progress"), shared = temp.appending(path: "iCloud"), export = temp.appending(path: "export")
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        defer { try? core.close() }

        _ = core.review("characters/shu1.md", rating: 2, error: &error)
        XCTAssertNil(error)
        try await Engine.sync(CoreHandle(core), root: shared)
        let mine = shared.appending(path: Engine.syncName)
        XCTAssertTrue(FileManager.default.fileExists(atPath: mine.appending(path: "schedules.yaml").path),
                      "\(String(describing: try? FileManager.default.contentsOfDirectory(atPath: mine.path)))")

        try await Engine.export(CoreHandle(core), to: export)
        XCTAssertFalse(try FileManager.default.contentsOfDirectory(atPath: export.path).isEmpty)
    }
}

/// Shadowing is scored by the Go engine, character by character.
final class ShadowTests: XCTestCase {
    func testALineSaidBackIsScoredByCharacter() throws {
        let r = try Shadower.score(line: "我爱你。", heard: "我爱")
        XCTAssertEqual(r.chars.map(\.char), ["我", "爱", "你"])
        XCTAssertEqual(r.chars.map(\.heard), [true, true, false])
        XCTAssertEqual(r.percent, 66)
    }
}

/// The app goes only to its learner (TestFlight), so it may carry the
/// courses and episodes he owns (wiki/private/courses, wiki/private/episodes),
/// but nothing else of the private folder, and never anyone's progress.
final class BundleTests: XCTestCase {
    func testTheAppCarriesTheCourseButNoProgress() throws {
        let wiki = try XCTUnwrap(Bundle.main.url(forResource: "wiki", withExtension: nil), "the app should carry the wiki")
        let files = FileManager.default.enumerator(at: wiki, includingPropertiesForKeys: nil)?.compactMap { $0 as? URL } ?? []
        let root = wiki.standardizedFileURL.path + "/"
        let paths = files.map { $0.standardizedFileURL.path.replacingOccurrences(of: root, with: "") }
        let privateOther = paths.filter {
            $0.hasPrefix("private/") && !$0.hasPrefix("private/courses") && !$0.hasPrefix("private/episodes")
        }
        XCTAssertEqual(privateOther, [], "only courses and episodes may ship from wiki/private")
        let media = paths.filter { ["srt", "mp3", "mp4", "m4a", "wav"].contains(($0 as NSString).pathExtension.lowercased()) }
        XCTAssertEqual(media.filter { !$0.hasPrefix("private/") }, [], "subtitles and audio ship only as the learner's own course")
        XCTAssertFalse(paths.contains { ($0 as NSString).lastPathComponent == "frequency.yaml" }, "the frequency list must not ship")
        let progress = paths.filter {
            let name = ($0 as NSString).lastPathComponent
            return name.hasPrefix("progress.db") || $0.hasPrefix("backups/") || $0.hasPrefix("saves/") || $0.contains("/saves/")
                || ["journey.yaml", "study.yaml", "word-schedule.yaml", "settings.yaml", "forge.yaml", "crash.log"].contains($0)
        }
        XCTAssertEqual(progress, [], "nobody's progress, backups or saves may ship")
    }
}
