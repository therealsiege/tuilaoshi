import SpriteKit
import UIKit

/// A foe's painting brought to life in SpriteKit, with no video: the
/// painting fills its frame edge to edge (keeping the figure's head in it),
/// a warp mesh makes the figure breathe and sway while the frame's edges
/// and the ground under its feet hold still, the view drifts slowly in
/// and out, a warm light passes over it, and mist creeps along the
/// ground in front. With Reduce Motion it is a still painting.
///
/// The portraits are scene paintings with the figure standing in the
/// middle, feet low and head high, so one mesh suits them all.
@MainActor
enum LivingPainting {
    /// How far the chest rises at a full breath, as a share of the painting.
    static let lift: Float = 0.007
    /// How far the head and shoulders sway, as a share of the painting.
    static let sway: Float = 0.006
    /// Seconds for one breath.
    static let breath: TimeInterval = 3.6
    /// Where the feet stand, up from the bottom of a painting (0 to 1).
    static let feet: Float = 0.12
    static let columns = 6, rows = 8
    /// How far past the frame's sides the painting shows, in points.
    static let bleed: CGFloat = 12

    /// The painting filling `size`, centred on (0, 0). It is cropped a
    /// little outside the frame at the sides, so a shake bares no edge.
    /// Given the figure cut out on its own layer (and `image` then the place
    /// without them), it is a multiplane painting: the place drifts slowly
    /// behind, a far mist hangs between, and the figure breathes in front,
    /// on a soft shadow, moving a little against the place for depth.
    static func node(image: UIImage, size: CGSize, figure: UIImage? = nil) -> SKCropNode {
        let crop = SKCropNode()
        let mask = SKShapeNode(rect: CGRect(x: -size.width / 2, y: -size.height / 2, width: size.width, height: size.height).insetBy(dx: -bleed, dy: 0))
        mask.fillColor = .white
        crop.maskNode = mask

        let art = SKSpriteNode(texture: SKTexture(image: image))
        art.name = "painting"
        // Fill the frame with room to drift. In a tall frame the painting's
        // top is kept, so the head is clear of the screen's edge; in a wide
        // one its lower part, where the figure stands.
        let aspect = image.size.width / max(1, image.size.height)
        let w = max(size.width, size.height * aspect) * 1.06
        let h = w / aspect
        art.size = CGSize(width: w, height: h)
        let spare = max(0, (h - size.height) / 2)
        art.position = CGPoint(x: 0, y: size.height * aspect >= size.width ? -spare : min(spare, h * 0.07))
        crop.addChild(art)

        var body = art // the layer that breathes
        if let figure {
            let shadow = SKSpriteNode(texture: Weather.dotTexture, size: CGSize(width: w * 0.32, height: h * 0.05))
            shadow.name = "shadow"
            shadow.color = .black
            shadow.colorBlendFactor = 1
            shadow.alpha = 0.3
            shadow.position = CGPoint(x: art.position.x, y: art.position.y - h / 2 + h * CGFloat(feet) * 0.85)
            shadow.zPosition = 1.2
            crop.addChild(shadow)
            let fig = SKSpriteNode(texture: SKTexture(image: figure))
            fig.name = "figure"
            fig.size = art.size
            fig.position = art.position
            fig.zPosition = 1.5
            crop.addChild(fig)
            body = fig
        }

        guard !Motion.reduced else { return crop }

        body.subdivisionLevels = 2
        body.warpGeometry = grid(breath: 0, swing: 0)
        let keys = 12
        let warps = (0...keys).map { i -> SKWarpGeometry in
            let t = Float(i) / Float(keys) * 2 * .pi
            // Two breaths while the body leans one way and back.
            return grid(breath: (1 - cos(2 * t)) / 2, swing: -cos(t))
        }
        let times = (0...keys).map { NSNumber(value: breath * 2 * Double($0) / Double(keys)) }
        if let live = SKAction.animate(withWarps: warps, times: times, restore: false) {
            body.run(.repeatForever(live), withKey: "breathe")
        }

        let drift = SKAction.group([.scale(to: 1.035, duration: 11), .moveBy(x: -w * 0.012, y: h * 0.006, duration: 11)])
        drift.timingMode = .easeInEaseOut
        art.run(.repeatForever(.sequence([drift, drift.reversed()])), withKey: "drift")
        if body !== art {
            // The figure is nearer: it moves the other way, a little more.
            let near = SKAction.group([.scale(to: 1.05, duration: 11), .moveBy(x: w * 0.01, y: -h * 0.004, duration: 11)])
            near.timingMode = .easeInEaseOut
            body.run(.repeatForever(.sequence([near, near.reversed()])), withKey: "drift")
            if let shadow = crop.childNode(withName: "shadow") {
                shadow.run(.repeatForever(.sequence([.moveBy(x: w * 0.01, y: 0, duration: 11), .moveBy(x: -w * 0.01, y: 0, duration: 11)])))
            }
            crop.addChild(farMist(size))
        }

        crop.addChild(light(size))
        crop.addChild(groundMist(size))
        return crop
    }

    /// The mesh for a breath (0 out, 1 in) and a swing (-1 left, 1 right).
    /// Only the middle columns move, most at the chest and head; the
    /// frame's edges, the sky's top row and the ground stay put.
    static func grid(breath: Float, swing: Float) -> SKWarpGeometryGrid {
        var source: [SIMD2<Float>] = []
        var dest: [SIMD2<Float>] = []
        for r in 0...rows {
            for c in 0...columns {
                let x = Float(c) / Float(columns), y = Float(r) / Float(rows)
                source.append(SIMD2(x, y))
                let edge = c == 0 || c == columns || r == 0 || r == rows
                guard !edge else { dest.append(SIMD2(x, y)); continue }
                let body = exp(-pow((x - 0.5) / 0.2, 2))           // the middle columns
                let up = max(0, min(1, (y - feet) / (0.6 - feet))) // 0 at the feet, 1 by the chest
                let chest = exp(-pow((y - 0.5) / 0.14, 2))         // the ribs widen a little
                let dx = body * (sway * swing * up * up + lift * 0.6 * breath * chest * (x - 0.5) * 4)
                let dy = body * lift * breath * up
                dest.append(SIMD2(x + dx, y + dy))
            }
        }
        return SKWarpGeometryGrid(columns: columns, rows: rows, sourcePositions: source, destinationPositions: dest)
    }

    /// A soft warm light that passes slowly over the painting.
    private static func light(_ size: CGSize) -> SKSpriteNode {
        let glow = SKSpriteNode(texture: Weather.dotTexture, size: CGSize(width: size.width * 0.9, height: size.height * 1.4))
        glow.name = "light"
        glow.color = UIColor(red: 1, green: 0.86, blue: 0.62, alpha: 1)
        glow.colorBlendFactor = 1
        glow.blendMode = .add
        glow.alpha = 0.16
        glow.zPosition = 2
        glow.position = CGPoint(x: -size.width * 0.35, y: size.height * 0.2)
        let pass = SKAction.moveTo(x: size.width * 0.35, duration: 9)
        pass.timingMode = .easeInEaseOut
        let back = SKAction.moveTo(x: -size.width * 0.35, duration: 9)
        back.timingMode = .easeInEaseOut
        glow.run(.repeatForever(.sequence([pass, .fadeAlpha(to: 0.08, duration: 2), back, .fadeAlpha(to: 0.16, duration: 2)])))
        return glow
    }

    /// A thin mist hanging between the place and the figure.
    private static func farMist(_ size: CGSize) -> SKEmitterNode {
        let e = groundMist(size)
        e.name = "far mist"
        e.zPosition = 1
        e.particleAlpha = 0.1
        e.particleScale = 7
        e.particleSpeed = 5
        e.particlePositionRange = CGVector(dx: size.width * 1.2, dy: size.height * 0.4)
        e.position = CGPoint(x: -size.width * 0.1, y: -size.height * 0.05)
        e.resetSimulation()
        e.advanceSimulationTime(12)
        return e
    }

    /// Mist drifting along the ground in front of the figure's feet.
    private static func groundMist(_ size: CGSize) -> SKEmitterNode {
        let e = SKEmitterNode()
        e.name = "mist"
        e.particleTexture = Weather.dotTexture
        e.particleColor = .white
        e.particleColorBlendFactor = 1
        e.particleBirthRate = 3
        e.particleLifetime = 9
        e.particleScale = 4.5
        e.particleScaleRange = 2
        e.particleSpeed = 9
        e.particleSpeedRange = 4
        e.emissionAngle = 0
        e.emissionAngleRange = 0.2
        e.particleAlpha = 0.16
        e.particleAlphaRange = 0.06
        e.particleAlphaSpeed = -0.015
        e.particlePositionRange = CGVector(dx: size.width * 1.2, dy: size.height * 0.16)
        e.position = CGPoint(x: -size.width * 0.1, y: -size.height * 0.4)
        e.zPosition = 3
        e.advanceSimulationTime(9)
        return e
    }
}
