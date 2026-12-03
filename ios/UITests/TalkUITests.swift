import XCTest

/// Talking with Claude from camp, signed out: the chat says why it can't
/// answer, and nothing can be sent.
@MainActor
final class TalkUITests: XCTestCase {
    func testChatSignedOutSaysWhy() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-signed-out"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))

        let door = app.buttons["door.talk"]
        for _ in 0..<5 where !door.isHittable { app.swipeUp() }
        door.tap()
        app.buttons["talk.chat"].tap()

        let trouble = app.staticTexts["chat.trouble"]
        XCTAssertTrue(trouble.waitForExistence(timeout: 10))
        XCTAssertTrue(trouble.label.contains("sign in"), trouble.label)
        XCTAssertFalse(app.buttons["chat.send"].isEnabled, "nothing can be sent signed out")

        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = "chat-signed-out"
        a.lifetime = .keepAlways
        add(a)

        app.navigationBars.buttons.element(boundBy: 0).tap()
        app.buttons["talk.spar"].tap()
        XCTAssertTrue(app.staticTexts["spar.trouble"].waitForExistence(timeout: 10))
    }

    func testSettingsLinksThePrivacyPolicy() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-signed-out"]
        app.launch()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 30))
        app.buttons["Settings"].tap()
        let link = app.descendants(matching: .any)["settings.privacy"]
        for _ in 0..<6 where !link.exists || !link.isHittable { app.swipeUp() }
        XCTAssertTrue(link.isHittable)
    }
}
