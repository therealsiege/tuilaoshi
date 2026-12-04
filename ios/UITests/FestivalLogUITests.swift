import XCTest

/// The festivals quiz and the journey log by touch, from camp's doors on a
/// fresh install.
@MainActor
final class FestivalLogUITests: XCTestCase {
    private func camp(_ extra: [String] = []) -> XCUIApplication {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet"] + extra
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 60), "camp should open")
        return app
    }

    private func open(_ app: XCUIApplication, _ door: String) {
        let d = app.buttons["door.\(door)"]
        for _ in 0..<8 where !d.isHittable { app.swipeUp() }
        d.tap()
    }

    /// On the solstice its story is read and a right answer pays.
    func testTheSolsticeQuestionPays() throws {
        let app = camp(["-festival-day", "2026-12-22"])
        open(app, "festival")
        let name = app.staticTexts["festival.name"]
        XCTAssertTrue(name.waitForExistence(timeout: 10))
        XCTAssertTrue(name.label.contains("冬至快乐"), "name: \(name.label)")

        let question = app.buttons["festival.question.0"]
        for _ in 0..<6 where !question.isHittable { app.swipeUp() }
        question.tap()
        let right = app.buttons.matching(NSPredicate(format: "label CONTAINS %@", "夜晚最长")).firstMatch
        XCTAssertTrue(right.waitForExistence(timeout: 10), "the choices should show")
        right.tap()
        let note = app.staticTexts["festival.note"]
        for _ in 0..<6 where !note.exists { app.swipeUp() }
        XCTAssertTrue(note.waitForExistence(timeout: 10))
        XCTAssertTrue(note.label.contains("铜钱"), "note: \(note.label)")
    }

    /// The bestiary lists the demons, and one opens on its own page.
    func testTheJourneyLogOpensADemon() throws {
        let app = camp()
        open(app, "log")
        let demon = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH %@", "log.demon.")).firstMatch
        XCTAssertTrue(demon.waitForExistence(timeout: 10), "the bestiary should list demons")
        demon.tap()
        let unbeaten = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", "Not yet beaten")).firstMatch
        XCTAssertTrue(unbeaten.waitForExistence(timeout: 10), "a fresh journey's demon page should say it isn't beaten")
    }
}
