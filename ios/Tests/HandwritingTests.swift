import PencilKit
import XCTest
@testable import TuiLaoShi

/// The handwriting reader finds a character drawn in black on white, as a
/// written one is given to it, and an empty drawing gives no image.
final class HandwritingTests: XCTestCase {
    private func rendered(_ text: String, font: UIFont) -> CGImage? {
        let size = CGSize(width: 240, height: 240)
        let format = UIGraphicsImageRendererFormat()
        format.scale = 2
        return UIGraphicsImageRenderer(size: size, format: format).image { ctx in
            UIColor.white.setFill()
            ctx.fill(CGRect(origin: .zero, size: size))
            let attributed = NSAttributedString(string: text, attributes: [.font: font, .foregroundColor: UIColor.black])
            let s = attributed.size()
            attributed.draw(at: CGPoint(x: (size.width - s.width) / 2, y: (size.height - s.height) / 2))
        }.cgImage
    }

    func testAWrittenCharacterIsRead() async throws {
        for name in ["PingFangSC-Regular", "STKaitiSC-Regular"] {
            guard let font = UIFont(name: name, size: 160) else { continue }
            let image = try XCTUnwrap(rendered("书", font: font))
            let readings = await Handwriting.read(image)
            XCTAssertTrue(readings.contains("书"), "\(name): read \(readings)")
        }
    }

    func testNothingDrawnIsNoImage() {
        XCTAssertNil(Handwriting.image(of: PKDrawing()))
    }
}
