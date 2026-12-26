@testable import TuiLaoShi
import XCTest

final class BattleTests: XCTestCase {
    private func battle(asking number: Int) throws -> Battle {
        let json = """
        {"kind":"encounter","foe":{"name":"小妖","hp":9,"maxHP":9},"player":{"name":"唐僧","hp":9,"maxHP":9},
         "fight":1,"foes":["小妖"],"party":[],"abilities":[],"combo":0,"maxCombo":0,
         "question":{"number":\(number),"prompt":"书","mode":"pinyin","category":"pinyin","seconds":10}}
        """
        return try JSONDecoder().decode(Battle.self, from: Data(json.utf8))
    }

    /// The answer box and the timer start again, though the prompt is the same.
    func testAWordAskedTwiceRunningIsAskedAnew() throws {
        let first = try battle(asking: 1)
        XCTAssertTrue(first.asksAnew(after: nil))
        XCTAssertTrue(try battle(asking: 2).asksAnew(after: first))
        XCTAssertFalse(try battle(asking: 1).asksAnew(after: first))
    }

    /// The word is shown large in the engine's own wordings; other prompts
    /// keep their whole line.
    func testTheWordAskedAboutIsTakenFromThePrompt() {
        func asked(_ prompt: String) -> [String?] {
            let q = Battle.Question(number: 1, prompt: prompt, mode: "choose", category: "", choices: nil, tiles: nil, built: nil, seconds: nil).asked
            return [q.word, q.line]
        }
        XCTAssertEqual(asked("What does 相信 mean?"), ["相信", "What does it mean?"])
        XCTAssertEqual(asked("What is the pinyin for 相信?"), ["相信", "What is its pinyin?"])
        XCTAssertEqual(asked("Type the pinyin for 相信, with tone numbers (ni3 hao3)"), ["相信", "Type its pinyin, with tone numbers (ni3 hao3)"])
        let other = "Which Chinese word means \"to believe\"?"
        XCTAssertEqual(asked(other), [nil, other])
    }
}
