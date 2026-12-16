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

    func testEveryTerrainHasWeather() {
        for terrain in ["cave", "desert", "fire", "forest", "mountain", "palace", "river"] {
            XCTAssertNotNil(Weather(terrain: terrain), terrain)
        }
    }
}
