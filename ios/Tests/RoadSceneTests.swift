import SpriteKit
import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The road's SpriteKit scene over the engine's first region: the pilgrim
/// stands where the engine says, a tap on a neighbouring cell or a swipe
/// asks for that one step, and every terrain has its weather.
@MainActor
final class RoadSceneTests: XCTestCase {
    private func firstRegion() throws -> RoadMap {
        let core = try CueCore.open()
        defer { try? core.close() }
        var error: NSError?
        let json = core.road(&error)
        if let error { throw error }
        return try JSONDecoder().decode(RoadMap.self, from: Data(json.utf8))
    }

    func testThePilgrimStandsWhereTheEngineSays() throws {
        let map = try firstRegion()
        let scene = RoadScene(size: CGSize(width: 390, height: 400))
        scene.show(map, cell: 30, pos: map.pos)
        XCTAssertEqual(scene.pilgrimAt, scene.point(map.pos))
        let east = RoadPoint(x: map.pos.x + 1, y: map.pos.y)
        scene.show(map, cell: 30, pos: east)
        scene.finishWalking()
        XCTAssertEqual(scene.pilgrimAt, scene.point(east))
    }

    func testATapOrASwipeAsksForOneStep() throws {
        let map = try firstRegion()
        let scene = RoadScene(size: CGSize(width: 390, height: 400))
        scene.show(map, cell: 30, pos: map.pos)
        var steps: [[Int]] = []
        scene.onStep = { steps.append([$0, $1]) }
        let here = scene.point(map.pos)
        scene.touched(from: here, to: here) // the pilgrim's own cell: no step
        let south = CGPoint(x: here.x, y: here.y - 30)
        scene.touched(from: south, to: south)
        scene.touched(from: here, to: CGPoint(x: here.x - 60, y: here.y + 5)) // a swipe west
        scene.touched(from: here, to: CGPoint(x: here.x + 3, y: here.y + 50)) // a swipe north
        let far = CGPoint(x: here.x + 90, y: here.y)
        scene.touched(from: far, to: far) // three cells off: no step
        XCTAssertEqual(steps, [[0, 1], [-1, 0], [0, -1]])
    }

    func testTangsengWalksTheWayHeSteps() throws {
        let map = try firstRegion()
        let scene = RoadScene(size: CGSize(width: 390, height: 400))
        scene.show(map, cell: 30, pos: map.pos)
        XCTAssertTrue(scene.drawsTheWalk, "the Pilgrim sprite atlas is in the app")
        XCTAssertEqual(scene.facing, .down)
        let steps: [(Int, Int, PilgrimWalk.Facing)] = [(1, 0, .right), (0, -1, .up), (-1, 0, .left), (0, 1, .down)]
        var at = map.pos
        for (dx, dy, way) in steps {
            at = RoadPoint(x: at.x + dx, y: at.y + dy)
            scene.show(map, cell: 30, pos: at)
            scene.finishWalking()
            XCTAssertEqual(scene.facing, way)
            XCTAssertEqual(scene.pilgrimAt, scene.point(at))
        }
    }

    func testEveryFacingHasAWholeStride() throws {
        let walk = try XCTUnwrap(PilgrimWalk())
        for facing in PilgrimWalk.Facing.allCases {
            XCTAssertEqual(walk.frames[facing]?.count, PilgrimWalk.framesPerStride, facing.rawValue)
            XCTAssertEqual(walk.step(facing, half: 0).count, 4)
            XCTAssertNotEqual(walk.step(facing, half: 0).first, walk.step(facing, half: 1).first)
        }
        XCTAssertNil(PilgrimWalk.Facing(dx: 0, dy: 0))
        XCTAssertEqual(PilgrimWalk.Facing(dx: 0, dy: 1), .down) // y grows down the screen
    }

    func testReduceMotionStillTurnsHim() throws {
        Motion.reducedForTests = true
        defer { Motion.reducedForTests = nil }
        let map = try firstRegion()
        let scene = RoadScene(size: CGSize(width: 390, height: 400))
        scene.show(map, cell: 30, pos: map.pos)
        scene.show(map, cell: 30, pos: RoadPoint(x: map.pos.x - 1, y: map.pos.y))
        XCTAssertEqual(scene.facing, .left)
    }

    func testEveryTerrainHasWeather() {
        for terrain in ["cave", "desert", "fire", "forest", "mountain", "palace", "river"] {
            XCTAssertNotNil(Weather(terrain: terrain), terrain)
        }
    }
}
