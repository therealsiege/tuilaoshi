import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// Every engine read the app makes without the game's server, called on
/// the fixture wiki and decoded with the app's own types: a field renamed
/// or retyped in Go fails here instead of breaking a screen at run time.
@MainActor
final class DecodeContractTests: XCTestCase {
    private func openEngine() throws -> (Engine, MobileCore) {
        let wiki = try XCTUnwrap(Bundle(for: DecodeContractTests.self).url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        return (Engine(opened: core), core)
    }

    func testEveryReadDecodes() async throws {
        let (engine, core) = try openEngine()
        defer { try? core.close() }
        let reads: [(String, () async throws -> Void)] = [
            ("settings", { _ = try await engine.settings() }),
            ("today", { _ = try await engine.today() }),
            ("dueCards", { _ = try await engine.dueCards(limit: 10) }),
            ("letter", { _ = try await engine.letter() }),
            ("gazette", { _ = try await engine.gazette() }),
            ("diary", { _ = try await engine.diary() }),
            ("progress", { _ = try await engine.progress() }),
            ("spiderWeb", { _ = try await engine.spiderWeb("") }),
            ("road", { _ = try await engine.road() }),
            ("trail", { _ = try await engine.trail() }),
            ("towns", { _ = try await engine.towns() }),
            ("campFights", { _ = try await engine.campFights() }),
            ("storyteller", { _ = try await engine.storyteller() }),
            ("readings", { _ = try await engine.readings() }),
            ("collection", { _ = try await engine.collection() }),
            ("shrine", { _ = try await engine.shrine() }),
            ("party", { _ = try await engine.party() }),
            ("levelCheck", { _ = try await engine.levelCheck() }),
            ("mockTest", { _ = try await engine.mockTest() }),
        ]
        for (name, read) in reads {
            do {
                try await read()
            } catch let error as DecodingError {
                XCTFail("\(name): the app can't decode the engine's JSON: \(error)")
            } catch {
                XCTFail("\(name): \(error.localizedDescription)")
            }
        }
    }
}
