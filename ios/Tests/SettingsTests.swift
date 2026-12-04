import XCTest
@testable import TuiLaoShi

/// Changed settings are saved one at a time, the newest last, and one that
/// can't be saved isn't shown as if it were.
@MainActor
final class SettingsTests: XCTestCase {
    private struct Full: LocalizedError { let errorDescription: String? = "the disk is full" }

    private func settings(_ newWords: Int) -> AppSettings {
        AppSettings(speech: true, effects: true, toneColours: true, reviewChunk: 20, newWords: newWords, difficulty: "adaptive", scheduler: "fsrs")
    }

    func testAFailedSaveGoesBackAndSaysSo() async {
        let keeper = SettingsKeeper()
        await keeper.load { self.settings(10) }
        keeper.change(settings(11)) { _ in throw Full() }
        await keeper.settle()
        XCTAssertEqual(keeper.shown, settings(10))
        XCTAssertEqual(keeper.error, "the disk is full")
        keeper.change(settings(12)) { _ in }
        await keeper.settle()
        XCTAssertEqual(keeper.shown, settings(12))
        XCTAssertNil(keeper.error)
    }

    func testQuickChangesSaveInOrderNewestLast() async {
        let keeper = SettingsKeeper()
        await keeper.load { self.settings(10) }
        var running = 0, saved: [Int] = []
        for n in 11...15 {
            keeper.change(settings(n)) { s in
                running += 1
                XCTAssertEqual(running, 1, "two saves at once")
                try await Task.sleep(for: .milliseconds(s.newWords == 11 ? 60 : 5))
                saved.append(s.newWords)
                running -= 1
            }
            await Task.yield()
        }
        await keeper.settle()
        XCTAssertEqual(saved.last, 15)
        XCTAssertEqual(saved, saved.sorted())
        XCTAssertEqual(keeper.shown, settings(15))
    }

    func testAChangeMadeDuringAFailingSaveIsKept() async {
        let keeper = SettingsKeeper()
        await keeper.load { self.settings(10) }
        keeper.change(settings(11)) { s in
            try await Task.sleep(for: .milliseconds(20))
            if s.newWords == 11 { throw Full() }
        }
        await Task.yield()
        keeper.change(settings(12)) { _ in XCTFail("the save under way takes it") }
        await keeper.settle()
        XCTAssertEqual(keeper.shown, settings(12))
        XCTAssertNil(keeper.error)
    }
}
