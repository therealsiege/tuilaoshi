import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// A town does one thing at a time and keeps what went wrong.
@MainActor
final class TownActionTests: XCTestCase {
    private struct Broken: LocalizedError { var errorDescription: String? { "the disk is full" } }

    func testASecondTapDuringAnActionIsDropped() async {
        let action = TownAction()
        var rests = 0
        var paid: CheckedContinuation<Void, Never>?
        let first = Task { await action.run { rests += 1; await withCheckedContinuation { paid = $0 } } }
        for _ in 0..<1000 where paid == nil { await Task.yield() }
        XCTAssertTrue(action.busy)
        await action.run { rests += 1 }
        paid?.resume()
        await first.value
        XCTAssertEqual(rests, 1)
        XCTAssertFalse(action.busy)
        await action.run { rests += 1 }
        XCTAssertEqual(rests, 2, "once it's over, the next is done")
    }

    func testAFailureIsKeptUntilSomethingWorks() async {
        let action = TownAction()
        await action.run { throw Broken() }
        XCTAssertEqual(action.error, "the disk is full")
        XCTAssertFalse(action.busy)
        await action.run {}
        XCTAssertNil(action.error)
    }

    func testAFailureIsExplained() async {
        let action = TownAction()
        await action.run(explain: { _ in "Claude is away" }) { throw Broken() }
        XCTAssertEqual(action.error, "Claude is away")
    }

    /// Why a second tap on Accuse matters: the engine refuses it, and the
    /// refusal would show beside the verdict.
    func testAnAccusationTappedTwiceIsMadeOnce() async throws {
        let core = try openFixture()
        defer { try? core.close() }
        let handle = CoreHandle(core)
        // Following a rumour asks Claude nothing; only questions do.
        let follow = { (town: String) throws in
            var error: NSError?
            _ = core.openRumour("http://127.0.0.1:9", token: "tok", id_: town, error: &error)
            if let error { throw error }
        }
        let accuse: @MainActor (String) async throws -> RumourState = { town in
            try await Task.detached {
                var error: NSError?
                let json = handle.core.accuse(town, who: 0, error: &error)
                if let error { throw error }
                return try JSONDecoder().decode(RumourState.self, from: Data(json.utf8))
            }.value
        }
        try follow("baoxiang")
        _ = try await accuse("baoxiang")
        do {
            _ = try await accuse("baoxiang")
            XCTFail("the engine took a second accusation")
        } catch { XCTAssertTrue(error.localizedDescription.contains("no rumour"), "\(error)") }

        try follow("changan")
        let action = TownAction()
        var rumour: RumourState?
        let tap: @MainActor () async -> Void = { await action.run { rumour = try await accuse("changan") } }
        async let one: Void = tap()
        async let two: Void = tap()
        _ = await (one, two)
        XCTAssertNotNil(rumour?.verdict)
        XCTAssertNil(action.error)
    }

    private func openFixture() throws -> MobileCore {
        let wiki = try XCTUnwrap(Bundle(for: Self.self).url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        try core.reachStage(26)
        return core
    }

    /// Why a second tap matters: the engine takes it as an answer to the
    /// gate's next question, and counts a miss.
    func testAGateAnswerTappedTwiceIsGivenOnce() async throws {
        let core = try openFixture()
        defer { try? core.close() }
        var error: NSError?
        _ = core.openGate("baoxiang", error: &error)
        XCTAssertNil(error)
        // Two misses show an answer the officer takes.
        _ = core.answerGate("baoxiang", answer: "？", error: &error)
        let missed = try JSONDecoder().decode(GateState.self, from: Data(core.answerGate("baoxiang", answer: "？", error: &error).utf8))
        let sample = try XCTUnwrap(missed.sample)

        let action = TownAction()
        let handle = CoreHandle(core)
        var gate: GateState?
        let give: @MainActor () async -> Void = {
            await action.run {
                gate = try await Task.detached {
                    var error: NSError?
                    let json = handle.core.answerGate("baoxiang", answer: sample, error: &error)
                    if let error { throw error }
                    return try JSONDecoder().decode(GateState.self, from: Data(json.utf8))
                }.value
            }
        }
        async let one: Void = give()
        async let two: Void = give()
        _ = await (one, two)
        XCTAssertEqual(gate?.number, 2)
        XCTAssertEqual(gate?.missed, false)
        XCTAssertNil(gate?.english, "the second question hasn't been missed")
    }
}
