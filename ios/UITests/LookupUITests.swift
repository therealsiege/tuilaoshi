import XCTest

/// Look up, the radical families, and a told chapter's questions, from
/// camp on a fresh install.
@MainActor
final class LookupUITests: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    private func launch(_ extra: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet"] + extra
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        return app
    }

    private func open(_ door: String, in app: XCUIApplication) {
        let button = app.buttons["door.\(door)"]
        for _ in 0..<8 where !button.isHittable { app.swipeUp() }
        button.tap()
    }

    private func save(_ name: String, _ app: XCUIApplication) {
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }

    func testLookUpSearchesByPinyinAndOpensAPage() throws {
        let app = launch()
        open("lookup", in: app)
        let field = app.searchFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        field.typeText("ba construction")
        let hit = app.buttons.matching(identifier: "lookup.hit").firstMatch
        XCTAssertTrue(hit.waitForExistence(timeout: 20), "把 should be found without tones")
        XCTAssertTrue(hit.label.contains("把"), hit.label)
        hit.tap()
        XCTAssertTrue(app.staticTexts["请"].waitForExistence(timeout: 20) || app.staticTexts["把"].waitForExistence(timeout: 5), "the page should open")
        save("lookup", app)
    }

    func testAWordsGlossOffersMore() throws {
        let app = launch()
        app.buttons["door.read"].tap()
        let reading = app.cells.firstMatch
        XCTAssertTrue(reading.waitForExistence(timeout: 10))
        reading.tap()
        let word = app.buttons.matching(identifier: "word").element(boundBy: 2)
        XCTAssertTrue(word.waitForExistence(timeout: 10))
        word.tap()
        let more = app.buttons["gloss.more"]
        XCTAssertTrue(more.waitForExistence(timeout: 5))
        more.tap()
        XCTAssertTrue(app.searchFields.firstMatch.waitForExistence(timeout: 10), "More opens Look up")
        XCTAssertTrue(app.buttons.matching(identifier: "lookup.hit").firstMatch.waitForExistence(timeout: 20), "with the word looked up")
    }

    func testRadicalsShowTheFamilyAndMnemonics() throws {
        let app = launch()
        open("radicals", in: app)
        let woman = app.buttons["radical.女"]
        for _ in 0..<6 where !woman.isHittable { app.swipeUp() }
        woman.tap()
        XCTAssertTrue(app.otherElements["radical.detail"].waitForExistence(timeout: 10) || app.staticTexts["Woman"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS[c] %@", "woman")).firstMatch.exists)
        save("radicals", app)
    }

    func testAChapterIsHeardFirstThenRead() throws {
        let app = launch(["-story-sample"])
        app.buttons["door.read"].tap()
        let teller = app.buttons["read.storyteller"]
        for _ in 0..<8 where !teller.isHittable { app.swipeUp() }
        teller.tap()
        let hear = app.buttons["story.hear"]
        XCTAssertTrue(hear.waitForExistence(timeout: 10))
        hear.tap()
        XCTAssertTrue(app.buttons["hearing.play"].waitForExistence(timeout: 10))
        XCTAssertFalse(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "花果山上有")).firstMatch.exists, "the text is hidden")

        for _ in 0..<2 {
            let choice = app.buttons.matching(identifier: "hearing.choice").firstMatch
            XCTAssertTrue(choice.waitForExistence(timeout: 10))
            choice.tap()
            let next = app.buttons["hearing.next"]
            XCTAssertTrue(next.waitForExistence(timeout: 5))
            if app.buttons["hearing.next"].label == "Next question" { save("story-questions", app) }
            next.tap()
        }
        let score = app.staticTexts["hearing.score"]
        XCTAssertTrue(score.waitForExistence(timeout: 10))
        XCTAssertTrue(score.label.contains("of 2 right from listening"), score.label)
        app.buttons["hearing.read"].tap()
        XCTAssertTrue(app.buttons["story.questions"].waitForExistence(timeout: 20), "after reading, the questions again")
        app.buttons["story.questions"].tap()
        XCTAssertTrue(app.buttons.matching(identifier: "hearing.choice").firstMatch.waitForExistence(timeout: 10))
    }
}
