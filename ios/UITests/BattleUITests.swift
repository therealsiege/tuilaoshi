import XCTest

/// A battle on the road from a fresh install, by touch: with every step
/// onto wild ground meeting a soldier (-force-encounter), walk west along
/// the road and north onto the wild, fight the soldier who leaps out by
/// answering its questions until it ends, and go back to the road.
@MainActor
final class BattleUITests: XCTestCase {
    func testASoldierMetOnTheRoadIsFought() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-force-encounter"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let door = app.buttons["door.road"]
        for _ in 0..<6 where !door.isHittable { app.swipeUp() }
        door.tap()
        let position = app.staticTexts["road.position"]
        XCTAssertTrue(position.waitForExistence(timeout: 20), "the road should open")
        XCTAssertEqual(position.label, "Position 44, 6")

        // West along the road, then north onto wild ground at 43, 5.
        app.buttons["road.west"].tap()
        let moved = NSPredicate(format: "label == %@", "Position 43, 6")
        wait(for: [XCTNSPredicateExpectation(predicate: moved, object: position)], timeout: 5)
        app.buttons["road.north"].tap()

        let question = app.descendants(matching: .any)["battle.question"]
        XCTAssertTrue(question.waitForExistence(timeout: 10), "the soldier met should be fought")
        let foeHP = app.descendants(matching: .any)["battle.foe.hp"]
        XCTAssertTrue(foeHP.exists && app.images["battle.portrait"].exists, "the foe's portrait and HP")
        shot(app, "battle")

        // Answer until the battle ends: pick the first choice, or type.
        let result = app.staticTexts["battle.result"]
        var answered = 0
        for _ in 0..<120 where !result.exists {
            if app.buttons["battle.choice.0"].exists {
                app.buttons["battle.choice.0"].tap()
            } else if app.textFields["battle.answer"].exists {
                app.textFields["battle.answer"].tap()
                app.textFields["battle.answer"].typeText("shu1\n")
            } else {
                _ = result.waitForExistence(timeout: 2)
                continue
            }
            answered += 1
            if answered == 1 {
                let last = app.descendants(matching: .any)["battle.last"]
                XCTAssertTrue(last.waitForExistence(timeout: 5), "an answer says what came of it")
                shot(app, "battle-answered")
            }
        }
        XCTAssertTrue(result.waitForExistence(timeout: 5), "the battle should end")
        XCTAssertGreaterThan(answered, 1)
        shot(app, "battle-over")

        app.buttons["battle.done"].tap()
        XCTAssertTrue(position.waitForExistence(timeout: 10), "back to the road")
        XCTAssertFalse(question.exists, "the battle is closed")
        shot(app, "road-after-battle")
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }
}
