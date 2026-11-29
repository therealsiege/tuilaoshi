import XCTest

/// The White Bone Demon's tribulation by touch: from a fresh install with
/// the first nineteen tribulations behind (-reach-stage 20), open hers
/// from camp (-open-tribulation), face the village girl, unmask her, and
/// go on to what comes next.
@MainActor
final class BaiguUITests: XCTestCase {
    func testTheVillageGirlIsFacedAndUnmasked() throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-reach-stage", "20", "-open-tribulation"]
        app.launch()

        let disguise = app.staticTexts["baigu.disguise"]
        XCTAssertTrue(disguise.waitForExistence(timeout: 60), "her disguises should open")
        XCTAssertTrue(disguise.label.hasPrefix("村姑"), "the village girl comes first: \(disguise.label)")
        XCTAssertTrue(app.staticTexts["baigu.question"].exists)
        XCTAssertTrue(app.descendants(matching: .any)["baigu.passage"].exists, "her words are read")
        shot(app, "baigu")

        app.buttons["baigu.choice.0"].tap()
        let next = app.buttons["baigu.next"]
        XCTAssertTrue(next.waitForExistence(timeout: 10), "an answer says whether she was seen through")
        shot(app, "baigu-answered")
        let seen = next.label != "Face her again"
        next.tap()
        let after = NSPredicate(format: "label BEGINSWITH %@", seen ? "老妇人" : "村姑")
        wait(for: [XCTNSPredicateExpectation(predicate: after, object: disguise)], timeout: 10)
        XCTAssertFalse(app.buttons["baigu.next"].exists, "the next round waits for an answer")

        app.buttons["battle.flee"].tap()
        XCTAssertTrue(app.staticTexts["camp.due"].waitForExistence(timeout: 10), "back to camp")
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        let a = XCTAttachment(screenshot: app.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }
}
