import SpriteKit
import SwiftUI

/// The road drawn with SpriteKit: the region's painting with its tiles
/// over it, the pilgrim walking cell to cell, the open tribulation
/// pulsing, and the region's weather drifting across (leaves in a forest,
/// embers by the Flaming Mountains). A camera keeps on the pilgrim. The
/// rules stay in the Go engine; the scene only shows the RoadMap it is
/// given and reports where the learner tapped or swiped.
@MainActor
final class RoadScene: SKScene {
    /// One step asked for by a tap on a neighbouring cell or a swipe.
    var onStep: ((Int, Int) -> Void)?

    private let world = SKNode()
    private let pilgrim = SKSpriteNode()
    /// 唐僧's walking frames; nil draws the 僧 disc instead.
    private let walk = PilgrimWalk()
    private(set) var facing = PilgrimWalk.Facing.down
    private var half = 0
    private let cam = SKCameraNode()
    private var map: RoadMap?
    private var cell: CGFloat = 32
    private var pos = RoadPoint(x: 0, y: 0)
    private var touchStart: CGPoint?

    override init(size: CGSize) {
        super.init(size: size)
        scaleMode = .resizeFill
        anchorPoint = .zero
        backgroundColor = .clear
        addChild(world)
        addChild(cam)
        camera = cam
        pilgrim.zPosition = 10
    }

    required init?(coder: NSCoder) { fatalError("RoadScene is made in code") }

    /// Draws the region afresh when it, the cell size or what stands on it
    /// changed, then puts the pilgrim at pos.
    func show(_ map: RoadMap, cell: CGFloat, pos: RoadPoint) {
        if map != self.map || cell != self.cell {
            self.map = map
            self.cell = cell
            build(map)
            place(pos, animated: false)
        } else if pos != self.pos {
            place(pos, animated: true)
        }
    }

    /// The point at a cell's centre; SpriteKit counts y upwards.
    func point(_ p: RoadPoint) -> CGPoint {
        let rows = CGFloat(map?.height ?? 0)
        return CGPoint(x: (CGFloat(p.x) + 0.5) * cell, y: (rows - CGFloat(p.y) - 0.5) * cell)
    }

    private func build(_ map: RoadMap) {
        world.removeAllChildren()
        pilgrim.removeAllActions()
        let full = CGSize(width: CGFloat(map.width) * cell, height: CGFloat(map.height) * cell)
        let painting = UIImage(named: "map-\(map.region.id)")
        if let painting {
            let ground = SKSpriteNode(texture: SKTexture(image: painting), size: full)
            ground.anchorPoint = .zero
            ground.alpha = 0.8
            world.addChild(ground)
        }
        if let tiles = Self.render(TileGrid(map: map, painted: painting != nil).frame(width: full.width, height: full.height)) {
            let grid = SKSpriteNode(texture: SKTexture(image: tiles), size: full)
            grid.anchorPoint = .zero
            grid.zPosition = 1
            world.addChild(grid)
        }
        for s in map.stages where s.state == "open" {
            world.addChild(beacon(at: point(RoadPoint(x: s.x, y: s.y))))
        }
        pilgrim.removeAllChildren()
        if let walk {
            pilgrim.texture = walk.standing(facing)
            let side = PilgrimWalk.side(cell: cell)
            pilgrim.size = CGSize(width: side, height: side)
            pilgrim.anchorPoint = PilgrimWalk.anchor(cell: cell)
            pilgrim.addChild(shadow())
        } else if let disc = Self.render(PilgrimDisc(cell: cell)) {
            pilgrim.texture = SKTexture(image: disc)
            pilgrim.size = CGSize(width: cell, height: cell)
            pilgrim.anchorPoint = CGPoint(x: 0.5, y: 0.5)
        }
        world.addChild(pilgrim)
        if !Motion.reduced, let weather = Weather(terrain: map.region.terrain)?.emitter(over: full) {
            weather.zPosition = 20
            world.addChild(weather)
        }
    }

    /// A ring widening and fading round the open tribulation.
    private func beacon(at p: CGPoint) -> SKNode {
        let ring = SKShapeNode(circleOfRadius: cell * 0.45)
        ring.position = p
        ring.strokeColor = UIColor(Theme.cinnabar)
        ring.lineWidth = 2
        ring.zPosition = 2
        let pulse = SKAction.group([.scale(to: 1.5, duration: 1.2), .fadeOut(withDuration: 1.2)])
        ring.run(.repeatForever(.sequence([pulse, .scale(to: 1, duration: 0), .fadeIn(withDuration: 0)])))
        return ring
    }

    /// A soft shadow under the walking pilgrim's feet.
    private func shadow() -> SKNode {
        let s = SKShapeNode(ellipseOf: CGSize(width: cell * 0.6, height: cell * 0.2))
        s.fillColor = UIColor.black.withAlphaComponent(0.25)
        s.strokeColor = .clear
        s.position = CGPoint(x: 0, y: -cell * 0.3)
        s.zPosition = -1
        return s
    }

    /// Moves the pilgrim. 唐僧 turns the way he steps and walks half a
    /// stride (standing still on the new way under Reduce Motion); the 僧
    /// disc never turns, so the character reads the right way round, and
    /// hops instead.
    private func place(_ p: RoadPoint, animated: Bool) {
        let to = point(p)
        if let turned = PilgrimWalk.Facing(dx: p.x - pos.x, dy: p.y - pos.y), animated {
            facing = turned
        }
        pos = p
        pilgrim.removeAction(forKey: "walk")
        if let walk { pilgrim.texture = walk.standing(facing) }
        guard animated, abs(pilgrim.position.x - to.x) + abs(pilgrim.position.y - to.y) <= cell * 1.5 else {
            pilgrim.position = to
            follow(animated: false)
            return
        }
        let move = SKAction.move(to: to, duration: Self.stepTime)
        move.timingMode = .easeOut
        if Motion.reduced {
            pilgrim.run(move, withKey: "walk")
        } else if let walk {
            let frames = walk.step(facing, half: half)
            half += 1
            let legs = SKAction.animate(with: frames, timePerFrame: Self.stepTime / Double(frames.count))
            let still = walk.standing(facing).map { SKAction.setTexture($0) } ?? .wait(forDuration: 0)
            pilgrim.run(.group([move, .sequence([legs, still])]), withKey: "walk")
        } else {
            let hop = SKAction.sequence([.moveBy(x: 0, y: cell * 0.12, duration: Self.stepTime / 2), .moveBy(x: 0, y: -cell * 0.12, duration: Self.stepTime / 2)])
            pilgrim.run(.group([move, hop]), withKey: "walk")
        }
        follow(animated: true)
    }

    /// How long one step takes.
    static let stepTime: TimeInterval = 0.24

    /// Whether the road draws 唐僧 walking (true) or the 僧 disc.
    var drawsTheWalk: Bool { walk != nil }

    /// Where the pilgrim is drawn.
    var pilgrimAt: CGPoint { pilgrim.position }

    /// Ends a step under way at once, as a test needs.
    func finishWalking() {
        pilgrim.removeAction(forKey: "walk")
        pilgrim.position = point(pos)
        if let walk { pilgrim.texture = walk.standing(facing) }
    }

    /// Keeps the camera on the pilgrim, without showing past the map's edges.
    private func follow(animated: Bool) {
        guard let map else { return }
        let full = CGSize(width: CGFloat(map.width) * cell, height: CGFloat(map.height) * cell)
        func clamp(_ v: CGFloat, _ view: CGFloat, _ world: CGFloat) -> CGFloat {
            world <= view ? world / 2 : min(max(v, view / 2), world - view / 2)
        }
        let target = point(pos)
        let at = CGPoint(x: clamp(target.x, size.width, full.width), y: clamp(target.y, size.height, full.height))
        cam.removeAction(forKey: "follow")
        if animated {
            let move = SKAction.move(to: at, duration: 0.2)
            move.timingMode = .easeOut
            cam.run(move, withKey: "follow")
        } else {
            cam.position = at
        }
    }

    override func didChangeSize(_ oldSize: CGSize) {
        super.didChangeSize(oldSize)
        follow(animated: false)
    }

    /// A soldier leaps out: the ground shakes and the screen flashes red.
    func ambush() {
        let shake = SKAction.sequence((0..<6).map { i in .moveBy(x: i.isMultiple(of: 2) ? 6 : -6, y: 0, duration: 0.04) })
        if !Motion.reduced { world.run(shake) }
        let flash = SKSpriteNode(color: UIColor(Theme.cinnabar), size: size)
        flash.position = .zero
        flash.zPosition = 50
        flash.alpha = 0.35
        cam.addChild(flash)
        flash.run(.sequence([.fadeOut(withDuration: 0.4), .removeFromParent()]))
    }

    // MARK: Touch

    override func touchesBegan(_ touches: Set<UITouch>, with event: UIEvent?) {
        touchStart = touches.first.map { $0.location(in: self) }
    }

    override func touchesEnded(_ touches: Set<UITouch>, with event: UIEvent?) {
        guard let start = touchStart, let end = touches.first?.location(in: self) else { return }
        touchStart = nil
        touched(from: start, to: end)
    }

    /// A touch from start to end, in the scene: a swipe steps the way it
    /// went; a tap on a cell next to the pilgrim steps onto it.
    func touched(from start: CGPoint, to end: CGPoint) {
        let dx = end.x - start.x, dy = end.y - start.y
        if hypot(dx, dy) >= 24 {
            if abs(dx) > abs(dy) { onStep?(dx > 0 ? 1 : -1, 0) } else { onStep?(0, dy > 0 ? -1 : 1) }
            return
        }
        let at = convert(end, to: world)
        let rows = CGFloat(map?.height ?? 0)
        let x = Int(floor(at.x / cell)), y = Int(floor(rows - at.y / cell))
        let sx = x - pos.x, sy = y - pos.y
        if abs(sx) + abs(sy) == 1 { onStep?(sx, sy) }
    }

    override func touchesCancelled(_ touches: Set<UITouch>, with event: UIEvent?) { touchStart = nil }

    // MARK: Drawing

    /// A SwiftUI view as an image, at the screen's scale.
    private static func render(_ view: some View) -> UIImage? {
        let r = ImageRenderer(content: view)
        r.scale = 2 // sharp on the phone, small enough for a whole region
        return r.uiImage
    }
}

/// The pilgrim's mark on the map: 僧 on a jade disc.
struct PilgrimDisc: View {
    let cell: CGFloat

    var body: some View {
        Text("僧")
            .font(.system(size: cell * 0.55, weight: .bold))
            .foregroundStyle(.white)
            .frame(width: cell * 0.86, height: cell * 0.86)
            .background(Theme.jade, in: .circle)
            .overlay(Circle().stroke(.white, lineWidth: 2))
            .frame(width: cell, height: cell)
    }
}

/// Whether the scenes keep still: the learner's Reduce Motion setting,
/// which a test may set. Still scenes have no weather, shaking, hopping
/// or breathing; a hit or a miss still flashes.
@MainActor
enum Motion {
    static var reducedForTests: Bool?
    static var reduced: Bool { reducedForTests ?? UIAccessibility.isReduceMotionEnabled }
}

/// The weather a region's terrain brings, drawn as particles made in code.
enum Weather {
    case leaves, mist, embers, sand, dust, petals

    init?(terrain: String) {
        switch terrain {
        case "forest": self = .leaves
        case "mountain", "river": self = .mist
        case "fire": self = .embers
        case "desert": self = .sand
        case "cave": self = .dust
        case "palace": self = .petals
        default: return nil
        }
    }

    /// An emitter over a map of the given size, already running.
    @MainActor func emitter(over full: CGSize) -> SKEmitterNode {
        let e = SKEmitterNode()
        e.particleTexture = Self.dotTexture
        e.particleBlendMode = .alpha
        e.particleColorBlendFactor = 1
        e.particlePositionRange = CGVector(dx: full.width, dy: full.height)
        e.position = CGPoint(x: full.width / 2, y: full.height / 2)
        e.particleAlphaSpeed = -0.1
        switch self {
        case .leaves:
            e.particleBirthRate = 3; e.particleLifetime = 8
            e.particleColor = UIColor(Theme.ochre); e.particleScale = 0.5; e.particleScaleRange = 0.3
            e.particleSpeed = 14; e.emissionAngle = -.pi / 2; e.emissionAngleRange = 0.8
            e.particleRotationSpeed = 1.5; e.particleAlpha = 0.8
        case .mist:
            e.particleBirthRate = 1.2; e.particleLifetime = 14
            e.particleColor = .white; e.particleScale = 6; e.particleScaleRange = 3
            e.particleSpeed = 6; e.emissionAngle = 0; e.particleAlpha = 0.12; e.particleAlphaSpeed = -0.008
        case .embers:
            e.particleBirthRate = 6; e.particleLifetime = 5
            e.particleColor = UIColor(Theme.cinnabar); e.particleScale = 0.25; e.particleScaleRange = 0.15
            e.particleSpeed = 22; e.emissionAngle = .pi / 2; e.emissionAngleRange = 0.6
            e.particleAlpha = 0.9; e.particleAlphaSpeed = -0.18; e.particleBlendMode = .add
        case .sand:
            e.particleBirthRate = 10; e.particleLifetime = 5
            e.particleColor = UIColor(Theme.ochre); e.particleScale = 0.15; e.particleScaleRange = 0.1
            e.particleSpeed = 40; e.emissionAngle = 0; e.emissionAngleRange = 0.2; e.particleAlpha = 0.5
        case .dust:
            e.particleBirthRate = 2; e.particleLifetime = 10
            e.particleColor = .white; e.particleScale = 0.15; e.particleScaleRange = 0.1
            e.particleSpeed = 3; e.emissionAngleRange = .pi * 2; e.particleAlpha = 0.35; e.particleAlphaSpeed = -0.03
        case .petals:
            e.particleBirthRate = 2; e.particleLifetime = 9
            e.particleColor = UIColor(red: 0.96, green: 0.75, blue: 0.8, alpha: 1); e.particleScale = 0.35; e.particleScaleRange = 0.2
            e.particleSpeed = 10; e.emissionAngle = -.pi / 2; e.emissionAngleRange = 1
            e.particleRotationSpeed = 1; e.particleAlpha = 0.8
        }
        e.advanceSimulationTime(Double(e.particleLifetime)) // already drifting when the road opens
        return e
    }

    /// A soft round particle, drawn once.
    @MainActor static let dotTexture: SKTexture = {
        let size = CGSize(width: 16, height: 16)
        let image = UIGraphicsImageRenderer(size: size).image { ctx in
            let colours = [UIColor.white.cgColor, UIColor.white.withAlphaComponent(0).cgColor] as CFArray
            if let g = CGGradient(colorsSpace: CGColorSpaceCreateDeviceRGB(), colors: colours, locations: [0, 1]) {
                ctx.cgContext.drawRadialGradient(g, startCenter: CGPoint(x: 8, y: 8), startRadius: 0,
                                                 endCenter: CGPoint(x: 8, y: 8), endRadius: 8, options: [])
            }
        }
        return SKTexture(image: image)
    }()
}
