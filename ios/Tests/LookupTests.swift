import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// Look up, the radical families and a told chapter's questions, called
/// from Swift the way the app calls them.
final class LookupTests: XCTestCase {
    private func openCore() throws -> (MobileCore, CoreHandle) {
        let bundle = Bundle(for: LookupTests.self)
        let wiki = try XCTUnwrap(bundle.url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        return (core, CoreHandle(core))
    }

    private func decoded<T: Decodable>(_: T.Type, _ json: String, _ error: NSError?) throws -> T {
        if let error { throw error }
        return try JSONDecoder().decode(T.self, from: Data(json.utf8))
    }

    func testLookUpFindsByChinesePinyinAndEnglishAndOpensThePage() throws {
        let (core, _) = try openCore()
        defer { try? core.close() }
        var error: NSError?
        for q in ["书", "shu", "shū", "shu1", "book"] {
            let found = try decoded(LookupResults.self, core.lookUp(q, error: &error), error)
            XCTAssertEqual(found.pages.first?.path, "characters/shu1.md", q)
        }
        let none = try decoded(LookupResults.self, core.lookUp("", error: &error), error)
        XCTAssertEqual(none.total, 0)

        let page = try decoded(WikiPage.self, core.wikiPage("characters/shu1.md", error: &error), error)
        XCTAssertEqual(page.title, "书")
        XCTAssertEqual(page.blocks.first?.kind, "heading")
        let shu = page.blocks.flatMap(\.tokens).first { $0.text == "书" }
        XCTAssertEqual(shu?.pinyin, "shū", "pinyin over the Chinese")
    }

    func testTheRadicalFamiliesComeAsOnTheMac() throws {
        let (core, _) = try openCore()
        defer { try? core.close() }
        var error: NSError?
        let families = try decoded([RadicalFamily].self, core.radicals(&error), error)
        XCTAssertEqual(families.count, 30)
        XCTAssertEqual(families.first?.radical, "氵")
        let woman = try XCTUnwrap(families.first { $0.radical == "女" })
        let hao = try XCTUnwrap(woman.examples.first { $0.char == "好" })
        XCTAssertFalse(hao.story?.isEmpty ?? true, "好 has its mnemonic")
        XCTAssertEqual(hao.parts?.map(\.part), ["女", "子"])
    }

    func testAToldChaptersQuestionsAreGradedOnceEach() throws {
        let (core, _) = try openCore()
        defer { try? core.close() }
        try core.tellSampleChapter()
        var error: NSError?
        let shelf = try decoded(StoryShelf.self, core.storyteller(&error), error)
        XCTAssertEqual(shelf.chapters.first?.questions, 2)
        var h = try decoded(Hearing.self, core.hearChapter("story:1", error: &error), error)
        XCTAssertEqual(h.of, 2)
        XCTAssertEqual(h.picked, -1)
        XCTAssertTrue(h.text.contains("花果山"), "the text, to read aloud")
        let right = try XCTUnwrap(h.choices.firstIndex(of: "石头里"))
        h = try decoded(Hearing.self, core.answerChapter(right, error: &error), error)
        XCTAssertEqual(h.rightChoice, right)
        XCTAssertEqual(h.right, 1)
        h = try decoded(Hearing.self, core.nextChapterQuestion(&error), error)
        let wrong = try XCTUnwrap(h.choices.firstIndex { $0 != "花果山" })
        _ = try decoded(Hearing.self, core.answerChapter(wrong, error: &error), error)
        h = try decoded(Hearing.self, core.nextChapterQuestion(&error), error)
        XCTAssertTrue(h.done)
        XCTAssertEqual(h.right, 1)
    }
}
