import XCTest

/// The cut-off check against a fixture (-cut-off-sample): XCUI calls a
/// button hittable when its label reads "…" or it hangs off the screen, so
/// the check must catch both and pass the button that fits.
@MainActor
final class CutOffUITests: XCTestCase {
    func testTheCutOffCheckCatchesWhatIsHittableMisses() throws {
        continueAfterFailure = true
        let app = XCUIApplication()
        app.launchArguments = ["-fresh-progress", "-quiet", "-cut-off-sample"]
        app.launch()
        let fits = app.buttons["sample.fits"]
        let squeezed = app.buttons["sample.squeezed"]
        let midWord = app.buttons["sample.midWord"]
        let offEdge = app.buttons["sample.offEdge"]
        XCTAssertTrue(fits.waitForExistence(timeout: 30))
        for b in [fits, squeezed, midWord, offEdge] {
            XCTAssertTrue(b.isHittable, "\(b.identifier): XCUI calls it hittable")
        }
        XCTAssertNil(fits.cutOff(in: app), "a button that fits is whole")
        XCTAssertNotNil(squeezed.cutOff(in: app), "a label that reads … is cut off")
        XCTAssertNotNil(midWord.cutOff(in: app), "a label broken mid-word is cut off")
        XCTAssertNotNil(offEdge.cutOff(in: app), "a button past the screen's edge is cut off")
    }
}
