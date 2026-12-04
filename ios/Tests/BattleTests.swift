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
}
