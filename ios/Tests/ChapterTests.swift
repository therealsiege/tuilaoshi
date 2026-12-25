import TuiLaoShiCore
import XCTest
@testable import TuiLaoShi

/// Chapter 1 as the app reads it from the engine, on the app's own wiki.
@MainActor
final class ChapterTests: XCTestCase {
    private func json(_ get: (NSErrorPointer) -> String) throws -> Data {
        var error: NSError?
        let json = get(&error)
        if let error { throw error }
        return Data(json.utf8)
    }

    func testANewPlayersChapterDecodes() throws {
        let core = try CueCore.open()
        defer { try? core.close() }
        let chapter = try XCTUnwrap(JSONDecoder().decode(Chapter?.self, from: json { core.chapter($0) }))
        XCTAssertEqual(chapter.number, 1)
        XCTAssertFalse(try XCTUnwrap(chapter.opening).isEmpty)
        XCTAssertEqual(chapter.words, .init(chapter: 1, learned: 0, needed: 20, total: 25))
        XCTAssertNil(chapter.line)
        let item = try XCTUnwrap(chapter.toRead, "the scene is still to read")

        let scene = try JSONDecoder().decode(Reading.self, from: json { core.reading(item.id, error: $0) })
        XCTAssertEqual(scene.lines.first?.text, "这是花果山。山上有一个大石头。")
        XCTAssertTrue(scene.lines.allSatisfy { $0.english?.isEmpty == false })

        try core.markChapterRead(1)
        XCTAssertNil(try JSONDecoder().decode(Chapter?.self, from: json { core.chapter($0) })?.toRead)
    }

    func testAnotherChaptersLineDoesNotWaitOnceWritten() throws {
        let core = try CueCore.open()
        defer { try? core.close() }
        try core.reachStage(3) // its record is written up to there
        let chapter = try XCTUnwrap(JSONDecoder().decode(Chapter?.self, from: json { core.chapter($0) }))
        XCTAssertEqual(chapter.number, 3)
        XCTAssertNil(chapter.line)
        XCTAssertNil(chapter.toRead, "UI tests go straight to the battle")
        XCTAssertThrowsError(try json { core.layLine(0, error: $0) })
    }

    func testARecordLineDecodes() throws {
        let line = try JSONDecoder().decode(RecordLine.self, from: Data(
            #"{"chapter":1,"english":"E","tiles":[{"word":"去"},{"word":"学习","laid":true}],"built":"学习","laid":"more"}"#.utf8))
        XCTAssertEqual(line.tiles.map(\.word), ["去", "学习"])
        XCTAssertEqual(line.tiles[1].laid, true)
        XCTAssertEqual(line.built, "学习")
        XCTAssertNil(line.written)
    }

    func testALineNeverBreaksAtAMark() {
        XCTAssertTrue(Punctuation.joins("学习", "。”"))
        XCTAssertTrue(Punctuation.joins("说", "：“"))
        XCTAssertTrue(Punctuation.joins("：“", "你"))
        XCTAssertFalse(Punctuation.joins("：", "“"), "a row may start with the opening quote")
        let marks = Reading.Token(text: "：“", word: false, pinyin: nil, english: nil, inDeck: nil)
        XCTAssertEqual(Punctuation.split([marks]).map(\.text), ["：", "“"])
        XCTAssertFalse(Punctuation.joins("学生", "听"))
        XCTAssertFalse(Punctuation.joins("。", "他"))
    }
}
