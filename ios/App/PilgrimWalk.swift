import SpriteKit

/// 唐僧 walking on the road map: eight frames of one stride for each way he
/// can face, rendered offline from his approved model sheet (a rigged 3D
/// model posed in Blender, flat colour with an ink outline) and shipped in
/// the Pilgrim sprite atlas. Without the atlas the road keeps the 僧 disc.
@MainActor
struct PilgrimWalk {
    /// The way the pilgrim faces, as the screen shows it.
    enum Facing: String, CaseIterable {
        case down, up, left, right

        /// The facing of a step on the map, where y grows southwards (down
        /// the screen); nil for no step.
        init?(dx: Int, dy: Int) {
            if dx == 0 && dy == 0 { return nil }
            if abs(dx) >= abs(dy) { self = dx > 0 ? .right : .left } else { self = dy > 0 ? .down : .up }
        }
    }

    static let framesPerStride = 8
    /// Where the figure sits in a frame, measured from the renders: the feet
    /// 12% up from the bottom, the figure (staff tip included) 76% of it.
    static let feet: CGFloat = 0.12
    static let figure: CGFloat = 0.76

    let frames: [Facing: [SKTexture]]

    /// The frames from the Pilgrim atlas, or nil when any is missing.
    init?(atlas: SKTextureAtlas = SKTextureAtlas(named: "Pilgrim")) {
        let names = Set(atlas.textureNames.map { ($0 as NSString).deletingPathExtension })
        var frames: [Facing: [SKTexture]] = [:]
        for facing in Facing.allCases {
            let wanted = (0..<Self.framesPerStride).map { "pilgrim-\(facing.rawValue)-\($0)" }
            guard wanted.allSatisfy(names.contains) else { return nil }
            frames[facing] = wanted.map(atlas.textureNamed)
        }
        self.frames = frames
    }

    /// The frames one step plays: half a stride, the first or second half,
    /// so steps take the left and the right foot in turn.
    func step(_ facing: Facing, half: Int) -> [SKTexture] {
        let all = frames[facing] ?? []
        let n = Self.framesPerStride / 2, from = (half % 2) * n
        return Array(all[from ..< from + n])
    }

    /// The frame he stands still on.
    func standing(_ facing: Facing) -> SKTexture? { frames[facing]?.first }

    /// The sprite's square side for a map cell: the figure about 1.3 cells
    /// tall, standing on its cell and reaching into the one above.
    static func side(cell: CGFloat) -> CGFloat { cell * 1.3 / figure }

    /// The anchor that puts the feet a little below the cell's centre, so
    /// the node's position stays the cell's centre.
    static func anchor(cell: CGFloat) -> CGPoint {
        CGPoint(x: 0.5, y: feet + cell * 0.3 / side(cell: cell))
    }
}
