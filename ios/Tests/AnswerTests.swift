import XCTest
@testable import TuiLaoShi

/// A typed answer is compared without the marks an input method adds around
/// it, as the engine's model.TrimAnswer does.
final class AnswerTests: XCTestCase {
    func testTheMarksAroundAnAnswerAreIgnored() {
        for (typed, want) in [("书", "书"), ("书。", "书"), (" 书 ", "书"), ("“书”", "书"), ("「书」", "书"), ("书！", "书"),
                              ("你好，朋友", "你好，朋友"), ("书本", "书本"), ("。", "")] {
            XCTAssertEqual(StudySession.trimAnswer(typed), want, typed)
        }
    }
}
