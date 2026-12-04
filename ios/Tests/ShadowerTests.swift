import XCTest
@testable import TuiLaoShi

/// Shadowing listens once at a time, only while its screen is open, and
/// always lets the microphone go.
@MainActor
final class ShadowerTests: XCTestCase {
    private final class Ear: ShadowEar {
        struct Deaf: Error {}
        var on = false
        var listens = 0
        var fails = false
        var missing: String?
        var waiting: CheckedContinuation<Void, Never>?
        var hold = false
        var report: (@MainActor (String) -> Void)?

        func permission() async -> String? {
            if hold { await withCheckedContinuation { waiting = $0 } }
            return missing
        }
        func listen(_ heard: @escaping @MainActor (String) -> Void) throws {
            XCTAssertFalse(on, "a second tap on the microphone")
            listens += 1
            on = true
            report = heard
            if fails { throw Deaf() }
        }
        func stop() { on = false }
        func close() { on = false }
    }

    private let ear = Ear()
    private lazy var shadower = Shadower(ear: ear, settle: .milliseconds(50))

    /// Starts shadowing as far as the permission question.
    private func ask() async -> Task<Void, Never> {
        ear.hold = true
        let first = Task { await shadower.start() }
        while ear.waiting == nil { await Task.yield() }
        return first
    }

    func testASecondTapOnSpeakListensOnce() async {
        let first = await ask()
        ear.hold = false
        await shadower.start()
        XCTAssertEqual(shadower.state, .asking)
        ear.waiting?.resume()
        await first.value
        XCTAssertEqual(shadower.state, .listening)
        XCTAssertEqual(ear.listens, 1)
    }

    func testClosingStopsTheMicrophone() async {
        await shadower.start()
        XCTAssertTrue(ear.on)
        shadower.close()
        XCTAssertFalse(ear.on)
        XCTAssertEqual(shadower.state, .idle)
    }

    func testClosingWhileAskedNeverListens() async {
        let first = await ask()
        shadower.close()
        ear.waiting?.resume()
        await first.value
        XCTAssertEqual(ear.listens, 0)
        XCTAssertEqual(shadower.state, .idle)
    }

    func testClosingWhileSettlingScoresNothing() async {
        await shadower.start()
        let stop = Task { await shadower.stop(scoring: "你好") }
        while shadower.state != .settling { await Task.yield() }
        shadower.close()
        await stop.value
        XCTAssertEqual(shadower.state, .idle)
    }

    func testAStartThatFailsCanBeTriedAgain() async {
        ear.fails = true
        await shadower.start()
        guard case .failed = shadower.state else { return XCTFail("\(shadower.state)") }
        XCTAssertFalse(ear.on)
        ear.fails = false
        await shadower.start()
        XCTAssertEqual(shadower.state, .listening)
    }

    func testWhatIsMissingIsSaid() async {
        ear.missing = "no microphone"
        await shadower.start()
        XCTAssertEqual(shadower.state, .failed("no microphone"))
        XCTAssertEqual(ear.listens, 0)
    }

    func testLastWordsCountAndAnEarlierTrysDoNot() async {
        await shadower.start()
        let late = ear.report
        shadower.close()
        await shadower.start()
        late?("再见")
        let stop = Task { await shadower.stop(scoring: "你好") }
        while shadower.state != .settling { await Task.yield() }
        ear.report?("你好")
        await stop.value
        guard case .scored(let heard, let result) = shadower.state else { return XCTFail("\(shadower.state)") }
        XCTAssertEqual(heard, "你好")
        XCTAssertEqual(result.percent, 100)
    }
}
