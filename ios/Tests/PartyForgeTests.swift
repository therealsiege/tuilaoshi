import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The party, the duel and the forge, called from Swift the way the app
/// calls them, on the app's own wiki. Signed out, Claude's parts say so.
final class PartyForgeTests: XCTestCase {
    private func open() throws -> MobileCore {
        let wiki = try XCTUnwrap(Bundle.main.url(forResource: "wiki", withExtension: nil), "the app bundles its wiki")
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        return try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
    }

    private func decoded<T: Decodable>(_: T.Type, _ json: String, _ error: NSError?) throws -> T {
        if let error { throw error }
        return try JSONDecoder().decode(T.self, from: Data(json.utf8))
    }

    func testThePartyDecodesWithItsScenesClosed() throws {
        let core = try open()
        defer { try? core.close() }
        try core.reachStage(20)
        var error: NSError?
        let party = try decoded(Party.self, core.party(&error), error)
        XCTAssertEqual(party.members.count, 4)
        let wukong = try XCTUnwrap(party.members.first { $0.name == "孙悟空" })
        XCTAssertTrue(wukong.joined)
        XCTAssertTrue(wukong.talks && wukong.duels)
        XCTAssertEqual(wukong.rank, "相识")
        XCTAssertEqual(wukong.scenes.first?.open, false)
        XCTAssertEqual(wukong.scenes.first?.opensAt, "同行")

        _ = core.bondScene("孙悟空", n: 0, error: &error)
        XCTAssertTrue(error?.localizedDescription.contains("同行") == true, "a closed scene is refused: \(String(describing: error))")
    }

    func testClaudesPartsSayPlainlyWhenSignedOut() throws {
        let core = try open()
        defer { try? core.close() }
        var error: NSError?
        _ = core.startDuel("", token: "", name: "孙悟空", error: &error)
        XCTAssertTrue(error?.localizedDescription.contains("Sign in") == true, "\(String(describing: error))")
        error = nil
        _ = core.startTalk("", token: "", name: "孙悟空", error: &error)
        XCTAssertNotNil(error, "a disciple not yet joined isn't talked with, nor anyone signed out")
    }

    func testTheSampleIsForged() throws {
        let core = try open()
        defer { try? core.close() }
        core.forgeSample(true)
        var error: NSError?
        var f = try decoded(Forge.self, core.startForge("", token: "", error: &error), error)
        XCTAssertEqual(f.state, "forging")
        XCTAssertEqual(f.slots, 2)
        XCTAssertNil(f.chinese, "the character is shown by sound and meaning")
        let parts = try XCTUnwrap(Self.sample[f.pinyin ?? ""], "a sample character: \(f.pinyin ?? "")")
        for p in parts {
            let i = try XCTUnwrap(f.tray.firstIndex(of: p))
            f = try decoded(Forge.self, core.forgePick(i, error: &error), error)
        }
        f = try decoded(Forge.self, core.forgeStrike(&error), error)
        XCTAssertEqual(f.state, "struck")
        XCTAssertEqual(f.right, true)
        XCTAssertNotNil(f.chinese)
        try core.endForge()
    }

    /// The sample's characters by their pinyin (mobile/forge.go).
    static let sample: [String: [String]] = [
        "hǎo": ["女", "子"], "hé": ["氵", "可"], "lín": ["木", "木"], "míng": ["日", "月"],
        "mā": ["女", "马"], "xiǎng": ["相", "心"], "nǐ": ["亻", "尔"], "tā": ["亻", "也"],
    ]
}
