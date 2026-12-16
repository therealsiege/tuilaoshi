import SpriteKit
import SwiftUI

/// The town's painting drawn with SpriteKit, gently alive: the painting
/// drifts slowly in and out (a Ken Burns pan), a few warm lanterns glow
/// and flicker, and smoke and mist drift across. All of it is drawn in
/// code over the painting the app already has. With Reduce Motion on, the
/// painting stands still with nothing over it. The town's lists sit over
/// the scene in SwiftUI, so everything here stays faint.
@MainActor
final class TownScene: SKScene {
    /// Whether the painting stands still, with no drift, lanterns or smoke.
    let still: Bool
    private let canvas = SKNode()     // the painting and what lives on it
    private let painting: SKSpriteNode
    private var built = CGSize.zero

    /// Where the lanterns hang, as fractions of the painting from its top
    /// left. The top of the painting is what shows above the town's lists.
    static let lanterns: [CGPoint] = [
        CGPoint(x: 0.18, y: 0.30), CGPoint(x: 0.42, y: 0.26),
        CGPoint(x: 0.66, y: 0.32), CGPoint(x: 0.86, y: 0.24),
    ]

    /// A scene for the image, still when Reduce Motion is on.
    init(image: UIImage, size: CGSize) {
        still = Motion.reduced
        let sprite = SKSpriteNode(texture: SKTexture(image: image))
        sprite.name = "painting"
        painting = sprite
        super.init(size: size)
        scaleMode = .resizeFill
        backgroundColor = .clear
        addChild(canvas)
        canvas.addChild(sprite)
        layout()
    }

    /// The scene for town id's painting, or nil when the town has none.
    convenience init?(town id: String, size: CGSize) {
        guard let image = UIImage(named: "town-\(id)") else { return nil }
        self.init(image: image, size: size)
    }

    required init?(coder: NSCoder) { fatalError("TownScene is made in code") }

    override func didChangeSize(_ oldSize: CGSize) {
        super.didChangeSize(oldSize)
        layout()
    }

    /// The emitters running over the painting.
    var emitters: [SKEmitterNode] { canvas.children.compactMap { $0 as? SKEmitterNode } }

    /// The lantern glows on the painting.
    var glows: [SKNode] { canvas.children.filter { $0.name == "lantern" } }

    /// Fills the scene with the painting, cropped like scaledToFill, and
    /// lays the life over it afresh when the size changed.
    private func layout() {
        guard size.width > 0, size.height > 0, size != built, painting.parent === canvas, let texture = painting.texture else { return }
        built = size
        let image = texture.size()
        let fill = max(size.width / image.width, size.height / image.height)
        let drawn = CGSize(width: image.width * fill, height: image.height * fill)
        painting.size = drawn
        canvas.position = CGPoint(x: size.width / 2, y: size.height / 2)
        canvas.removeAllActions()
        canvas.setScale(1)
        canvas.children.filter { $0 !== painting }.forEach { $0.removeFromParent() }
        guard !still else { return }
        drift()
        for (i, p) in Self.lanterns.enumerated() {
            let at = CGPoint(x: (p.x - 0.5) * drawn.width, y: (0.5 - p.y) * drawn.height)
            canvas.addChild(lantern(at: at, seed: i))
        }
        canvas.addChild(smoke(over: drawn))
        let mist = Weather.mist.emitter(over: CGSize(width: drawn.width, height: drawn.height * 0.5))
        mist.position = CGPoint(x: 0, y: drawn.height * 0.1)
        mist.particleAlpha = 0.08
        mist.zPosition = 3
        canvas.addChild(mist)
    }

    /// A slow push in and out with a small pan, never showing past the
    /// painting's edges: at most 6% bigger, panned by less than the margin.
    private func drift() {
        let grow: CGFloat = 1.06
        let dx = size.width * (grow - 1) * 0.4, dy = size.height * (grow - 1) * 0.4
        let centre = canvas.position
        let inward = SKAction.group([.scale(to: grow, duration: 24), .move(to: CGPoint(x: centre.x - dx, y: centre.y + dy), duration: 24)])
        let outward = SKAction.group([.scale(to: 1, duration: 24), .move(to: centre, duration: 24)])
        inward.timingMode = .easeInEaseOut
        outward.timingMode = .easeInEaseOut
        canvas.run(.repeatForever(.sequence([inward, outward])), withKey: "drift")
    }

    /// A warm glow that breathes and now and then flickers, each lantern
    /// on its own beat.
    private func lantern(at p: CGPoint, seed: Int) -> SKNode {
        let glow = SKSpriteNode(texture: Weather.dotTexture, size: CGSize(width: 46, height: 46))
        glow.name = "lantern"
        glow.position = p
        glow.color = UIColor(Theme.ochre)
        glow.colorBlendFactor = 1
        glow.blendMode = .add
        glow.alpha = 0.35
        glow.zPosition = 2
        let core = SKSpriteNode(texture: Weather.dotTexture, size: CGSize(width: 12, height: 12))
        core.color = UIColor(Theme.cinnabar)
        core.colorBlendFactor = 0.6
        core.blendMode = .add
        core.alpha = 0.7
        glow.addChild(core)
        let beat = 1.6 + Double(seed) * 0.37
        let breathe = SKAction.sequence([.fadeAlpha(to: 0.5, duration: beat), .fadeAlpha(to: 0.3, duration: beat)])
        let flicker = SKAction.sequence([
            .wait(forDuration: 2.5 + Double(seed), withRange: 3),
            .fadeAlpha(to: 0.18, duration: 0.06), .fadeAlpha(to: 0.45, duration: 0.1),
        ])
        glow.run(.repeatForever(breathe))
        glow.run(.repeatForever(flicker))
        return glow
    }

    /// Smoke rising slowly from the roofs and bending away on the wind.
    private func smoke(over drawn: CGSize) -> SKEmitterNode {
        let e = SKEmitterNode()
        e.particleTexture = Weather.dotTexture
        e.particleColor = UIColor(white: 0.85, alpha: 1)
        e.particleColorBlendFactor = 1
        e.particleBlendMode = .alpha
        e.particleBirthRate = 1.5
        e.particleLifetime = 9
        e.particlePositionRange = CGVector(dx: drawn.width * 0.7, dy: 4)
        e.position = CGPoint(x: 0, y: drawn.height * 0.12)
        e.particleSpeed = 9
        e.emissionAngle = .pi / 2
        e.emissionAngleRange = 0.3
        e.xAcceleration = 2
        e.particleScale = 1.2
        e.particleScaleSpeed = 0.35
        e.particleAlpha = 0.16
        e.particleAlphaSpeed = -0.018
        e.zPosition = 3
        e.advanceSimulationTime(Double(e.particleLifetime)) // already drifting when the town opens
        return e
    }
}
