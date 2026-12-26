import SpriteKit
import SwiftUI

/// The foe drawn with SpriteKit, as a living painting (LivingPainting):
/// the painting fills the scene, each new foe steps in (a boss through a
/// red haze), breathes while it waits, reels with the damage shown when
/// struck, lunges when the pilgrim misses, and bursts into ink when beaten:
/// one painted on its own layer leaves its place empty. A burning question
/// has an incense stick at the side that burns down with the seconds.
/// BattleView keeps the question and the answers; the rules stay in the Go
/// engine.
@MainActor
final class BattleScene: SKScene {
    private let stage = SKNode()     // everything that shakes
    private let foe = SKNode()       // the painting
    private let incense = SKNode()
    private let stick = SKSpriteNode(color: UIColor(Theme.ochre), size: .zero)
    private let ember = SKShapeNode(circleOfRadius: 3)
    private var haze: SKEmitterNode?
    private var dark: SKSpriteNode? // a lost battle's dusk
    private var shown: Battle.Fighter? // the foe painted, repainted when the scene is sized
    private(set) var foeKey: String? // which foe of the battle is shown
    /// How much of the incense is left, 0 to 1; nil when no stick burns.
    private(set) var incenseLeft: Double?

    override init(size: CGSize) {
        super.init(size: size)
        scaleMode = .resizeFill
        backgroundColor = .clear
        addChild(stage)
        stage.addChild(foe)
        stick.anchorPoint = CGPoint(x: 0.5, y: 0)
        ember.fillColor = UIColor(Theme.cinnabar)
        ember.strokeColor = .clear
        ember.glowWidth = 4
        incense.addChild(stick)
        incense.addChild(ember)
        incense.zPosition = 12 // in front of the painting
        incense.isHidden = true
        addChild(incense)
    }

    required init?(coder: NSCoder) { fatalError("BattleScene is made in code") }

    override func didChangeSize(_ oldSize: CGSize) {
        super.didChangeSize(oldSize)
        foe.position = CGPoint(x: size.width / 2, y: size.height / 2)
        incense.position = CGPoint(x: size.width - 24, y: size.height * 0.34)
        haze?.position = CGPoint(x: size.width / 2, y: size.height / 2)
        haze?.particlePositionRange = CGVector(dx: size.width, dy: size.height)
        if let shown, size != oldSize { // the painting is cut to the scene's size
            let arriving = painting?.action(forKey: "arrive") != nil
            paint(shown, arriving: arriving)
        }
        if let left = incenseLeft { burn(left) }
    }

    /// The painting's frame: the whole scene.
    var frameSize: CGSize { CGSize(width: max(60, size.width), height: max(60, size.height)) }

    /// The painting, or the slate that stands in for one. Fades run on it
    /// and on the figure, not on the crop node or `foe` around them: on an
    /// iPhone 17 Pro simulator a fade of `foe` left the painting unchanged.
    private var painting: SKNode? { foe.childNode(withName: "//painting") ?? foe.children.first }
    /// The foe on its own layer, and its shadow; none in a single painting.
    private var figure: SKSpriteNode? { foe.childNode(withName: "//figure") as? SKSpriteNode }
    private var shadow: SKNode? { foe.childNode(withName: "//shadow") }

    /// Shows the foe; a new one (a new key: a stage's next fight) comes out
    /// of the mist, stepping in from the right where it has its own layer.
    func show(_ f: Battle.Fighter, key: String, boss: Bool) {
        guard key != foeKey else { return }
        foeKey = key
        shown = f
        dark?.removeFromParent()
        foe.removeAllActions()
        foe.alpha = 1
        foe.setScale(1)
        paint(f, arriving: true)
        haze?.removeFromParent()
        haze = nil
        if boss, !Motion.reduced {
            let h = Weather.embers.emitter(over: size)
            h.position = CGPoint(x: size.width / 2, y: size.height / 2)
            h.zPosition = 5 // in front of the painting, which fills the scene
            stage.addChild(h)
            haze = h
        }
    }

    private func paint(_ f: Battle.Fighter, arriving: Bool) {
        let p = portrait(f)
        foe.removeAllChildren()
        foe.addChild(p)
        guard arriving else { return }
        for layer in [painting, figure].compactMap({ $0 }) {
            layer.alpha = 0
            layer.run(.fadeIn(withDuration: 0.5), withKey: "arrive")
        }
        if !Motion.reduced {
            if let figure {
                figure.position.x += 90
                let step = SKAction.moveBy(x: -90, y: 0, duration: 0.5)
                step.timingMode = .easeOut
                figure.run(step)
            } else {
                p.setScale(1.08)
                let settle = SKAction.scale(to: 1, duration: 0.5)
                settle.timingMode = .easeOut
                p.run(settle)
            }
        }
    }

    /// The living painting, or the foe's first character on slate where
    /// it has none.
    private func portrait(_ f: Battle.Fighter) -> SKNode {
        let s = frameSize
        if let name = f.portrait, let plate = UIImage(named: name + "-plate"), let figure = UIImage(named: name + "-figure") {
            return LivingPainting.node(image: plate, size: s, figure: figure)
        }
        if let name = f.portrait, let img = UIImage(named: name) {
            return LivingPainting.node(image: img, size: s)
        }
        let node = SKNode()
        node.addChild(SKSpriteNode(color: UIColor(Theme.slate), size: CGSize(width: s.width + LivingPainting.bleed * 2, height: s.height)))
        let mark = SKLabelNode(text: String(f.name.prefix(1)))
        mark.fontName = "PingFangSC-Semibold"
        mark.fontSize = min(s.width, s.height) * 0.4
        mark.verticalAlignmentMode = .center
        mark.zPosition = 1
        node.addChild(mark)
        return node
    }

    /// A turn landed: struck, the foe reels and the damage rises off it;
    /// missed, the foe lunges and the ground shakes.
    func strike(correct: Bool, damage: Int?) {
        if correct {
            if !Motion.reduced {
                foe.run(.sequence([.moveBy(x: 10, y: 0, duration: 0.05), .moveBy(x: -20, y: 0, duration: 0.08), .moveBy(x: 10, y: 0, duration: 0.05)]))
            }
            if let figure { // the foe reddens, not the place it stands in
                let red = UIColor(Theme.cinnabar)
                figure.run(.sequence([.colorize(with: red, colorBlendFactor: 0.6, duration: 0.05), .colorize(withColorBlendFactor: 0, duration: 0.3)]))
            } else {
                flash(UIColor(Theme.cinnabar), on: foe)
            }
            if let damage, damage > 0 { float("-\(damage)", colour: UIColor(Theme.cinnabar)) }
        } else {
            if !Motion.reduced {
                foe.run(.sequence([.scale(to: 1.05, duration: 0.1), .scale(to: 1, duration: 0.2)]))
                stage.run(.sequence((0..<6).map { i in .moveBy(x: i.isMultiple(of: 2) ? 5 : -5, y: 0, duration: 0.04) }))
            }
            flash(UIColor(Theme.slate), on: self)
        }
    }

    /// The damage, rising and fading over the foe.
    private func float(_ text: String, colour: UIColor) {
        let label = SKLabelNode(text: text)
        label.name = "damage"
        label.fontName = "AvenirNext-Heavy"
        label.fontSize = 30
        label.fontColor = colour
        label.position = CGPoint(x: foe.position.x + frameSize.width * 0.3, y: foe.position.y + frameSize.height * 0.2)
        label.zPosition = 30
        stage.addChild(label)
        label.run(.sequence([.group([.moveBy(x: 0, y: 40, duration: 0.7), .sequence([.wait(forDuration: 0.35), .fadeOut(withDuration: 0.35)])]),
                             .removeFromParent()]))
    }

    private func flash(_ colour: UIColor, on node: SKNode) {
        let s = node === self ? size : frameSize
        let f = SKSpriteNode(color: colour, size: s)
        f.position = node === self ? CGPoint(x: size.width / 2, y: size.height / 2) : .zero
        f.alpha = 0.3
        f.zPosition = 20
        node.addChild(f)
        f.run(.sequence([.fadeOut(withDuration: 0.3), .removeFromParent()]))
    }

    /// Burns the incense down to what is left of the question's time.
    func burn(_ left: Double?) {
        incenseLeft = left.map { max(0, min(1, $0)) }
        guard let left = incenseLeft else {
            incense.isHidden = true
            return
        }
        incense.isHidden = false
        let full = max(20, size.height * 0.3)
        stick.size = CGSize(width: 4, height: full * left)
        ember.position = CGPoint(x: 0, y: full * left)
        ember.isHidden = left <= 0
    }

    /// The battle ended: a beaten foe bursts into ink, leaving its place
    /// empty (a single painting pales instead); a lost one looms as the
    /// light goes.
    func end(won: Bool) {
        foe.removeAllActions()
        burn(nil)
        if won {
            if let figure {
                figure.run(.fadeOut(withDuration: 0.5), withKey: "vanish")
                shadow?.run(.fadeOut(withDuration: 0.5))
            } else {
                painting?.run(.fadeAlpha(to: 0.3, duration: 0.5), withKey: "pale")
            }
            guard !Motion.reduced else { return }
            let ink = SKEmitterNode()
            ink.particleTexture = Weather.dotTexture
            ink.particleColor = .black
            ink.particleColorBlendFactor = 1
            ink.particleBirthRate = 400
            ink.numParticlesToEmit = 120
            ink.particleLifetime = 0.9
            ink.particleSpeed = 120
            ink.particleSpeedRange = 80
            ink.emissionAngleRange = .pi * 2
            ink.particleScale = 0.6
            ink.particleScaleRange = 0.4
            ink.particleAlphaSpeed = -1.1
            ink.position = foe.position
            ink.particlePositionRange = CGVector(dx: 60, dy: 160) // about the foe's size
            ink.zPosition = 25
            stage.addChild(ink)
        } else {
            if !Motion.reduced { foe.run(.scale(to: 1.06, duration: 0.6)) }
            let d = SKSpriteNode(color: .black, size: size)
            d.position = CGPoint(x: size.width / 2, y: size.height / 2)
            d.alpha = 0
            d.zPosition = 15
            addChild(d)
            d.run(.fadeAlpha(to: 0.35, duration: 0.6))
            dark = d
        }
    }
}
