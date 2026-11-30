import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The White Bone Demon's disguises and the camp fights, called from Swift
/// the way the app calls them, on the app's own wiki.
final class BaiguTests: XCTestCase {
    private func open() throws -> MobileCore {
        let wiki = try XCTUnwrap(Bundle.main.url(forResource: "wiki", withExtension: nil), "the app bundles its wiki")
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        return try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
    }

    private func battle(_ json: String, _ error: NSError?) throws -> Battle {
        if let error { throw error }
        return try JSONDecoder().decode(Battle.self, from: Data(json.utf8))
    }

    func testTheWhiteBoneDemonsDisguisesDecodeAndAnswer() throws {
        let core = try open()
        defer { try? core.close() }
        try core.reachStage(20)

        var error: NSError?
        var b = try battle(core.startStage(&error), error)
        let bg = try XCTUnwrap(b.baigu, "stage 20 is her disguises")
        XCTAssertEqual(b.kind, "baigu")
        XCTAssertEqual(b.foe.name, "白骨精")
        XCTAssertNil(b.question)
        XCTAssertEqual(bg.disguises.map(\.name), ["村姑", "老妇人", "老公公"])
        XCTAssertEqual(bg.phase, "ask")
        XCTAssertEqual(bg.choices.count, 3)
        XCTAssertFalse(bg.tokens.isEmpty)

        b = try battle(core.baiguChoose(0, error: &error), error)
        let answered = try XCTUnwrap(b.baigu)
        XCTAssertTrue(["right", "wrong"].contains(answered.phase))
        XCTAssertEqual(answered.choices.filter { $0.right == true }.count, 1, "the right choice shows once answered")
        XCTAssertNotNil(answered.english)
        b = try battle(core.baiguNext(&error), error)
        XCTAssertEqual(b.baigu?.phase, "ask")
        XCTAssertEqual(b.baigu?.now, answered.phase == "right" ? 1 : 0)
        try core.leaveBattle()
    }

    func testCampFightsDecodeForANewPilgrim() throws {
        let core = try open()
        defer { try? core.close() }
        var error: NSError?
        let json = core.campFights(&error)
        XCTAssertNil(error)
        let fights = try JSONDecoder().decode(CampFights.self, from: Data(json.utf8))
        XCTAssertEqual(fights.inner.name, "心魔")
        XCTAssertFalse(fights.inner.awake)
        XCTAssertNil(fights.nightmare)
    }
}
