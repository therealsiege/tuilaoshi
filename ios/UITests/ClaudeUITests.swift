import XCTest

/// The tutor chat end to end, signed in against a stub of the game's
/// server on localhost (-stub-server and -test-token, Debug builds only):
/// a message goes to the server and the tutor's answer comes back, and
/// the server's daily cap is explained plainly.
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
}
