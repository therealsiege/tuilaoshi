import XCTest

/// The party's bonds, the idiom duel and the forge by touch, each reached
/// from camp on a fresh install. The tests run signed out, so the duel
/// says plainly that Claude comes through the game's server; the forge
/// works a sample of characters whose parts it knows (-forge-sample).
@MainActor
final class PartyForgeUITests: XCTestCase {
    private func launch(_ extra: [String] = []) -> XCUIApplication {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet"] + extra
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 60), "camp should open")
        return app
    }

    /// Scrolls camp down to a door and opens it.
    private func open(_ app: XCUIApplication, _ id: String) {
        let door = app.buttons[id]
        for _ in 0..<6 where !door.isHittable { app.swipeUp() }
        door.tap()
    }

    private func wukong(_ app: XCUIApplication) {
        open(app, "door.party")
        let row = app.buttons["party.孙悟空"]
        XCTAssertTrue(row.waitForExistence(timeout: 20), "the party should list Wukong")
        row.tap()
        XCTAssertTrue(app.staticTexts["member.rank"].waitForExistence(timeout: 20), "his bond should show")
    }

    func testTheBondsShowTheirRanksAndClosedScenes() throws {
        let app = launch(["-reach-stage", "20"])
        wukong(app)
        XCTAssertEqual(app.staticTexts["member.rank"].label, "相识", "a new bond starts acquainted")
        XCTAssertFalse(app.buttons["member.scene.0"].isEnabled, "the first scene opens at 同行")
        XCTAssertTrue(app.buttons["member.talk"].isEnabled, "Wukong has joined by tribulation 20")
        shot(app, "bonds")
    }

    func testTheDuelSaysPlainlyWhyClaudeIsAway() throws {
        let app = launch()
        wukong(app)
        XCTAssertFalse(app.buttons["member.talk"].isEnabled, "Wukong talks once he has joined")
        app.buttons["member.duel"].tap()
        let trouble = app.descendants(matching: .any)["duel.trouble"]
        let board = app.textFields["duel.input"]
        XCTAssertTrue(trouble.waitForExistence(timeout: 60) || board.exists, "the duel opens or says why not")
        if trouble.exists {
            XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "game's server")).firstMatch.exists,
                          "signed out, the duel names the game's server")
        }
        shot(app, "duel")
        app.buttons["duel.done"].tap()
        XCTAssertTrue(app.staticTexts["member.rank"].waitForExistence(timeout: 10), "back to the bond")
    }

    func testACharacterIsForgedFromItsParts() throws {
        let app = launch(["-forge-sample"])
        open(app, "door.forge")
        let pinyin = app.staticTexts["forge.pinyin"]
        XCTAssertTrue(pinyin.waitForExistence(timeout: 30), "a character should be on the forge")
        let parts = try XCTUnwrap(Self.sample[pinyin.label], "a sample character: \(pinyin.label)")
        for p in parts { app.buttons["forge.tray.\(p)"].tap() }
        XCTAssertEqual(app.descendants(matching: .any)["forge.slots"].label, parts.joined(separator: "+"))
        app.buttons["forge.strike"].tap()
        let verdict = app.staticTexts["forge.verdict"]
        XCTAssertTrue(verdict.waitForExistence(timeout: 10))
        XCTAssertEqual(verdict.label, "Forged!")
        shot(app, "forge")
        app.buttons["forge.next"].tap()
        XCTAssertFalse(app.staticTexts["forge.verdict"].waitForExistence(timeout: 2), "the next character waits for its parts")
    }

    /// Picking far more parts than the character has keeps every pick and
    /// the "too many" warning on the screen (#888): the row wraps.
    func testTooManyPartsStayOnTheScreen() throws {
        let app = launch(["-forge-sample"])
        open(app, "door.forge")
        let pinyin = app.staticTexts["forge.pinyin"]
        XCTAssertTrue(pinyin.waitForExistence(timeout: 30), "a character should be on the forge")
        let part = try XCTUnwrap(Self.sample[pinyin.label]?.first, "a sample character: \(pinyin.label)")
        for _ in 0..<8 { app.buttons["forge.tray.\(part)"].tap() }
        let slots = app.descendants(matching: .any)["forge.slots"]
        XCTAssertEqual(slots.label, Array(repeating: part, count: 8).joined(separator: "+"))
        let screen = app.windows.firstMatch.frame
        XCTAssertGreaterThanOrEqual(slots.frame.minX, screen.minX, "the first picks run off the left edge")
        XCTAssertLessThanOrEqual(slots.frame.maxX, screen.maxX, "the row runs off the right edge")
        shot(app, "forge-too-many")
    }

    /// The sample's characters by their pinyin (mobile/forge.go).
    static let sample: [String: [String]] = [
        "hǎo": ["女", "子"], "hé": ["氵", "可"], "lín": ["木", "木"], "míng": ["日", "月"],
        "mā": ["女", "马"], "xiǎng": ["相", "心"], "nǐ": ["亻", "尔"], "tā": ["亻", "也"],
    ]

    private func shot(_ app: XCUIApplication, _ name: String) {
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }
}
