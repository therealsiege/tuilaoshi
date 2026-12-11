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
        let read = Self.text(in: piece)
        if read.contains("…") || read.contains("...") || !Self.spells(read, label) {
            return "\(label): reads \"\(read)\" on screen"
        }
        return nil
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
