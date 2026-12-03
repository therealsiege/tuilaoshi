import XCTest
@testable import TuiLaoShi

/// An engine call made before the journey is open fails with a reason in
/// the learner's words, which the screens' LoadFailed shows, instead of
/// leaving them spinning.
@MainActor
final class LoadFailedTests: XCTestCase {
    func testACallBeforeTheJourneyOpensSaysWhy() async {
        let engine = Engine()
        do {
            _ = try await engine.progress()
            XCTFail("progress loaded from an engine that isn't open")
        } catch {
            XCTAssertTrue(error.localizedDescription.contains("isn't open"), error.localizedDescription)
        }
        do {
            _ = try await engine.spiderWeb("")
            XCTFail("the web loaded from an engine that isn't open")
        } catch {
            XCTAssertEqual(error as? EngineError, .notOpen)
        }
    }
}
