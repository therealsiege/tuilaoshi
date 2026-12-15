import SpriteKit
import XCTest
@testable import TuiLaoShi

/// The battle's SpriteKit scene: a new foe steps in and the same one
/// doesn't again, a hit shows its damage, the incense burns down and
/// goes out, and the battle's end leaves no stick burning.
@MainActor
final class BattleSceneTests: XCTestCase {
    private let soldier = Battle.Fighter(name: "妖兵", english: "Demon soldier", rank: "minion", portrait: nil, hp: 30, maxHP: 30)

    func testANewFoeStepsInOnce() {
        let scene = BattleScene(size: CGSize(width: 360, height: 200))
        scene.show(soldier, key: "1 妖兵", boss: false)
        XCTAssertEqual(scene.foeKey, "1 妖兵")
        scene.show(soldier, key: "1 妖兵", boss: false)
        XCTAssertEqual(scene.foeKey, "1 妖兵")
        scene.show(soldier, key: "2 妖兵", boss: false) // a stage's next fight, the same kind of foe
        XCTAssertEqual(scene.foeKey, "2 妖兵")
    }

    func testAHitShowsItsDamage() {
        let scene = BattleScene(size: CGSize(width: 360, height: 200))
        scene.show(soldier, key: "1 妖兵", boss: false)
        scene.strike(correct: true, damage: 12)
        let shown = scene.children.flatMap { [$0] + $0.children }.compactMap { $0 as? SKLabelNode }.filter { $0.name == "damage" }
        XCTAssertEqual(shown.map(\.text), ["-12"])
        scene.strike(correct: false, damage: nil)
        let after = scene.children.flatMap { [$0] + $0.children }.filter { $0.name == "damage" }
        XCTAssertEqual(after.count, 1, "a miss shows no damage")
    }

    func testTheIncenseBurnsDownAndGoesOut() {
        let scene = BattleScene(size: CGSize(width: 360, height: 200))
        XCTAssertNil(scene.incenseLeft, "no stick until a question burns")
        scene.burn(1)
        XCTAssertEqual(scene.incenseLeft, 1)
        scene.burn(0.25)
        XCTAssertEqual(scene.incenseLeft, 0.25)
        scene.burn(-1)
        XCTAssertEqual(scene.incenseLeft, 0)
        scene.end(won: true)
        XCTAssertNil(scene.incenseLeft)
    }
}

/// With Reduce Motion on, the scenes keep still: no weather or haze.
@MainActor
final class StillSceneTests: XCTestCase {
    private func emitters(_ node: SKNode) -> Int {
        node.children.reduce(node is SKEmitterNode ? 1 : 0) { $0 + emitters($1) }
    }

    func testReduceMotionDrawsNoWeather() {
        let boss = Battle.Fighter(name: "白骨精", english: nil, rank: "boss", portrait: nil, hp: 50, maxHP: 50)
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = false
        let moving = BattleScene(size: CGSize(width: 360, height: 200))
        moving.show(boss, key: "1", boss: true)
        XCTAssertGreaterThan(emitters(moving), 0)
        Motion.reducedForTests = true
        let still = BattleScene(size: CGSize(width: 360, height: 200))
        still.show(boss, key: "1", boss: true)
        still.end(won: true)
        XCTAssertEqual(emitters(still), 0)
    }
}
