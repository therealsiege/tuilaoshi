import AVFoundation
import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The seven game cues, made in the app: each a short WAV the phone can
/// play, none silent or clipped. Camp chimes on a milestone, not a loss.
final class CueTests: XCTestCase {
    func testEveryCueIsAShortPlayableSound() throws {
        for cue in Cue.allCases {
            let samples = cue.samples
            let seconds = Double(samples.count) / Cue.sampleRate
            XCTAssertGreaterThan(seconds, 0.2, "\(cue)")
            XCTAssertLessThan(seconds, 2, "\(cue) is a cue, not a tune")
            let peak = samples.map(abs).max() ?? 0
            XCTAssertEqual(peak, 0.8, accuracy: 0.01, "\(cue) is levelled")
            XCTAssertEqual(samples.first ?? 1, 0, accuracy: 0.01, "\(cue) starts without a click")
            let player = try AVAudioPlayer(data: cue.wav)
            XCTAssertEqual(player.duration, seconds, accuracy: 0.01, "\(cue)")
        }
    }

    func testTheCuesSoundDifferent() {
        let all = Cue.allCases.map(\.notes)
        XCTAssertEqual(Set(all.map { $0.map(\.hz) }).count, Cue.allCases.count)
    }

    func testCampChimesOnAMilestoneOnly() throws {
        let core = try CueCore.open()
        defer { try? core.close() }
        var error: NSError?
        let json = core.camp(&error)
        if let error { throw error }
        let camp = try JSONDecoder().decode(Camp.self, from: Data(json.utf8))
        XCTAssertFalse(camp.risesFrom(camp))
        func with(_ key: String, _ by: Int) throws -> Camp {
            var m = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(json.utf8)) as? [String: Any])
            m[key] = (m[key] as? Int ?? 0) + by
            return try JSONDecoder().decode(Camp.self, from: JSONSerialization.data(withJSONObject: m))
        }
        XCTAssertTrue(try with("level", 1).risesFrom(camp))
        XCTAssertTrue(try with("rankLevel", 1).risesFrom(camp))
        XCTAssertTrue(try with("bosses", 1).risesFrom(camp))
        XCTAssertFalse(try with("rankLevel", -1).risesFrom(camp), "a rank lost is no breakthrough")
    }
}

/// A core on the app's own wiki and fresh progress.
enum CueCore {
    static func open() throws -> MobileCore {
        let wiki = try XCTUnwrap(Bundle.main.url(forResource: "wiki", withExtension: nil), "the app bundles its wiki")
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        return try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
    }
}
