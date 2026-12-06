import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The collection, the shrine, the level check and the mock test, called
/// from Swift the way the app calls them, on the app's own wiki.
final class ChecksTests: XCTestCase {
    private func open() throws -> MobileCore {
        let wiki = try XCTUnwrap(Bundle.main.url(forResource: "wiki", withExtension: nil), "the app bundles its wiki")
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        return try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
    }

    private func decode<T: Decodable>(_: T.Type, _ json: String, _ error: NSError?) throws -> T {
        if let error { throw error }
        return try JSONDecoder().decode(T.self, from: Data(json.utf8))
    }

    func testTheCollectionAndShrineDecodeForANewPilgrim() throws {
        let core = try open()
        defer { try? core.close() }
        var error: NSError?
        let book = try decode(CardCollection.self, core.collection(&error), error)
        XCTAssertEqual(book.tabs.map(\.english), ["Enemies", "Characters"])
        XCTAssertFalse(book.tabs[0].sets.isEmpty)
        XCTAssertTrue(book.tabs[0].sets.allSatisfy { $0.members.allSatisfy { !$0.got && $0.chinese == nil } }, "no enemy met yet")
        let claimed = try decode(CardCollection.self, core.claimSet(0, setID: book.tabs[0].sets[0].id, error: &error), error)
        XCTAssertEqual(claimed.noteErr, true)
        XCTAssertNotEqual(claimed.paid, true)

        let shelf = try decode(ShrineShelf.self, core.shrine(&error), error)
        XCTAssertFalse(shelf.items.isEmpty)
        XCTAssertEqual(shelf.pilgrim.worn.count, 4)
        let staff = try XCTUnwrap(shelf.items.first { $0.state == "sale" })
        let after = try decode(ShrineShelf.self, core.shrineAct(staff.id, error: &error), error)
        XCTAssertNotNil(after.note)
    }

    func testTheLevelCheckAndMockTestAreAnswered() throws {
        let core = try open()
        defer { try? core.close() }
        var error: NSError?
        var check = try decode(LevelCheck.self, core.startCheck(&error), error)
        XCTAssertEqual(check.skills.count, 4)
        XCTAssertTrue(check.asking)
        XCTAssertFalse(check.chinese?.isEmpty ?? true)
        check = try decode(LevelCheck.self, core.checkAnswer(0, error: &error), error)
        XCTAssertNotNil(check.last)
        core.leaveCheck()

        var mock = try decode(MockTest.self, core.startMock(4, audible: false, graded: false, error: &error), error)
        XCTAssertTrue(mock.answering)
        XCTAssertEqual(mock.section, "Reading 阅读", "listening is left out without a voice")
        XCTAssertGreaterThan(mock.secondsLeft ?? 0, 400)
        mock = try decode(MockTest.self, core.mockChoose(0, error: &error), error)
        XCTAssertEqual(mock.number, 2)
        core.leaveMock()
        mock = try decode(MockTest.self, core.mockTest(&error), error)
        XCTAssertFalse(mock.sitting)
    }
}
