import XCTest
@testable import TuiLaoShi

/// The Random Mix asks each card in one of the four flashcard modes,
/// chosen by the card so it stays put, and a sentence only for a card
/// with one to fill.
final class RandomMixTests: XCTestCase {
    private func card(_ id: String, cloze: String? = nil) -> Card {
        Card(id: id, chinese: "书", pinyin: "shū", english: "book", examples: nil, cloze: cloze, sentence: nil, new: nil)
    }

    func testEachCardHasOneModeAndAllFourComeUp() {
        var seen = Set<StudyMode>()
        for i in 0..<200 {
            let c = card("characters/c\(i).md", cloze: "我有一本＿。")
            let mode = StudyMode.random.asking(c)
            XCTAssertEqual(mode, StudyMode.random.asking(c), "a card's mode stays put")
            XCTAssertTrue([.recognition, .production, .listening, .sentence].contains(mode))
            seen.insert(mode)
        }
        XCTAssertEqual(seen.count, 4, "every mode comes up: \(seen)")
    }

    func testASentenceOnlyWithOneToFill() {
        for i in 0..<200 {
            XCTAssertNotEqual(StudyMode.random.asking(card("characters/c\(i).md")), .sentence)
        }
    }

    func testTheOtherModesAskAsThemselves() {
        for mode in StudyMode.allCases where mode != .random {
            XCTAssertEqual(mode.asking(card("characters/shu1.md")), mode)
        }
        XCTAssertEqual(StudyMode.random.kind, "drill")
    }

    func testAGrammarCardIsAskedInRecognition() {
        for i in 0..<50 {
            let pattern = Card(id: "grammar/g\(i).md", chinese: "Subject + 把 + Object + Verb", pinyin: "", english: "the ba construction",
                               examples: nil, cloze: nil, sentence: nil, new: nil, kind: "grammar")
            XCTAssertEqual(StudyMode.random.asking(pattern), .recognition)
        }
    }
}
