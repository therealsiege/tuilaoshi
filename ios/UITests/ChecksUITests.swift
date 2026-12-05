import XCTest

/// The collection, the shrine, the level check and the mock test by touch,
/// each from a fresh install, reached from camp.
@MainActor
final class ChecksUITests: XCTestCase {
    private func camp() -> XCUIApplication {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 60), "camp should open")
        return app
    }

    private func open(_ app: XCUIApplication, _ door: String) {
        let d = app.buttons["door.\(door)"]
        for _ in 0..<8 where !d.isHittable { app.swipeUp() }
        d.tap()
    }

    func testTheCollectionShowsItsSetsAndRefusesAnIncompleteClaim() throws {
        let app = camp()
        open(app, "collection")
        let claim = app.buttons["collection.claim.0.0"]
        XCTAssertTrue(claim.waitForExistence(timeout: 10), "the enemies' first set")
        XCTAssertTrue(app.staticTexts["？？？  not yet met in battle"].firstMatch.exists, "enemies not yet met stay hidden")
        claim.tap()
        let note = app.staticTexts["collection.note"]
        XCTAssertTrue(note.waitForExistence(timeout: 10))
        XCTAssertTrue(note.label.contains("more to complete"), note.label)
        app.segmentedControls["collection.tab"].buttons.element(boundBy: 1).tap()
        XCTAssertTrue(app.buttons["collection.claim.1.0"].waitForExistence(timeout: 10), "the radical families")
        shot(app, "collection")
    }

    func testTheShrineSaysWhatTheGearCosts() throws {
        let app = camp()
        open(app, "shrine")
        let purse = app.staticTexts["shrine.purse"]
        XCTAssertTrue(purse.waitForExistence(timeout: 10))
        XCTAssertTrue(app.staticTexts["shrine.sheet"].label.hasPrefix("HP "))
        let mirror = app.buttons["shrine.item.demon-mirror"]
        for _ in 0..<8 where !mirror.isHittable { app.swipeUp() }
        mirror.tap()
        let note = app.staticTexts["shrine.note"]
        XCTAssertTrue(note.waitForExistence(timeout: 10))
        XCTAssertTrue(note.label.contains("after tribulation"), note.label)
        shot(app, "shrine")
    }

    func testAShrinePurchaseThatFailsSaysWhy() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        // The shrine opens, then every later read of it fails.
        app.launchArguments = ["-fresh-progress", "-quiet", "-fail-load", "ShrineShelf@2"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 60), "camp should open")
        open(app, "shrine")
        XCTAssertTrue(app.staticTexts["shrine.purse"].waitForExistence(timeout: 10))
        let mirror = app.buttons["shrine.item.demon-mirror"]
        for _ in 0..<8 where !mirror.isHittable { app.swipeUp() }
        mirror.tap()
        let failed = app.staticTexts["shrine.failed"]
        XCTAssertTrue(failed.waitForExistence(timeout: 10), "the error shows over the open shelf")
        XCTAssertTrue(failed.label.hasPrefix("Couldn't buy or put on"), failed.label)
        XCTAssertTrue(mirror.exists, "the shelf stays open")
    }

    func testTheLevelCheckAsksAndMovesOn() throws {
        let app = camp()
        open(app, "check")
        let start = app.buttons["check.start"]
        XCTAssertTrue(start.waitForExistence(timeout: 10))
        start.tap()
        let chinese = app.staticTexts["check.chinese"]
        XCTAssertTrue(chinese.waitForExistence(timeout: 10), "the first question")
        XCTAssertTrue(app.descendants(matching: .any)["check.skill"].label.contains("skill 1 of 4"), app.descendants(matching: .any)["check.skill"].label)
        app.descendants(matching: .any)["check.pinyin"].firstMatch.tap()
        shot(app, "level-check")
        app.buttons["check.choice.0"].tap()
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label BEGINSWITH 'Last: '")).firstMatch.waitForExistence(timeout: 10),
                      "an answer says how it went")
    }

    func testTheMockTestIsSatWithoutAVoiceOrServer() throws {
        let app = camp()
        open(app, "mock")
        let start = app.buttons["mock.start.4"]
        XCTAssertTrue(start.waitForExistence(timeout: 10))
        start.tap()
        let section = app.staticTexts["mock.section"]
        XCTAssertTrue(section.waitForExistence(timeout: 20), "the paper starts")
        XCTAssertTrue(section.label.hasPrefix("Reading"), "listening is left out while quiet: \(section.label)")
        XCTAssertTrue(section.label.hasSuffix("1 of 15"), section.label)
        shot(app, "mock-test")
        app.buttons["mock.choice.0"].tap()
        let next = NSPredicate(format: "label ENDSWITH '2 of 15'")
        wait(for: [XCTNSPredicateExpectation(predicate: next, object: section)], timeout: 10)
        XCTAssertTrue(app.staticTexts["mock.last"].exists, "the last answer shows")
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }
}
