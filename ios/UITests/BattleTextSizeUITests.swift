import XCTest

/// A battle won at a large accessibility text size (#892): the result sheet
/// opens at its medium height and can't be swiped away, so its lines must
/// scroll inside the sheet, with the button kept on it, however tall they grow.
@MainActor
final class BattleTextSizeUITests: XCTestCase {
    func testTheResultSheetScrollsItsLinesAtLargeText() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-force-encounter",
                               "-UIPreferredContentSizeCategoryName", "UICTContentSizeCategoryAccessibilityXXXL"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let door = app.buttons["door.road"]
        for _ in 0..<12 where !door.isHittable { app.swipeUp() }
        door.tap()
        let position = app.staticTexts["road.position"]
        XCTAssertTrue(position.waitForExistence(timeout: 20), "the road should open")

        // West along the road, then north onto wild ground at 43, 5.
        tapInView(app, "road.west")
        let moved = NSPredicate(format: "label == %@", "Position 43, 6")
        wait(for: [XCTNSPredicateExpectation(predicate: moved, object: position)], timeout: 5)
        tapInView(app, "road.north")

        let question = app.descendants(matching: .any)["battle.question"]
        XCTAssertTrue(question.waitForExistence(timeout: 10), "the soldier met should be fought")

        let result = app.staticTexts["battle.result"]
        for _ in 0..<120 where !result.exists {
            let choice = app.buttons["battle.choice.0"]
            let field = app.textFields["battle.answer"]
            if choice.exists {
                for _ in 0..<6 where !choice.isHittable { app.swipeUp() }
                choice.tap()
            } else if field.exists {
                field.tap()
                field.typeText("shu1\n")
            } else {
                _ = result.waitForExistence(timeout: 2)
            }
        }
        XCTAssertTrue(result.waitForExistence(timeout: 5), "the battle should end")

        let done = app.buttons["battle.done"]
        XCTAssertTrue(done.waitForExistence(timeout: 5))
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = "battle-over-large-text"
        a.lifetime = .keepAlways
        add(a)
        // A sheet that can't hold its lines squeezed them: the heading rose
        // above the sheet's top edge (and every line was cut short with "…").
        let grabber = app.buttons["Sheet Grabber"]
        XCTAssertTrue(grabber.exists, "the result sheet should show its grabber")
        XCTAssertGreaterThanOrEqual(result.frame.minY, grabber.frame.minY,
                                    "the result heading should start inside the sheet, not above its top edge")
        XCTAssertTrue(done.isHittable, "the result sheet's only way out should be on the sheet, not below it")
        done.tap()
        XCTAssertTrue(position.waitForExistence(timeout: 10), "back to the road")
    }

    private func tapInView(_ app: XCUIApplication, _ id: String) {
        let button = app.buttons[id]
        XCTAssertTrue(button.waitForExistence(timeout: 5), "\(id) should exist")
        for _ in 0..<6 where !button.isHittable { app.swipeUp() }
        button.tap()
    }
}
