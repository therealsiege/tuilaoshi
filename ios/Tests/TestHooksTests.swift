import XCTest
@testable import TuiLaoShi

/// The UI tests' launch arguments, read in a Debug build (the tests run
/// one); a release build compiles them out.
final class TestHooksTests: XCTestCase {
    func testFlagsAndValuesAreRead() {
        let args = ["app", "-fresh-progress", "-reach-stage", "12", "-stub-server"]
        XCTAssertTrue(TestHooks.has("-fresh-progress", in: args))
        XCTAssertFalse(TestHooks.has("-at-lair", in: args))
        XCTAssertEqual(TestHooks.value("-reach-stage", in: args), "12")
        XCTAssertNil(TestHooks.value("-stub-server", in: args), "a flag with nothing after it has no value")
        XCTAssertNil(TestHooks.value("-test-token", in: args))
    }
}
