import SQLite3
import TuiLaoShiCore
import XCTest
@testable import TuiLaoShi

/// Every engine read the app makes without the game's server, called on a
/// journey well under way and decoded with the app's own types. A field
/// renamed or retyped in Go fails here instead of breaking a screen at run
/// time: a required one fails to decode, and an optional one, or a list's
/// own fields, comes back empty, which `mayBeEmpty` doesn't allow.
@MainActor
final class DecodeContractTests: XCTestCase {
    /// What this journey leaves empty, by read and field ([] is a list's
    /// element). Anything else empty means the app no longer reads it.
    private let mayBeEmpty: Set<String> = [
        // A note, an error or what an action did: nothing has been done.
        "collection.note", "collection.noteErr", "collection.paid", "gazette.missed", "letter.byHand", "letter.missed",
        "levelCheck.saveError", "levelCheckAsking.saveError", "mockTest.saveError", "mockTestSitting.saveError",
        "shrine.coins", "shrine.note", "shrine.noteErr", "trail.note",
        // The check and the mock test before they are sat, and while the first item is asked.
        "levelCheck.chinese", "levelCheck.choices", "levelCheck.estimate", "levelCheck.finished", "levelCheck.known",
        "levelCheck.last", "levelCheck.level", "levelCheck.pinyin", "levelCheck.prompt", "levelCheck.results",
        "levelCheckAsking.estimate", "levelCheckAsking.finished", "levelCheckAsking.known", "levelCheckAsking.last",
        "levelCheckAsking.results", "mockTest.done", "mockTest.item", "mockTest.last", "mockTest.level", "mockTest.most",
        "mockTest.number", "mockTest.of", "mockTest.passMark", "mockTest.passed", "mockTest.past", "mockTest.secondsLeft",
        "mockTest.section", "mockTest.sections", "mockTest.total", "mockTest.verdict", "mockTestSitting.done",
        "mockTestSitting.item.placed", "mockTestSitting.item.sentence", "mockTestSitting.item.text",
        "mockTestSitting.item.tilePinyin", "mockTestSitting.item.tiles", "mockTestSitting.item.tokens",
        "mockTestSitting.last", "mockTestSitting.most", "mockTestSitting.passMark", "mockTestSitting.passed",
        "mockTestSitting.past", "mockTestSitting.sections", "mockTestSitting.total", "mockTestSitting.verdict",
        // Courses only: audio, timings and speakers; a wiki reading has no line by line English.
        "chapter.audio", "chapter.lines[].endMs", "chapter.lines[].pinyin", "chapter.lines[].speaker",
        "chapter.lines[].startMs", "reading.audio", "reading.lines[].endMs", "reading.lines[].english",
        "reading.lines[].pinyin", "reading.lines[].speaker", "reading.lines[].startMs",
        // Comes with the day, or with luck on the road.
        "campFights.inner.first", "campFights.nightmare", "road.crossing", "today.festival", "town.idiom",
        "town.quests[].beaten", "trail.foodLow", "trail.forewarned", "trail.party[].ill", "trail.sandalsWorn",
        "trail.waterLow",
        // Not yet earned, met or put on.
        "collection.tabs[].sets[].members[].english", "collection.tabs[].sets[].members[].portrait",
        "collection.tabs[].sets[].more", "party.members[].scenes[].english", "party.members[].scenes[].title",
        "party.members[].upgraded", "shrine.materials", "shrine.pilgrim.effects", "shrine.pilgrim.worn[].english",
        "shrine.pilgrim.worn[].name",
        // Never set for these.
        "spiderWeb.centre.shared", "walkWeb[].new",
    ]

    func testEveryReadDecodesWithItsContent() async throws {
        let (engine, core) = try openJourney()
        defer { try? core.close() }
        let reads: [(String, () async throws -> Any)] = [
            ("camp", { try await Engine.camp(XCTUnwrap(engine.handle)) }),
            ("settings", { try await engine.settings() }),
            ("today", { try await engine.today() }),
            ("dueCards", { try await engine.dueCards(limit: 10) }),
            ("letter", { try await engine.letter() as Any }),
            ("gazette", { try await engine.gazette() as Any }),
            ("diary", { try await engine.diary() }),
            ("progress", { try await engine.progress() }),
            ("spiderWeb", { try await engine.spiderWeb("") }),
            ("walkWeb", { try await engine.walkWeb("书") }),
            ("road", { try await engine.road() }),
            ("trail", { try await engine.trail() }),
            ("towns", { try await engine.towns() }),
            ("town", { try await engine.town(engine.towns().first?.id ?? "") }),
            ("passport", { try await engine.passport() }),
            ("campFights", { try await engine.campFights() }),
            ("storyteller", { try await engine.storyteller() }),
            ("readings", { try await engine.readings() }),
            ("reading", { try await engine.reading(engine.readings().first?.id ?? "") }),
            ("collection", { try await engine.collection() }),
            ("shrine", { try await engine.shrine() }),
            ("party", { try await engine.party() }),
            ("sparPartners", { try await engine.sparPartners() }),
            ("chapter", { try await engine.reading("story:1") }),
            ("levelCheck", { try await engine.levelCheck() }),
            ("levelCheckAsking", { try await engine.startCheck() }),
            ("mockTest", { try await engine.mockTest() }),
            ("mockTestSitting", { try await engine.startMock(level: 4, audible: true, graded: false) }),
        ]
        for (name, read) in reads {
            do {
                let value = try await read()
                var fields: [String: Bool] = [:]
                Self.look(value, at: name, into: &fields)
                for (field, filled) in fields.sorted(by: { $0.key < $1.key }) where !filled && !mayBeEmpty.contains(field) {
                    XCTFail("\(field) is empty: renamed in Go, or the journey needs something that fills it")
                }
            } catch let error as DecodingError {
                XCTFail("\(name): the app can't decode the engine's JSON: \(error)")
            } catch {
                XCTFail("\(name): \(error.localizedDescription)")
            }
        }
    }

    /// A renamed optional field decodes as nil without an error; this is
    /// what sees it, so it's shown to.
    func testARenamedOptionalFieldIsSeen() throws {
        let json = #"[{"date":"2026-11-30","day":1,"text":"我很累。","score":2,"comment":"很好"}]"#
        var fields: [String: Bool] = [:]
        Self.look(try JSONDecoder().decode([DiaryEntry].self, from: Data(json.utf8)), at: "diary", into: &fields)
        XCTAssertEqual(fields["diary[].feedback"], false)
        XCTAssertEqual(fields["diary[].text"], true)
    }

    /// Notes each field of a decoded value, and whether it holds anything
    /// (in a list, in any of its elements).
    private static func look(_ value: Any, at path: String, into fields: inout [String: Bool]) {
        let mirror = Mirror(reflecting: value)
        func note(_ filled: Bool) { fields[path] = fields[path] ?? false || filled }
        switch mirror.displayStyle {
        case .optional:
            if let some = mirror.children.first { look(some.value, at: path, into: &fields) } else { note(false) }
        case .collection, .set, .dictionary:
            note(!mirror.children.isEmpty)
            for child in mirror.children { look(child.value, at: path + "[]", into: &fields) }
        case .struct where !mirror.children.isEmpty && !(value is String):
            note(true)
            for child in mirror.children { look(child.value, at: path + "." + (child.label ?? "?"), into: &fields) }
        case .tuple:
            for child in mirror.children { look(child.value, at: path + "." + (child.label ?? "?"), into: &fields) }
        default:
            note((value as? String)?.isEmpty != true)
        }
    }

    /// The fixture wiki with more in it, and a pilgrim in their twelfth
    /// stage who studied last week and today, slipped on some words, wrote
    /// in the diary, was told a chapter, and claimed a radical family
    /// before mastering another of its characters.
    private func openJourney() throws -> (Engine, MobileCore) {
        let files = FileManager.default
        let fixture = try XCTUnwrap(Bundle(for: DecodeContractTests.self).url(forResource: "Fixture", withExtension: nil))
        let dir = files.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let wiki = dir.appendingPathComponent("wiki"), progress = dir.appendingPathComponent("progress")
        try files.createDirectory(at: progress, withIntermediateDirectories: true)
        try files.copyItem(at: fixture, to: wiki)
        for sub in ["vocabulary", "readings", "grammar"] {
            try files.createDirectory(at: wiki.appendingPathComponent(sub), withIntermediateDirectories: true)
        }
        func page(_ path: String, _ text: String) throws { try text.write(to: wiki.appendingPathComponent(path), atomically: true, encoding: .utf8) }
        try page("vocabulary/books.md", """
            ---
            type: vocabulary
            level: HSK1
            ---

            # Books

            | Word | Pinyin | Meaning | Example |
            |------|--------|---------|---------|
            | 书店 | shū diàn | bookshop | 我去书店。 |
            | 书包 | shū bāo | schoolbag | 这是我的书包。 |
            | 看书 | kàn shū | to read | 他喜欢看书。 |
            | 商店 | shāng diàn | shop | 商店很大。 |
            """)
        try page("readings/shop.md", """
            ---
            type: reading
            level: HSK1
            ---

            # 书店

            ## Text

            我去书店看书。

            ## Translation

            I go to the bookshop to read.
            """)
        for (i, c) in ["人", "水", "火", "山", "天", "日", "月", "木", "土", "口", "手", "心", "大", "小", "上", "下"].enumerated() {
            try page("characters/c\(i).md", """
                ---
                type: character
                level: HSK\(i < 8 ? 1 : 4)
                ---

                # \(c)

                - **Character**: \(c)
                - **Pinyin**: rén
                - **Meaning**: word \(i)
                - **Radical**: 木 (wood)

                ## Examples

                - 这是\(c)。
                """)
        }

        func mastered(_ path: String, _ c: String, _ py: String) throws {
            try page(path, """
                ---
                type: character
                level: HSK1
                review_interval: 7
                ---

                # \(c)

                - **Character**: \(c)
                - **Pinyin**: \(py)
                - **Meaning**: water \(py)
                - **Radical**: 氵 (water)

                ## Examples

                - 这是\(c)。
                """)
        }
        try mastered("characters/he2.md", "河", "hé")

        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        try core.reachStage(12)
        // The water family claimed, then 海 mastered since: it owes for one.
        let claimed = core.claimSet(1, setID: "radical-氵", error: &error)
        XCTAssertNil(error)
        XCTAssertTrue(claimed.contains(#""paid":true"#), claimed)
        try mastered("characters/hai3.md", "海", "hǎi")
        core.pagesChanged()
        let words = ["书店", "书包", "看书"]
        for rating in [0, 0, 0, 0, 0, 0, 2] { // missed often enough to be hard words
            for word in words {
                _ = core.review("vocabulary/books.md#\(word)", rating: rating, error: &error)
                XCTAssertNil(error, word)
            }
        }
        _ = core.review("characters/shu1.md", rating: 0, error: &error)
        XCTAssertNil(error)
        // Half of those answers were last week's: Guanyin writes about them.
        var db: OpaquePointer?
        XCTAssertEqual(sqlite3_open(progress.appendingPathComponent("progress.db").path, &db), SQLITE_OK)
        defer { sqlite3_close(db) }
        let week = Date.now.addingTimeInterval(-7 * 86400).ISO8601Format()
        XCTAssertEqual(sqlite3_exec(db, "UPDATE reviews SET at = '\(week)' WHERE id % 2 = 0", nil, nil, nil), SQLITE_OK)

        let handle = CoreHandle(core)
        let grader = try StubServer(reply: "SCORE: 2\nFEEDBACK: 很好，很自然。")
        _ = try Engine.writeDiary(handle, via: ClaudeSession(server: grader.url, token: "tok"), text: "今天我们走了很远。我很累，可是很高兴。")
        let teller = try StubServer(reply: "TITLE: 石猴出世\nTEXT: 花果山上有一块石头。石头里出来一只猴子。\nENGLISH: A monkey is born.\nQ: 猴子从哪里来？ | 石头 | 水 | 天")
        _ = try Engine.tellChapter(handle, via: ClaudeSession(server: teller.url, token: "tok"))
        return (Engine(opened: core), core)
    }
}
