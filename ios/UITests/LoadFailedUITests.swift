import XCTest

/// Reads that fail (-fail-load makes them) say why on the screen, instead
/// of leaving a spinner or nothing at all.
@MainActor
final class LoadFailedUITests: XCTestCase {
    func testAScreenThatCantLoadSaysWhy() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-signed-out", "-fail-load", "ProgressReport,SpiderWeb,Today,CampFights,Trail,Array<DiaryEntry>"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))

        // Camp: both panels say why, with a way to try again.
        for what in ["Today's panel", "Fights at camp"] {
            let note = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "\(what) didn't load. The journey isn't open")).firstMatch
            XCTAssertTrue(note.waitForExistence(timeout: 10), what)
        }
        XCTAssertTrue(app.buttons["note.retry"].firstMatch.exists)

        // My progress and the web: the reason, and it can be tried again.
        for (paper, what) in [("progress", "My progress"), ("web", "The web")] {
            let link = app.buttons["paper.\(paper)"]
            for _ in 0..<8 where !(link.exists && link.isHittable) { app.swipeUp() }
            link.tap()
            let label = app.staticTexts["\(what) didn't load"].firstMatch
            XCTAssertTrue(label.waitForExistence(timeout: 10), what)
            XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "isn't open")).firstMatch.exists, what)
            app.buttons["Try again"].firstMatch.tap()
            XCTAssertTrue(label.waitForExistence(timeout: 10), "\(what), tried again")
            app.navigationBars.buttons.element(boundBy: 0).tap()
        }

        // The diary: the reason, rather than an empty diary to write in.
        let diary = app.buttons["paper.diary"]
        for _ in 0..<8 where !(diary.exists && diary.isHittable) { app.swipeDown() }
        diary.tap()
        let unread = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "The diary didn't load. The journey isn't open")).firstMatch
        XCTAssertTrue(unread.waitForExistence(timeout: 10))
        XCTAssertFalse(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "Writing an entry")).firstMatch.exists)
        app.buttons["note.retry"].firstMatch.tap()
        XCTAssertTrue(unread.waitForExistence(timeout: 10))
        app.navigationBars.buttons.element(boundBy: 0).tap()

        // The road opens without its trail, and says so.
        let door = app.buttons["door.road"]
        for _ in 0..<8 where !(door.exists && door.isHittable) { app.swipeDown() }
        door.tap()
        let banner = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "The trail didn't load")).firstMatch
        XCTAssertTrue(banner.waitForExistence(timeout: 10))
    }
}
