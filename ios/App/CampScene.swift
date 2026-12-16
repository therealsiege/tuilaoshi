import SpriteKit
import SwiftUI

/// Camp's campfire drawn with SpriteKit: flames and embers rising off the
/// logs in a warm flickering glow, the party seated round it, the sky
/// tinted for the local hour and the solar term's weather drifting over.
/// It is decoration only; with Reduce Motion on (Motion.reduced, read
/// when it is made) it is a still frame with no emitters.
@MainActor
final class CampScene: SKScene {
    /// Whether it is drawn still, without emitters or actions.
    private let still = Motion.reduced
    /// The local hour the sky is tinted for, 0 to 23.
    let hour: Int

    private let sky = SKSpriteNode(color: .clear, size: .zero)
    private let ground = SKSpriteNode(color: .clear, size: .zero)
    private let stars = SKNode()
    private let fire = SKNode()
    private let seats = SKNode()
    private let air = SKNode() // the term's weather
    private var party: [String] = []
    private static let pilgrim = "唐僧"
    private var term = ""

    init(size: CGSize, hour: Int = Calendar.current.component(.hour, from: .now)) {
        self.hour = hour
        super.init(size: size)
        scaleMode = .resizeFill
        backgroundColor = .clear
        sky.anchorPoint = .zero
        sky.zPosition = -10
        ground.anchorPoint = .zero
        ground.zPosition = -9
        stars.zPosition = -8
        seats.zPosition = 5
        fire.zPosition = 10
        air.zPosition = 20
        for n in [sky, ground, stars, seats, fire, air] { addChild(n) }
        tint()
    }

    required init?(coder: NSCoder) { fatalError("CampScene is made in code") }

    /// Night runs from seven in the evening to six in the morning.
    var isNight: Bool { hour >= 19 || hour < 6 }

    /// How many sit by the fire: the pilgrim and whoever has joined him.
    var seated: Int { seats.children.count }

    /// The weather drifting over camp, if the term brings any.
    private(set) var weather: TermWeather?

    /// Seats the party, with 唐僧 always among them as on the road, and
    /// sets the term's weather; redraws only on a change.
    func show(party: [String], term: String) {
        let party = party.contains(Self.pilgrim) ? party : [Self.pilgrim] + party
        guard party != self.party || term != self.term else { return }
        self.party = party
        self.term = term
        weather = TermWeather(term: term)
        layout()
    }

    override func didChangeSize(_ oldSize: CGSize) {
        super.didChangeSize(oldSize)
        layout()
    }

    // MARK: Drawing

    /// Where the fire burns: the middle, a little below centre.
    private var hearth: CGPoint { CGPoint(x: size.width / 2, y: size.height * 0.36) }

    private func tint() {
        if isNight {
            sky.color = UIColor(red: 0.08, green: 0.10, blue: 0.18, alpha: 1)
            ground.color = UIColor(red: 0.05, green: 0.06, blue: 0.10, alpha: 1)
        } else {
            // Opaque and light in either appearance, so the names read on it.
            sky.color = UIColor(red: 0.97, green: 0.92, blue: 0.82, alpha: 1)
            ground.color = UIColor(red: 0.80, green: 0.84, blue: 0.74, alpha: 1)
        }
    }

    private func layout() {
        guard size.width > 0, size.height > 0 else { return }
        sky.size = size
        ground.size = CGSize(width: size.width, height: size.height * 0.3)
        drawStars()
        drawFire()
        drawSeats()
        drawWeather()
    }

    /// A few fixed stars at night, so the frame is the same each time.
    private func drawStars() {
        stars.removeAllChildren()
        guard isNight else { return }
        let spots: [(CGFloat, CGFloat)] = [(0.08, 0.86), (0.19, 0.72), (0.31, 0.92), (0.44, 0.8), (0.58, 0.9),
                                           (0.69, 0.74), (0.8, 0.88), (0.92, 0.78), (0.26, 0.62), (0.86, 0.64)]
        for (i, (x, y)) in spots.enumerated() {
            let s = SKShapeNode(circleOfRadius: i.isMultiple(of: 3) ? 1.4 : 0.9)
            s.fillColor = .white
            s.strokeColor = .clear
            s.alpha = 0.7
            s.position = CGPoint(x: size.width * x, y: size.height * y)
            stars.addChild(s)
        }
    }

    /// The logs, a still flame, the glow and, moving, the flame and ember emitters.
    private func drawFire() {
        fire.removeAllChildren()
        fire.position = hearth

        let glow = SKSpriteNode(texture: Weather.dotTexture, size: CGSize(width: 190, height: 110))
        glow.color = UIColor(Theme.ochre)
        glow.colorBlendFactor = 1
        glow.blendMode = isNight ? .add : .alpha
        glow.alpha = isNight ? 0.55 : 0.45
        glow.position = CGPoint(x: 0, y: 6)
        glow.zPosition = -2
        fire.addChild(glow)

        let wood = UIColor(red: 0.36, green: 0.22, blue: 0.13, alpha: 1)
        for angle in [0.35, -0.35] as [CGFloat] {
            let log = SKShapeNode(rectOf: CGSize(width: 44, height: 8), cornerRadius: 4)
            log.fillColor = wood
            log.strokeColor = .clear
            log.zRotation = angle
            log.position = CGPoint(x: 0, y: -10)
            fire.addChild(log)
        }

        // The flame's body, drawn still: a cinnabar tongue round an ochre heart.
        for (w, h, colour) in [(26.0, 38.0, UIColor(Theme.cinnabar)), (14.0, 22.0, UIColor(Theme.ochre))] as [(CGFloat, CGFloat, UIColor)] {
            let tongue = SKShapeNode(ellipseOf: CGSize(width: w, height: h))
            tongue.fillColor = colour
            tongue.strokeColor = .clear
            tongue.position = CGPoint(x: 0, y: h / 2 - 12)
            tongue.zPosition = 1
            tongue.alpha = still ? 1 : 0.5 // the flames' particles carry it when moving
            fire.addChild(tongue)
        }

        guard !still else { return }
        let flicker = SKAction.repeatForever(.sequence([
            .fadeAlpha(to: glow.alpha * 0.75, duration: 0.18), .fadeAlpha(to: glow.alpha, duration: 0.12),
            .fadeAlpha(to: glow.alpha * 0.85, duration: 0.22), .fadeAlpha(to: glow.alpha, duration: 0.1),
        ]))
        glow.run(.group([flicker, .repeatForever(.sequence([.scale(to: 1.05, duration: 0.4), .scale(to: 0.97, duration: 0.35)]))]))

        let flames = SKEmitterNode()
        flames.particleTexture = Weather.dotTexture
        flames.particleBlendMode = .add
        flames.particleColorBlendFactor = 1
        flames.particleColorSequence = SKKeyframeSequence(
            keyframeValues: [UIColor(red: 1, green: 0.85, blue: 0.4, alpha: 1), UIColor(Theme.ochre), UIColor(Theme.cinnabar)],
            times: [0, 0.4, 1])
        flames.particleBirthRate = 40
        flames.particleLifetime = 0.7
        flames.particleLifetimeRange = 0.3
        flames.particlePositionRange = CGVector(dx: 18, dy: 4)
        flames.position = CGPoint(x: 0, y: -6)
        flames.emissionAngle = .pi / 2
        flames.emissionAngleRange = 0.25
        flames.particleSpeed = 45
        flames.particleSpeedRange = 15
        flames.particleScale = 0.9
        flames.particleScaleSpeed = -1.4
        flames.particleAlpha = 0.7
        flames.particleAlphaSpeed = -1.0
        flames.zPosition = 2
        flames.advanceSimulationTime(1)
        fire.addChild(flames)

        let embers = SKEmitterNode()
        embers.particleTexture = Weather.dotTexture
        embers.particleBlendMode = .add
        embers.particleColorBlendFactor = 1
        embers.particleColor = UIColor(Theme.cinnabar)
        embers.particleBirthRate = 5
        embers.particleLifetime = 2.2
        embers.particlePositionRange = CGVector(dx: 20, dy: 0)
        embers.position = CGPoint(x: 0, y: 10)
        embers.emissionAngle = .pi / 2
        embers.emissionAngleRange = 0.7
        embers.particleSpeed = 30
        embers.particleSpeedRange = 12
        embers.xAcceleration = 4
        embers.particleScale = 0.22
        embers.particleScaleRange = 0.1
        embers.particleAlpha = 1
        embers.particleAlphaSpeed = -0.45
        embers.zPosition = 3
        embers.advanceSimulationTime(2)
        fire.addChild(embers)
    }

    /// One disc a member, half on each side of the fire, on an arc round it.
    private func drawSeats() {
        seats.removeAllChildren()
        let n = party.count
        guard n > 0 else { return }
        let left = (n + 1) / 2
        let rx = min(size.width * 0.36, 150), ry = size.height * 0.16
        let disc: CGFloat = 30
        for (i, name) in party.enumerated() {
            let onLeft = i < left
            let count = onLeft ? left : n - left
            let k = onLeft ? i : i - left
            let spread: CGFloat = count > 1 ? 0.7 : 0
            let t = count > 1 ? CGFloat(k) / CGFloat(count - 1) - 0.5 : 0
            // The left side runs from back to front, the right from front to back.
            let angle = onLeft ? .pi - t * spread * 2 : t * spread * 2
            let p = CGPoint(x: hearth.x + rx * cos(angle), y: hearth.y + ry * sin(angle))
            let seat = SKNode()
            seat.name = "seat"
            seat.position = p
            seat.zPosition = 1 - p.y / max(size.height, 1) // nearer sits in front, all behind the fire
            if let image = Self.render(SeatDisc(mark: name == Self.pilgrim ? "僧" : String(name.prefix(1)), side: disc)) {
                seat.addChild(SKSpriteNode(texture: SKTexture(image: image), size: CGSize(width: disc, height: disc)))
            }
            let label = SKLabelNode(text: name)
            label.fontName = "PingFangSC-Medium"
            label.fontSize = 10
            label.fontColor = isNight ? UIColor.white.withAlphaComponent(0.85) : UIColor(white: 0.18, alpha: 1)
            label.verticalAlignmentMode = .top
            label.position = CGPoint(x: 0, y: -disc / 2 - 2)
            seat.addChild(label)
            seats.addChild(seat)
        }
    }

    /// The term's weather over the whole scene; none when still.
    private func drawWeather() {
        air.removeAllChildren()
        guard !still, let weather else { return }
        air.addChild(weather.emitter(over: size))
    }

    /// A SwiftUI view as an image, at the screen's scale.
    private static func render(_ view: some View) -> UIImage? {
        let r = ImageRenderer(content: view)
        r.scale = 3
        return r.uiImage
    }
}

/// A member's seat by the fire: their name's first character on a jade
/// disc, as the road draws the pilgrim's 僧.
struct SeatDisc: View {
    let mark: String
    let side: CGFloat

    var body: some View {
        Text(mark)
            .font(.system(size: side * 0.55, weight: .bold))
            .foregroundStyle(.white)
            .frame(width: side * 0.86, height: side * 0.86)
            .background(Theme.jade, in: .circle)
            .overlay(Circle().stroke(.white, lineWidth: 2))
            .frame(width: side, height: side)
    }
}

/// The weather a solar term brings to camp: snow in the deep winter
/// terms, rain in the wet spring and early summer ones, petals as spring
/// opens, leaves in late autumn, and clear skies otherwise.
enum TermWeather: Equatable {
    case snow, rain, petals, leaves

    init?(term: String) {
        switch term {
        case "小雪", "大雪", "冬至", "小寒", "大寒": self = .snow
        case "雨水", "清明", "谷雨", "芒种", "小暑": self = .rain
        case "立春", "惊蛰", "春分": self = .petals
        case "寒露", "霜降", "立冬": self = .leaves
        default: return nil
        }
    }

    /// A light emitter over a scene of the given size, already drifting.
    @MainActor func emitter(over full: CGSize) -> SKEmitterNode {
        switch self {
        case .petals: return Weather.petals.emitter(over: full)
        case .leaves: return Weather.leaves.emitter(over: full)
        case .snow, .rain: break
        }
        let e = SKEmitterNode()
        e.particleTexture = Weather.dotTexture
        e.particleBlendMode = .alpha
        e.particleColorBlendFactor = 1
        e.particlePositionRange = CGVector(dx: full.width, dy: 0)
        e.position = CGPoint(x: full.width / 2, y: full.height + 4)
        e.emissionAngle = -.pi / 2
        if self == .snow {
            e.particleColor = .white
            e.particleBirthRate = 6; e.particleLifetime = 9
            e.particleSpeed = 16; e.particleSpeedRange = 6; e.emissionAngleRange = 0.5
            e.xAcceleration = 2
            e.particleScale = 0.3; e.particleScaleRange = 0.15; e.particleAlpha = 0.85
        } else {
            e.particleColor = UIColor(Theme.slate)
            e.particleBirthRate = 22; e.particleLifetime = 1.4
            e.particleSpeed = 120; e.particleSpeedRange = 20; e.emissionAngle = -.pi / 2 - 0.15
            e.particleTexture = Self.streak
            e.particleRotation = 0.15; e.particleScale = 1; e.particleAlpha = 0.45
        }
        e.advanceSimulationTime(Double(e.particleLifetime))
        return e
    }

    /// A thin raindrop's streak, drawn once.
    @MainActor static let streak: SKTexture = {
        let size = CGSize(width: 2, height: 10)
        let image = UIGraphicsImageRenderer(size: size).image { ctx in
            UIColor.white.setFill()
            ctx.cgContext.fillEllipse(in: CGRect(origin: .zero, size: size))
        }
        return SKTexture(image: image)
    }()
}

/// The campfire at the top of camp. It is decoration, so VoiceOver passes it by.
struct CampFire: View {
    let party: [String]
    let term: String
    @State private var scene = CampScene(size: CGSize(width: 360, height: 140))

    var body: some View {
        SpriteView(scene: scene, options: [.allowsTransparency])
            .frame(height: 140)
            .clipShape(.rect(cornerRadius: 12))
            .accessibilityHidden(true)
            .onAppear { scene.show(party: party, term: term) }
            .onChange(of: party) { scene.show(party: party, term: term) }
            .onChange(of: term) { scene.show(party: party, term: term) }
    }
}
