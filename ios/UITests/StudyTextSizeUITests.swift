import XCTest

/// A typed card answered at a large accessibility text size (#893): once the
/// answer shows, the card is taller than the screen, and every rating
/// (Hard and Easy have no swipe) must still be reachable.
@MainActor
final class StudyTextSizeUITests: XCTestCase {
    func testEveryRatingIsReachableAtLargeText() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet",
                               "-UIPreferredContentSizeCategoryName", "UICTContentSizeCategoryAccessibilityXXXL"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        tapInView(app, "door.study")
        tapInView(app, "mode.production")

        let field = app.textFields.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        field.tap()
        field.typeText("书\n")

        let easy = app.buttons["Easy"]
        XCTAssertTrue(easy.waitForExistence(timeout: 5), "rating buttons after the answer")
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = "study-answer-large-text"
        a.lifetime = .keepAlways
        add(a)
        // A card that can't fit spilled out of its own frame: the prompt
        // rose over the navigation bar, and the Read aloud row fell under
        // the ratings, which shrank to "…".
        let prompt = app.staticTexts["hello"].firstMatch
        XCTAssertGreaterThanOrEqual(prompt.frame.minY, app.navigationBars.firstMatch.frame.maxY,
                                    "the card's prompt should start below the navigation bar")
        let readAloud = app.buttons["Read aloud"]
        let again = app.buttons["Again"]
        for _ in 0..<8 where !readAloud.isHittable || readAloud.frame.maxY > again.frame.minY {
            app.scrollViews.firstMatch.swipeUp()
        }
        let b = XCTAttachment(screenshot: app.screenshot())
        b.name = "study-answer-large-text-scrolled"
        b.lifetime = .keepAlways
        add(b)
        XCTAssertTrue(readAloud.isHittable, "the card's Read aloud should be reachable")
        XCTAssertLessThanOrEqual(readAloud.frame.maxY, again.frame.minY,
                                 "the card's last row should end above the ratings, not under them")
        XCTAssertTrue(easy.isHittable, "Easy has no swipe, so its button must be reachable")
        XCTAssertTrue(app.buttons["Hard"].isHittable, "Hard has no swipe, so its button must be reachable")
        easy.tap()
    }

    /// The card scrolls now, so its swipe is simultaneous with the scroll:
    /// a sideways swipe must still rate it.
    func testASwipeRightStillRatesTheCard() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        tapInView(app, "door.study")
        tapInView(app, "mode.review")
        let show = app.buttons["Show answer"]
        XCTAssertTrue(show.waitForExistence(timeout: 10))
        show.tap()
        XCTAssertTrue(app.buttons["Good"].waitForExistence(timeout: 5))
        app.scrollViews.firstMatch.swipeRight()
        let next = app.progressIndicators["2 of 10"]
        XCTAssertTrue(next.waitForExistence(timeout: 5), "a swipe right should rate the card and show the next")
    }

    private func tapInView(_ app: XCUIApplication, _ id: String) {
        let button = app.buttons[id]
        XCTAssertTrue(button.waitForExistence(timeout: 10), "\(id) should exist")
        for _ in 0..<12 where !button.isHittable { app.swipeUp() }
        button.tap()
    }
}
