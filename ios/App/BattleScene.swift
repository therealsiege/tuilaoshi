import SpriteKit
import SwiftUI

/// The foe drawn with SpriteKit, as a living painting (LivingPainting):
/// each new foe steps in (a boss through a red haze), breathes while it
/// waits, reels with the damage shown when struck, lunges when the
/// pilgrim misses, and bursts into ink when beaten. A burning question has an incense stick at the side
/// that burns down with the seconds. BattleView keeps the question and
/// the answers; the rules stay in the Go engine.
@MainActor
final class BattleScene: SKScene {
    private let stage = SKNode()     // everything that shakes
    private let foe = SKNode()       // the portrait, cropped round
    private let incense = SKNode()
    private let stick = SKSpriteNode(color: UIColor(Theme.ochre), size: .zero)
    private let ember = SKShapeNode(circleOfRadius: 3)
    private var haze: SKEmitterNode?
    private var dark: SKSpriteNode? // a lost battle's dusk
    private(set) var foeKey: String? // which foe of the battle is shown
    /// How much of the incense is left, 0 to 1; nil when no stick burns.
    private(set) var incenseLeft: Double?

    override init(size: CGSize) {
        super.init(size: size)
        scaleMode = .resizeFill
        backgroundColor = .clear
        addChild(stage)
        stage.addChild(foe)
        if !Motion.reduced {
            let mist = Weather.mist.emitter(over: size)
            mist.zPosition = -1
            stage.addChild(mist)
        }
        stick.anchorPoint = CGPoint(x: 0.5, y: 0)
        ember.fillColor = UIColor(Theme.cinnabar)
        ember.strokeColor = .clear
        ember.glowWidth = 4
        incense.addChild(stick)
        incense.addChild(ember)
        incense.isHidden = true
        addChild(incense)
    }

    required init?(coder: NSCoder) { fatalError("BattleScene is made in code") }

    override func didChangeSize(_ oldSize: CGSize) {
        super.didChangeSize(oldSize)
        foe.position = CGPoint(x: size.width / 2, y: size.height / 2)
        incense.position = CGPoint(x: size.width - 28, y: 16)
        if let left = incenseLeft { burn(left) }
    }

    /// The painting's frame: the scene, less room at the sides for the stick.
    var frameSize: CGSize { CGSize(width: max(60, size.width - 64), height: max(60, size.height - 8)) }
    private var side: CGFloat { frameSize.width }

    /// Shows the foe; a new one (a new key: a stage's next fight) steps in
    /// from the right.
    func show(_ f: Battle.Fighter, key: String, boss: Bool) {
        guard key != foeKey else { return }
        foeKey = key
        dark?.removeFromParent()
        foe.removeAllChildren()
        foe.removeAllActions()
        foe.alpha = 1
        foe.setScale(1)
        // The foe's node stays centred (the scene may still be sizing);
        // the portrait inside it walks in.
        let p = portrait(f)
        p.position = CGPoint(x: size.width / 2 + side, y: 0)
        p.alpha = 0
        foe.addChild(p)
        let arrive = SKAction.move(to: .zero, duration: 0.45)
        arrive.timingMode = .easeOut
        p.run(.group([arrive, .fadeIn(withDuration: 0.3)]))
        if Motion.reduced { p.position = .zero } // it appears where it stands
        haze?.removeFromParent()
        haze = nil
        if boss, !Motion.reduced {
            let h = Weather.embers.emitter(over: size)
            h.position = CGPoint(x: size.width / 2, y: size.height / 2)
            h.zPosition = -0.5
            stage.addChild(h)
            haze = h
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
        let crop = SKCropNode()
        let mask = SKShapeNode(rect: CGRect(x: -s.width / 2, y: -s.height / 2, width: s.width, height: s.height), cornerRadius: 16)
        mask.fillColor = .white
        crop.maskNode = mask
        crop.addChild(SKSpriteNode(color: UIColor(Theme.slate), size: s))
        let mark = SKLabelNode(text: String(f.name.prefix(1)))
        mark.fontName = "PingFangSC-Semibold"
        mark.fontSize = min(s.width, s.height) * 0.4
        mark.verticalAlignmentMode = .center
        crop.addChild(mark)
        return crop
    }

    /// A turn landed: struck, the foe reels and the damage rises off it;
    /// missed, the foe lunges and the ground shakes.
    func strike(correct: Bool, damage: Int?) {
        if correct {
            if !Motion.reduced {
                foe.run(.sequence([.moveBy(x: 10, y: 0, duration: 0.05), .moveBy(x: -20, y: 0, duration: 0.08), .moveBy(x: 10, y: 0, duration: 0.05)]))
            }
            flash(UIColor(Theme.cinnabar), on: foe)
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
        label.position = CGPoint(x: foe.position.x + side * 0.3, y: foe.position.y + frameSize.height * 0.2)
        label.zPosition = 30
        stage.addChild(label)
        label.run(.sequence([.group([.moveBy(x: 0, y: 40, duration: 0.7), .sequence([.wait(forDuration: 0.35), .fadeOut(withDuration: 0.35)])]),
                             .removeFromParent()]))
    }

    private func flash(_ colour: UIColor, on node: SKNode) {
        let s = node === self ? size : frameSize
        let f = SKSpriteNode(color: colour, size: s)
        f.position = node === self ? CGPoint(x: size.width / 2, y: size.height / 2) : .zero
        f.alpha = 0.4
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
        let full = max(20, size.height - 40)
        stick.size = CGSize(width: 4, height: full * left)
        ember.position = CGPoint(x: 0, y: full * left)
        ember.isHidden = left <= 0
    }

    /// The battle ended: a beaten foe bursts into ink; a lost one looms
    /// as the light goes.
    func end(won: Bool) {
        foe.removeAllActions()
        burn(nil)
        if won, Motion.reduced {
            foe.run(.fadeOut(withDuration: 0.5))
        } else if won {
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
            ink.zPosition = 25
            stage.addChild(ink)
            foe.run(.group([.fadeOut(withDuration: 0.5), .scale(to: 0.6, duration: 0.5)]))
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
