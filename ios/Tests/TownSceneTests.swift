import SpriteKit
import XCTest
@testable import TuiLaoShi

/// The town's SpriteKit backdrop: a town with a painting shows it, alive
/// with lanterns, smoke and mist; Reduce Motion leaves it still; a town
/// without a painting has no scene.
@MainActor
final class TownSceneTests: XCTestCase {
    private let phone = CGSize(width: 390, height: 844)

    /// The painting's sprite, which must cover the whole scene.
    private func painting(_ scene: TownScene) throws -> SKSpriteNode {
        let p = try XCTUnwrap(scene.childNode(withName: "//painting") as? SKSpriteNode)
        XCTAssertGreaterThanOrEqual(p.size.width + 0.5, scene.size.width, "the painting fills the width")
        XCTAssertGreaterThanOrEqual(p.size.height + 0.5, scene.size.height, "the painting fills the height")
        return p
    }

    func testATownWithAPaintingShowsIt() throws {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = false
        let scene = try XCTUnwrap(TownScene(town: "changan", size: phone))
        XCTAssertNotNil(try painting(scene).texture)
        XCTAssertEqual(scene.glows.count, TownScene.lanterns.count)
        XCTAssertFalse(scene.emitters.isEmpty, "smoke and mist drift over it")
    }

    func testReduceMotionLeavesThePaintingStill() throws {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = true
        let scene = try XCTUnwrap(TownScene(town: "changan", size: phone))
        XCTAssertNotNil(try painting(scene).texture)
        XCTAssertTrue(scene.emitters.isEmpty)
        XCTAssertTrue(scene.glows.isEmpty)
        XCTAssertFalse(scene.children.contains { $0.hasActions() }, "nothing drifts")
    }

    func testATownWithoutAPaintingHasNoScene() {
        XCTAssertNil(TownScene(town: "nowhere", size: phone))
    }

    func testANewSizeRefillsThePainting() throws {
        defer { Motion.reducedForTests = nil }
        Motion.reducedForTests = false
        let scene = try XCTUnwrap(TownScene(town: "changan", size: phone))
        scene.size = CGSize(width: 844, height: 390)
        _ = try painting(scene)
        XCTAssertEqual(scene.glows.count, TownScene.lanterns.count, "the lanterns are laid once, not twice")
    }
}
