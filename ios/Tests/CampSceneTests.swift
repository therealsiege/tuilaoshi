import SpriteKit
import XCTest
@testable import TuiLaoShi

/// Camp's SpriteKit campfire: one seat a member of the party (the pilgrim
/// always among them), the solar term's weather, the hour's sky, and a
/// still frame under Reduce Motion.
@MainActor
final class CampSceneTests: XCTestCase {
    private let party = ["唐僧", "孙悟空", "猪八戒", "沙僧"]

    /// Every emitter in the scene, however deep.
    private func emitters(_ node: SKNode) -> [SKEmitterNode] {
        node.children.flatMap { child -> [SKEmitterNode] in
            if let e = child as? SKEmitterNode { return [e] }
            return emitters(child)
        }
    }

    func testOneSeatForEachMemberOfTheParty() {
        let scene = CampScene(size: CGSize(width: 390, height: 140), hour: 12)
        scene.show(party: party, term: "冬至")
        XCTAssertEqual(scene.seated, 4)
        scene.show(party: Array(party.prefix(2)), term: "冬至")
        XCTAssertEqual(scene.seated, 2)
        scene.show(party: [], term: "冬至") // a new pilgrim sits alone
        XCTAssertEqual(scene.seated, 1)
        scene.show(party: ["孙悟空"], term: "冬至")
        XCTAssertEqual(scene.seated, 2)
    }

    func testTheTermBringsItsWeather() {
        XCTAssertEqual(TermWeather(term: "冬至"), .snow)
        XCTAssertEqual(TermWeather(term: "大寒"), .snow)
        XCTAssertEqual(TermWeather(term: "清明"), .rain)
        XCTAssertEqual(TermWeather(term: "立春"), .petals)
        XCTAssertEqual(TermWeather(term: "霜降"), .leaves)
        XCTAssertNil(TermWeather(term: "夏至"))
        XCTAssertNil(TermWeather(term: ""))
        let scene = CampScene(size: CGSize(width: 390, height: 140), hour: 12)
        scene.show(party: party, term: "谷雨")
        XCTAssertEqual(scene.weather, .rain)
    }

    func testTheSkyFollowsTheHour() {
        XCTAssertTrue(CampScene(size: .zero, hour: 22).isNight)
        XCTAssertTrue(CampScene(size: .zero, hour: 4).isNight)
        XCTAssertFalse(CampScene(size: .zero, hour: 9).isNight)
    }

    func testReduceMotionIsAStillFrame() {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = false
        let moving = CampScene(size: CGSize(width: 390, height: 140), hour: 21)
        moving.show(party: party, term: "冬至")
        XCTAssertEqual(emitters(moving).count, 3) // flames, embers, snow

        Motion.reducedForTests = true
        let still = CampScene(size: CGSize(width: 390, height: 140), hour: 21)
        still.show(party: party, term: "冬至")
        XCTAssertTrue(emitters(still).isEmpty)
        XCTAssertEqual(still.seated, 4)
    }
}
