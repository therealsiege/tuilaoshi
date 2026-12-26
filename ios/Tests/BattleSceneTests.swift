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

/// A painted foe lives: its painting breathes through a warp mesh that
/// leaves the frame's edges and the ground still; with Reduce Motion it
/// is a still painting.
@MainActor
final class LivingPaintingTests: XCTestCase {
    // A painted foe with no layers: one painting that breathes.
    private let bear = Battle.Fighter(name: "黄风怪", english: "Yellow Wind Demon", rank: "boss", portrait: "portrait-黄风怪", hp: 80, maxHP: 80)

    private func painting(_ scene: SKScene) -> SKSpriteNode? {
        scene.childNode(withName: "//painting") as? SKSpriteNode
    }

    func testAPaintedFoeBreathes() throws {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = false
        let scene = BattleScene(size: CGSize(width: 390, height: 250))
        scene.show(bear, key: "1", boss: true)
        let art = try XCTUnwrap(painting(scene), "the portrait should be shown as a painting")
        XCTAssertNotNil(art.action(forKey: "breathe"))
        XCTAssertNotNil(art.warpGeometry)
        XCTAssertGreaterThanOrEqual(art.size.width, scene.frameSize.width, "the painting fills its frame")
        XCTAssertGreaterThanOrEqual(art.size.height, scene.frameSize.height)
    }

    func testALayeredFoeBreathesInFrontOfItsPlace() throws {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = false
        let imp = Battle.Fighter(name: "混世小妖", english: "Imp of the Havoc Monster", rank: "minion", portrait: "portrait-混世小妖", hp: 36, maxHP: 36)
        let scene = BattleScene(size: CGSize(width: 390, height: 250))
        scene.show(imp, key: "1", boss: false)
        let place = try XCTUnwrap(painting(scene), "the place without the figure")
        let figure = try XCTUnwrap(scene.childNode(withName: "//figure") as? SKSpriteNode, "the figure on its own layer")
        XCTAssertGreaterThan(figure.zPosition, place.zPosition)
        XCTAssertNotNil(figure.action(forKey: "breathe"), "the figure breathes")
        XCTAssertNil(place.action(forKey: "breathe"), "the place only drifts")
        XCTAssertNotNil(place.action(forKey: "drift"))
        XCTAssertNotNil(figure.action(forKey: "drift"))
    }

    /// The scene is made before the screen sizes it: the painting must fill
    /// the size it ends up with, not the one it was first painted at.
    func testThePaintingRefitsWhenTheScreenSizesTheScene() throws {
        let scene = BattleScene(size: CGSize(width: 390, height: 300))
        scene.show(bear, key: "1", boss: true)
        scene.size = CGSize(width: 430, height: 640)
        let art = try XCTUnwrap(painting(scene))
        XCTAssertEqual(scene.frameSize, scene.size, "the painting's frame is the whole scene")
        XCTAssertGreaterThanOrEqual(art.size.width, 430)
        XCTAssertGreaterThanOrEqual(art.size.height, 640)
        XCTAssertEqual(art.position.y + art.size.height / 2, 320, accuracy: 0.5, "its top, with the head, is kept")
    }

    func testABeatenFoeLeavesItsPlaceEmpty() throws {
        let imp = Battle.Fighter(name: "混世小妖", english: nil, rank: "minion", portrait: "portrait-混世小妖", hp: 0, maxHP: 36)
        let scene = BattleScene(size: CGSize(width: 390, height: 560))
        scene.show(imp, key: "1", boss: false)
        scene.end(won: true)
        let figure = try XCTUnwrap(scene.childNode(withName: "//figure"))
        XCTAssertNotNil(figure.action(forKey: "vanish"), "the foe goes")
        XCTAssertNil(painting(scene)?.action(forKey: "vanish"), "its place stays")
    }

    /// The fade must be on the painting itself: on the node around it, it
    /// didn't show.
    func testABeatenFoeInASinglePaintingPales() throws {
        let scene = BattleScene(size: CGSize(width: 390, height: 560))
        scene.show(bear, key: "1", boss: true)
        scene.end(won: true)
        XCTAssertNotNil(try XCTUnwrap(painting(scene)).action(forKey: "pale"))
    }

    func testTheEdgesAndTheFeetHoldStill() {
        let g = LivingPainting.grid(breath: 1, swing: 1)
        let n = (LivingPainting.columns + 1) * (LivingPainting.rows + 1)
        var moved = false
        for i in 0..<n {
            let c = i % (LivingPainting.columns + 1), r = i / (LivingPainting.columns + 1)
            let from = g.sourcePosition(at: i), to = g.destPosition(at: i)
            if c == 0 || c == LivingPainting.columns || r == 0 || r == LivingPainting.rows {
                XCTAssertEqual(from, to, "edge point \(c), \(r) moved")
            }
            if from.y <= LivingPainting.feet { XCTAssertEqual(from.y, to.y, accuracy: 0.0001, "the feet lifted") }
            if distance(from, to) > 0.003 { moved = true }
        }
        XCTAssertTrue(moved, "a full breath moves the figure")
        let rest = LivingPainting.grid(breath: 0, swing: 0)
        for i in 0..<n { XCTAssertEqual(rest.sourcePosition(at: i), rest.destPosition(at: i)) }
    }

    func testReduceMotionShowsAStillPainting() throws {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = true
        let scene = BattleScene(size: CGSize(width: 390, height: 250))
        scene.show(bear, key: "1", boss: true)
        let art = try XCTUnwrap(painting(scene))
        XCTAssertNil(art.action(forKey: "breathe"))
        XCTAssertNil(art.action(forKey: "drift"))
        XCTAssertNil(art.warpGeometry)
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
