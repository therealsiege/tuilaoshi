import XCTest

/// A town by touch: from camp's Towns door into Chang'an, read the bun
/// seller's notice and answer it, and find the pay in the purse.
@MainActor
final class TownUITests: XCTestCase {
    func testAReadingRequestInChangAnPays() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        // Tribulation 12 reaches Chang'an, the first town on the road.
        app.launchArguments = ["-fresh-progress", "-quiet", "-reach-stage", "12"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let door = app.buttons["door.towns"]
        for _ in 0..<6 where !door.isHittable { app.swipeUp() }
        door.tap()

        let changan = app.buttons["town.changan"]
        XCTAssertTrue(changan.waitForExistence(timeout: 10), "Chang'an should be open")
        changan.tap()
        let purse = app.staticTexts["town.purse"]
        XCTAssertTrue(purse.waitForExistence(timeout: 10), "the town should open")
        XCTAssertTrue(purse.label.contains("0 铜钱"), "purse: \(purse.label)")
        save(app, "town")

        app.buttons["quest.changan-baker"].tap()
        let right = app.buttons.matching(NSPredicate(format: "label CONTAINS %@", "三十个铜钱")).firstMatch
        XCTAssertTrue(right.waitForExistence(timeout: 10), "the notice's choices should show")
        reveal(app, right)
        right.tap()
        let result = app.staticTexts["quest.result"]
        reveal(app, result)
        XCTAssertTrue(result.waitForExistence(timeout: 5))
        XCTAssertTrue(result.label.contains("Right!"), "result: \(result.label)")
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "Help wanted")).firstMatch.exists,
                      "the English shows once answered")

        app.navigationBars.buttons.element(boundBy: 0).tap()
        let paid = NSPredicate(format: "label CONTAINS %@", "20 铜钱")
        wait(for: [XCTNSPredicateExpectation(predicate: paid, object: purse)], timeout: 10)
        XCTAssertTrue(app.buttons["quest.changan-baker"].label.contains("done"), "the notice: \(app.buttons["quest.changan-baker"].label)")
    }

    /// Haggling needs Claude through the game's server; signed out, it says so.
    func testHagglingSignedOutSaysWhy() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-reach-stage", "12"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let door = app.buttons["door.towns"]
        for _ in 0..<6 where !door.isHittable { app.swipeUp() }
        door.tap()
        app.buttons["town.changan"].tap()
        XCTAssertTrue(app.staticTexts["town.purse"].waitForExistence(timeout: 10), "the town should open")
        let haggle = app.buttons["town.haggle"]
        reveal(app, haggle)
        haggle.tap()
        let why = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "sign in")).firstMatch
        let notSetUp = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", "server")).firstMatch
        XCTAssertTrue(why.waitForExistence(timeout: 5) || notSetUp.exists, "signed out, haggling should say what it needs:\n\(app.debugDescription)")
    }

    /// Scrolls until element is on screen: a list only holds the rows in view.
    private func reveal(_ app: XCUIApplication, _ element: XCUIElement) {
        for _ in 0..<8 where !(element.exists && element.isHittable) { app.swipeUp() }
    }

    /// Attaches a screenshot, and writes it where TOWN_SCREENSHOT says when
    /// the run sets it (TEST_RUNNER_TOWN_SCREENSHOT for xcodebuild).
    private func save(_ app: XCUIApplication, _ name: String) {
        let shot = app.screenshot()
        let a = XCTAttachment(screenshot: shot)
        a.name = name
        a.lifetime = .keepAlways
        add(a)
        if let path = ProcessInfo.processInfo.environment["TOWN_SCREENSHOT"], !path.isEmpty {
            try? shot.pngRepresentation.write(to: URL(fileURLWithPath: path))
        }
    }
}
