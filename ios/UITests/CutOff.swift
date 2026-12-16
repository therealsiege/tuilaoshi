import Vision
import XCTest

extension XCUIElement {
    /// Why the element is cut off on screen, or nil when it shows whole.
    ///
    /// `isHittable` only asks whether the element's centre takes a tap: it
    /// passes a button whose label reads "A…", or one hanging off a sheet or
    /// the screen. So this checks the frame lies inside the window, then
    /// reads the pixels in it: the text recognised there must spell the
    /// whole label, word by word, with no "…".
    @MainActor
    func cutOff(in app: XCUIApplication) -> String? {
        let f = frame
        let window = app.windows.firstMatch.frame
        guard !f.isEmpty else { return "\(label): has no frame" }
        guard window.contains(f) else { return "\(label): \(f) runs past the window \(window)" }
        let shot = app.screenshot().image
        let s = shot.scale
        let crop = CGRect(x: f.minX * s, y: f.minY * s, width: f.width * s, height: f.height * s).integral
        guard let piece = shot.cgImage?.cropping(to: crop) else { return "\(label): can't crop the screenshot to \(f)" }
        let read = Self.text(in: Self.padded(piece, by: Int(16 * s)))
        if read.contains("…") || read.contains("...") || !Self.spells(read, label) {
            return "\(label): reads \"\(read)\" on screen"
        }
        return nil
    }

    /// image on a margin of its own corner colour. A borderless button's
    /// frame hugs its text, and a letter on the crop's edge was misread
    /// ("Type instead" as "Type insteaa"; #894). The margin adds no pixels
    /// from outside the frame, so a label the frame clips still reads clipped.
    private static func padded(_ image: CGImage, by margin: Int) -> CGImage {
        let w = image.width + 2 * margin, h = image.height + 2 * margin
        guard let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0,
                                  space: CGColorSpaceCreateDeviceRGB(),
                                  bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) else { return image }
        // The top-left pixel, read by drawing it into a 1×1 context.
        var px = [UInt8](repeating: 255, count: 4)
        if let corner = image.cropping(to: CGRect(x: 0, y: 0, width: 1, height: 1)),
           let one = CGContext(data: &px, width: 1, height: 1, bitsPerComponent: 8, bytesPerRow: 4,
                               space: CGColorSpaceCreateDeviceRGB(),
                               bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) {
            one.draw(corner, in: CGRect(x: 0, y: 0, width: 1, height: 1))
        }
        ctx.setFillColor(red: CGFloat(px[0]) / 255, green: CGFloat(px[1]) / 255, blue: CGFloat(px[2]) / 255, alpha: 1)
        ctx.fill(CGRect(x: 0, y: 0, width: w, height: h))
        ctx.draw(image, in: CGRect(x: margin, y: margin, width: image.width, height: image.height))
        return ctx.makeImage() ?? image
    }

    /// The text recognised in image, top line first.
    private static func text(in image: CGImage) -> String {
        let request = VNRecognizeTextRequest()
        request.recognitionLevel = .accurate
        request.usesLanguageCorrection = false
        request.recognitionLanguages = ["zh-Hans", "en-US"]
        try? VNImageRequestHandler(cgImage: image).perform([request])
        return (request.results ?? [])
            .sorted { $0.boundingBox.minY > $1.boundingBox.minY } // Vision's origin is bottom left
            .compactMap { $0.topCandidates(1).first?.string }
            .joined(separator: " ")
    }

    /// Whether read holds label's words whole and in order, whatever the
    /// case and punctuation: a label wrapped between words still matches,
    /// one broken mid-word ("Str ike", "in- stea d") doesn't.
    private static func spells(_ read: String, _ label: String) -> Bool {
        let got = words(read), want = words(label)
        guard !want.isEmpty, got.count >= want.count else { return false }
        return (0...(got.count - want.count)).contains { Array(got[$0..<$0 + want.count]) == want }
    }

    private static func words(_ s: String) -> [String] {
        s.lowercased().split(whereSeparator: \.isWhitespace)
            .map { $0.filter { $0.isLetter || $0.isNumber } }
            .filter { !$0.isEmpty }
    }
}
