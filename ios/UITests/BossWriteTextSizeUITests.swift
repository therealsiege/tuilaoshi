import XCTest

/// A boss's character written at a large accessibility text size (#894):
/// the handwriting row's Clear, Type instead and Strike keep their labels.
/// The first boss is stage 8's; -boss-first opens its tribulation on the
/// demon, whose first questions are written.
@MainActor
final class BossWriteTextSizeUITests: XCTestCase {
    func testTheHandwritingRowKeepsItsLabelsAtLargeText() throws {
        continueAfterFailure = true
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-reach-stage", "8", "-boss-first", "-open-tribulation",
                               "-UIPreferredContentSizeCategoryName", "UICTContentSizeCategoryAccessibilityXXXL"]
        app.launch()
        let strike = app.buttons["battle.strikeWritten"]
        XCTAssertTrue(strike.waitForExistence(timeout: 30), "the boss should ask for a written character")
        for _ in 0..<6 where !strike.isHittable { app.swipeUp() }
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = "boss-write-large-text"
        a.lifetime = .keepAlways
        add(a)
        for id in ["battle.clear", "battle.typeInstead", "battle.strikeWritten"] {
            XCTAssertNil(app.buttons[id].cutOff(in: app), "\(id) should show its whole label")
        }
    }
}
