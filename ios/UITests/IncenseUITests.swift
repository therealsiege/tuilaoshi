import XCTest

/// A fresh pilgrim who hasn't studied today burns incense at camp: today
/// becomes the week's rest day, and camp says the streak holds.
@MainActor
final class IncenseUITests: XCTestCase {
    func testIncenseMakesTodayARestDay() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let burn = app.buttons["incense.burn"]
        XCTAssertTrue(burn.waitForExistence(timeout: 10), "a new week offers a rest day")
        burn.tap()
        XCTAssertTrue(app.staticTexts["incense.burning"].waitForExistence(timeout: 10), "today is the rest day")
        XCTAssertFalse(burn.exists, "one rest day a week")
        XCTAssertEqual(app.staticTexts["camp.streak"].label, "1", "the rest day counts toward the streak")
    }
}
