import XCTest

/// The tutor chat end to end, signed in against a stub of the game's
/// server on localhost (-stub-server and -test-token, Debug builds only):
/// a message goes to the server and the tutor's answer comes back, and
/// the server's daily cap is explained plainly; and Fiery Eyes is played
/// through from a question to the unmasked demon's battle and back.
@MainActor
final class ClaudeUITests: XCTestCase {
    private func openChat(_ server: StubServer) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-stub-server", server.url, "-test-token", "ui-test"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let door = app.buttons["door.talk"]
        for _ in 0..<5 where !door.isHittable { app.swipeUp() }
        door.tap()
        app.buttons["talk.chat"].tap()
        XCTAssertTrue(app.textFields["chat.input"].waitForExistence(timeout: 10))
        XCTAssertFalse(app.staticTexts["chat.trouble"].exists, "signed in, the chat isn't refused")
        return app
    }

    private func say(_ app: XCUIApplication, _ text: String) {
        let input = app.textFields["chat.input"]
        input.tap()
        input.typeText(text)
        app.buttons["chat.send"].tap()
    }

    func testTheTutorAnswersThroughTheServer() throws {
        continueAfterFailure = false
        let server = try StubServer(reply: "很好！我们读书吧。\nGood! Let's read.")
        let app = openChat(server)
        say(app, "我想读书")
        let sent = NSPredicate { _, _ in server.bodies.contains { $0.contains("我想读书") } }
        wait(for: [XCTNSPredicateExpectation(predicate: sent, object: nil)], timeout: 20)
        let answered = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "Let's read")).firstMatch
        XCTAssertTrue(answered.waitForExistence(timeout: 20), "the tutor's answer should show")
        XCTAssertFalse(app.staticTexts["chat.note"].exists, "nothing went wrong")
    }

    func testTheDailyCapIsExplained() throws {
        continueAfterFailure = false
        let server = try StubServer(reply: "", status: 429)
        let app = openChat(server)
        say(app, "你好")
        let note = app.staticTexts["chat.note"]
        XCTAssertTrue(note.waitForExistence(timeout: 20), "the refusal should be explained")
        XCTAssertTrue(note.label.contains("used up"), note.label)
    }

    /// Fiery Eyes in Chang'an, the demon fixed to the first villager
    /// (-rumour-demon 0): a question reaches the server and its answer shows,
    /// accusing the demon unmasks it, its true form is fought, and the screen
    /// comes back to the verdict and the town (#134).
    func testFieryEyesUnmasksTheDemonIntoABattle() throws {
        continueAfterFailure = false
        let server = try StubServer(reply: "我昨天晚上一直在家。\nEN: I was at home all last night.")
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-reach-stage", "12",
                               "-stub-server", server.url, "-test-token", "ui-test", "-rumour-demon", "0"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        let door = app.buttons["door.towns"]
        for _ in 0..<6 where !door.isHittable { app.swipeUp() }
        door.tap()
        let changan = app.buttons["town.changan"]
        XCTAssertTrue(changan.waitForExistence(timeout: 10), "Chang'an should be open")
        changan.tap()
        XCTAssertTrue(app.staticTexts["town.purse"].waitForExistence(timeout: 10), "the town should open")
        let eyes = app.buttons["town.eyes"]
        reveal(app, eyes)
        eyes.tap()

        let knows = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "Everyone knows")).firstMatch
        XCTAssertTrue(knows.waitForExistence(timeout: 20), "the mystery should open signed in:\n\(app.debugDescription)")
        let box = app.textFields["talk.box"]
        reveal(app, box) // a List makes only the rows in view
        XCTAssertTrue(box.exists, "the question box")
        box.tap()
        box.typeText("你昨天晚上在哪儿？")
        app.buttons["Say it"].tap()
        // ChineseText is one accessibility element labelled with the sentence, not a static text.
        let answer = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", "一直在家")).firstMatch
        XCTAssertTrue(answer.waitForExistence(timeout: 20), "the villager's answer should show")
        XCTAssertTrue(server.bodies.contains { $0.contains("你昨天晚上在哪儿") }, "the question should reach the server")

        let accuse = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Accuse ")).firstMatch
        reveal(app, accuse)
        accuse.tap()
        let unmasked = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "disguise splits open")).firstMatch
        XCTAssertTrue(unmasked.waitForExistence(timeout: 10), "accusing the demon should unmask it")
        let fight = app.buttons["rumour.fight"]
        reveal(app, fight)
        fight.tap()

        XCTAssertTrue(app.descendants(matching: .any)["battle.question"].waitForExistence(timeout: 10), "its true form should be fought")
        let result = app.staticTexts["battle.result"]
        for _ in 0..<120 where !result.exists {
            if app.buttons["battle.choice.0"].exists {
                app.buttons["battle.choice.0"].tap()
            } else if app.textFields["battle.answer"].exists {
                app.textFields["battle.answer"].tap()
                app.textFields["battle.answer"].typeText("shu1\n")
            } else {
                _ = result.waitForExistence(timeout: 2)
            }
        }
        XCTAssertTrue(result.waitForExistence(timeout: 5), "the battle should end")
        app.buttons["battle.done"].tap()

        let fought = app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", "You fought")).firstMatch
        XCTAssertTrue(fought.waitForExistence(timeout: 10), "back on the verdict, the demon is fought")
        XCTAssertFalse(app.buttons["rumour.fight"].exists, "the demon is fought once")
        app.navigationBars.buttons["BackButton"].tap()
        // The town keeps its scroll, so the row left from is in view, not the purse.
        XCTAssertTrue(app.buttons["town.eyes"].waitForExistence(timeout: 10), "back in the town")
    }

    /// Scrolls until element is on screen: a list only holds the rows in view.
    private func reveal(_ app: XCUIApplication, _ element: XCUIElement) {
        for _ in 0..<8 where !(element.exists && element.isHittable) { app.swipeUp() }
    }
}
